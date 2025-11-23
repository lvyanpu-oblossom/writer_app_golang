package svc

import (
	"fmt"
	"os"
	"strconv"
	"time"
	"writer_service_golang/internal/config"
	"writer_service_golang/internal/lib/ai_client"
	"writer_service_golang/internal/lib/appbase_client"
	zhizhiclient "writer_service_golang/internal/lib/zhizhi_client"
	"writer_service_golang/internal/middleware"
	"writer_service_golang/internal/model"

	_ "github.com/go-sql-driver/mysql"
	"github.com/uptrace/bun"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/rest"
)

type ServiceContext struct {
	Config         config.Config
	DB             *bun.DB
	AuthMiddleware rest.Middleware
	AiClient       *ai_client.AIClient
	AppbaseClient  *appbase_client.AppbaseClient
	ZhiZhiClient   *zhizhiclient.ZhiZhiClient

	// 添加模型
	BookModel      *model.BookModel
	ChapterModel   *model.ChapterModel
	AiContentModel *model.AiContentModel
	AiLikeModel    *model.AiLikeModel
	AgentModel     *model.AgentModel
}

func NewServiceContext(c config.Config) (*ServiceContext, error) {
	err := updateConfigByEnv(&c)
	if err != nil {
		return nil, err
	}

	config.GlobalConfig = &c

	db, err := initDB(c.MySQLConf)
	if err != nil {
		return nil, err
	}

	location, err := time.LoadLocation(c.Timezone)
	if err != nil {
		return nil, err
	}
	config.TimeZoneLocation = location

	// 创建数据库连接字符串
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=true&loc=Local",
		c.MySQLConf.User, c.MySQLConf.Password, c.MySQLConf.Host, c.MySQLConf.Port, c.MySQLConf.Database)

	// 创建 sqlx 连接
	conn := sqlx.NewMysql(dsn)

	return &ServiceContext{
		Config:         c,
		DB:             db,
		AuthMiddleware: middleware.NewAuthMiddleware(nil).Handle,
		AiClient:       ai_client.NewAIClient(c.ModelConf.LongBookModalUrl),
		AppbaseClient:  appbase_client.NewAppbaseClient(c.AppBaseService.URL),
		ZhiZhiClient:   zhizhiclient.NewZhiZhiClient(c.ZhiZhiService.URL, c.ZhiZhiService.Token),

		// 初始化模型
		BookModel:      model.NewBookModel(conn),
		ChapterModel:   model.NewChapterModel(conn, db),
		AiContentModel: model.NewAiContentModel(conn),
		AiLikeModel:    model.NewAiLikeModel(conn),
		AgentModel:     model.NewAgentModel(db),
	}, nil
}

func updateConfigByEnv(c *config.Config) error {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	database := os.Getenv("DB_DATABASE")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")

	if host != "" {
		c.MySQLConf.Host = host
	}
	if port != "" {
		portInt, err := strconv.Atoi(port)
		if err != nil {
			return fmt.Errorf("invalid DB_PORT: %s", port)
		}
		c.MySQLConf.Port = portInt
	}
	if database != "" {
		c.MySQLConf.Database = database
	}
	if user != "" {
		c.MySQLConf.User = user
	}
	if password != "" {
		c.MySQLConf.Password = password
	}
	return nil
}
