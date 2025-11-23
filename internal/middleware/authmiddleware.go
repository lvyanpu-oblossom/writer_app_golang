package middleware

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"

	"time"
	"writer_service_golang/internal/config"

	"github.com/go-redis/redis"
	"github.com/golang-jwt/jwt/v5" // JWT 相关库
)

// 定义自定义类型避免 context key 冲突
type contextKey string

const (
	// ContextKeyUserID 用于在 context 中存储用户 ID
	ContextKeyUserID contextKey = "userID"
	// ContextKeyAppID 用于在 context 中存储 app ID
	ContextKeyAppID contextKey = "appID"
	// ContextKeyUserName 用于在 context 中存储用户名
	ContextKeyUserName contextKey = "userName"
	// ContextKeyToken 用于在 context 中存储 token
	ContextKeyToken contextKey = "token"
)

type AuthMiddleware struct {
	redisClient *redis.Client
}

func NewAuthMiddleware(redisClient *redis.Client) *AuthMiddleware {
	return &AuthMiddleware{
		redisClient: redisClient,
	}
}

// authMiddleware 是一个 HTTP 中间件，从请求头中提取 Bearer Token、校验 JWT，并将 userID 和 appID 设置到请求的 context 中
func (m *AuthMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, appID, userName, tokenString, err := ExtractTokenInfo(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		// 将 userID 和 appID 存入 context 中
		ctx := context.WithValue(r.Context(), ContextKeyUserID, userID)
		ctx = context.WithValue(ctx, ContextKeyAppID, appID)
		ctx = context.WithValue(ctx, ContextKeyUserName, userName)
		ctx = context.WithValue(ctx, ContextKeyToken, tokenString)
		log.Printf("Authenticated user: %v, app: %v, token: %v", userID, appID, tokenString)

		// 将新的 context 传递给下一个 handler
		next(w, r.WithContext(ctx))
	}
}

func ExtractTokenInfo(r *http.Request) (string, string, string, string, error) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return "", "", "", "", errors.New("Authorization header missing")
	}

	// 期望的格式为 "Bearer <token>"
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
		return "", "", "", "", errors.New("Invalid Authorization header")
	}

	tokenString := parts[1]
	claims, err := ValidateJWT(tokenString)
	if err != nil {
		return "", "", "", "", errors.New("Invalid token: " + err.Error())
	}

	// 从 claims 中提取 userID 和 appID
	userID, ok := claims["sub"].(string)
	if !ok || userID == "" {
		return "", "", "", "", errors.New("Invalid token: missing userID")
	}
	appID, ok := claims["app"].(string)
	if !ok || appID == "" {
		return "", "", "", "", errors.New("Invalid token: missing appID")
	}
	userName, _ := claims["name"].(string) // 允许为空

	return userID, appID, userName, tokenString, nil
}

// ValidateJWT 校验并解析 JWT token，返回解析后的 Claims
func ValidateJWT(tokenString string) (jwt.MapClaims, error) {
	// 解析 token 并校验签名
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// 确保使用的是 HMAC 签名算法
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(config.GlobalConfig.AuthConf.AccessSecret), nil
	})
	if err != nil {
		return nil, err
	}

	// 校验 token 是否有效
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, errors.New("invalid token")
}

func GetUserID(ctx context.Context) string {
	if ctx.Value(ContextKeyUserID) != nil {
		if userID, ok := ctx.Value(ContextKeyUserID).(string); ok {
			return userID
		}
	}
	return ""
}

func GetUserName(ctx context.Context) string {
	if ctx.Value(ContextKeyUserName) != nil {
		if userName, ok := ctx.Value(ContextKeyUserName).(string); ok {
			return userName
		}
	}
	return ""
}

func GetAppID(ctx context.Context) string {
	if ctx.Value(ContextKeyAppID) != nil {
		if appID, ok := ctx.Value(ContextKeyAppID).(string); ok {
			return appID
		}
	}
	return ""
}

func GetToken(ctx context.Context) string {
	if ctx.Value(ContextKeyToken) != nil {
		if token, ok := ctx.Value(ContextKeyToken).(string); ok {
			return token
		}
	}
	return ""
}

// CreateJWT 根据 appID 和 userID 生成一个 JWT token
func CreateJWT(appID, userID, userName string) (string, error) {
	// 定义 JWT 声明（Claims）
	claims := jwt.MapClaims{
		"sub":  userID,                                                                                       // 用户 ID
		"name": userName,                                                                                     // 用户名
		"app":  appID,                                                                                        // 应用 ID
		"exp":  config.Now().Add(time.Hour * time.Duration(config.GlobalConfig.AuthConf.ExpireHours)).Unix(), // token 72 小时后过期
		"iat":  config.Now().Unix(),                                                                          // 签发时间
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Ensure the secret is of type []byte
	secret := []byte(config.GlobalConfig.AuthConf.AccessSecret) // Convert to []byte if necessary
	tokenString, err := token.SignedString(secret)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}
