package config

import (
	"github.com/zeromicro/go-zero/rest/httpx"
	"net/http"
)

// CodeError 自定义错误类型，携带HTTP状态码
type CodeError struct {
	Code    int    `json:"code"`    // HTTP状态码
	Message string `json:"message"` // 错误信息
}

func (e *CodeError) Error() string {
	return e.Message
}

// NewCodeError 创建一个新的CodeError
func NewCodeError(code int, message string) *CodeError {
	return &CodeError{
		Code:    code,
		Message: message,
	}
}

// 预定义错误
var (
	// 400 错误
	ErrorParameterInvalid      = NewCodeError(http.StatusBadRequest, "parameter_invalid")        // 请求参数错误
	ErrorEmailInvalid          = NewCodeError(http.StatusBadRequest, "email_invalid")            // 邮箱格式错误
	ErrorEmailRegistered       = NewCodeError(http.StatusBadRequest, "email_registered")         // 邮箱已注册
	ErrorPasswordTooShort      = NewCodeError(http.StatusBadRequest, "password_too_short")       // 密码太短
	ErrorVerificationTimeout   = NewCodeError(http.StatusBadRequest, "verification_timeout")     // 校验码超过有效期
	ErrorTooFrequently         = NewCodeError(http.StatusBadRequest, "too_frequently")           // 过于频繁
	ErrorEmailNotRegistered    = NewCodeError(http.StatusUnauthorized, "email_not_registered")   // 邮箱尚未注册
	ErrorPasswordIncorrect     = NewCodeError(http.StatusUnauthorized, "password_incorrect")     // 密码错误
	ErrorVerificationIncorrect = NewCodeError(http.StatusUnauthorized, "verification_incorrect") // 校验码错误
	ErrorPasswordInvalid       = NewCodeError(http.StatusUnauthorized, "password_invalid")       // 密码格式错误

	ErrorBookNotFound    = NewCodeError(http.StatusNotFound, "book_not_found")    // 作品不存在
	ErrorChapterNotFound = NewCodeError(http.StatusNotFound, "chapter_not_found") // 章节不存在

	ErrorBalanceNotEnough = NewCodeError(http.StatusBadRequest, "balance_not_enough") // 余额不足

	ErrorWordcountNotEnough = NewCodeError(http.StatusBadRequest, "wordcount_not_enough") // 字数或时长不足

	ErrorBookIsAuditing    = NewCodeError(http.StatusBadRequest, "book_is_auditing")      // 作品正在审核中
	ErrorBookNameRepeat    = NewCodeError(http.StatusBadRequest, "book_name_repeat")      // 作品名称重复
	ErrorBookWordLess3000  = NewCodeError(http.StatusBadRequest, "book_words_less_3000")  // 该作品正文不足3000字
	ErrorBookWordMore40000 = NewCodeError(http.StatusBadRequest, "book_words_more_40000") // 该作品正文大于40000字

	ErrorAgentNotFound = NewCodeError(http.StatusNotFound, "agent_not_found") // 智能体不存在

	// 500 错误
	ErrorInternalServerError = NewCodeError(http.StatusInternalServerError, "internal_server_error") // 内部服务器错误
)

// WrapError 包装普通error为CodeError
func WrapError(err error) *CodeError {
	if err == nil {
		return nil
	}

	// 如果已经是CodeError，直接返回
	if ce, ok := err.(*CodeError); ok {
		return ce
	}

	// 默认包装为500错误
	return NewCodeError(http.StatusInternalServerError, err.Error())
}

// HandleErrorResponse 统一处理错误响应
func HandleErrorResponse(w http.ResponseWriter, r *http.Request, err error) {
	if err == nil {
		return
	}

	if codeErr, ok := err.(*CodeError); ok {
		errResp := map[string]interface{}{
			"type": codeErr.Error(),
		}
		w.WriteHeader(codeErr.Code)
		httpx.OkJsonCtx(r.Context(), w, errResp)
	} else {
		errResp := map[string]interface{}{
			"type": "internal_error",
			"msg":  err.Error(),
		}
		w.WriteHeader(http.StatusInternalServerError)
		httpx.OkJsonCtx(r.Context(), w, errResp)
	}
}

func HandleParseResponse(w http.ResponseWriter, r *http.Request, err error) {
	if err == nil {
		return
	}

	resp := map[string]interface{}{
		"type": "parameter_invalid",
		"msg":  err.Error(),
	}
	w.WriteHeader(http.StatusBadRequest)
	httpx.OkJsonCtx(r.Context(), w, resp)
	return
}
