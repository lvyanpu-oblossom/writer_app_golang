package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"

	"writer_service_golang/internal/config"
	"writer_service_golang/internal/model"
	"writer_service_golang/util"

	"github.com/zeromicro/go-zero/core/logx"
)

var (
	PriceUnit = "万字"
	Price     = 50.00   // 50元/万字
	UsageUnit = 10000.0 // 万字

	BalanceLimit = 10.0 // 余额限制

	Discount = 0.2 // 折扣
)

type ConsumeExtraInfo struct {
	Price      float64 `json:"price"`       //单价 各种类型目前均固定为 50.00 rmb
	PriceUnit  string  `json:"price_unit"`  //单价单位  固定 万字
	Usage      float64 `json:"usage"`       //用量 返回的生成内容字数 / 10000 （注意用go的rune去计算中文字符 ）
	UsageUnit  string  `json:"usage_unit"`  //用量单位 固定 万字
	Model      string  `json:"model"`       //模型名称
	TokenCount int64   `json:"token_count"` //token数量
}

// 调用Appbase消费接口
// wordCount 实际消费字数
// discountAmount 折扣字数
func callAppbaseConsumption(token string, subject string, wordCount int64, discountAmount int64, model string, tokenCount int64) error {
	if wordCount == 0 && discountAmount == 0 {
		return nil
	}

	consumeReq := ConsumeRequest{
		Amount:         calculateConsumptionAmount(wordCount),
		AmountDiscount: calculateConsumptionAmount(discountAmount),
		Subject:        subject,
		Extra: ConsumeExtraInfo{
			Price:      Price,
			PriceUnit:  PriceUnit,
			Usage:      float64(wordCount) / UsageUnit,
			UsageUnit:  PriceUnit,
			Model:      model,
			TokenCount: tokenCount,
		},
	}

	reqJSON, err := json.Marshal(consumeReq)
	if err != nil {
		return fmt.Errorf("failed to marshal consumption request: %w", err)
	}

	consumptionURL := fmt.Sprintf("%s/pay/consume", config.GlobalConfig.AppBaseService.URL)
	respBody, code, err := util.HttpPostJsonWithToken(consumptionURL, token, reqJSON)
	if err != nil {
		return fmt.Errorf("failed to call consumption API: %w", err)
	}

	if code != http.StatusOK {
		return fmt.Errorf("consumption API returned non-OK status: %d, body: %s", code, string(respBody))
	}

	// 记录成功信息
	logx.Info("Successfully called consumption API",
		logx.Field("wordCount", wordCount))

	return nil
}

type ConsumeRequest struct {
	Amount         float64          `json:"amount"`          //应付金额，精确到分
	AmountDiscount float64          `json:"amount_discount"` //折扣金额，精确到分
	Subject        string           `json:"subject"`         //账单类型 续写/润色为【rewrite】 正文生成为【generate】
	Extra          ConsumeExtraInfo `json:"extra"`
}

func CheckBalance(ctx context.Context, token string, wordCount int64) error {
	balance, err := GetBalance(ctx, token)
	if err != nil {
		fmt.Println("GetBalance => ", err)
		return err
	}

	fmt.Println("Balance => ", balance)

	if balance < float64(wordCount)/200 {
		return config.NewCodeError(http.StatusBadRequest, "当前账户余额不足生成正文，请充值")
	}

	return nil
}

func GetBalance(ctx context.Context, token string) (float64, error) {
	balanceURL := fmt.Sprintf("%s/pay/balance", config.GlobalConfig.AppBaseService.URL)
	respBody, code, err := util.HttpGetWithToken(balanceURL, token)
	if err != nil {
		return 0, fmt.Errorf("failed to call balance API: %w", err)
	}

	if code != http.StatusOK {
		return 0, fmt.Errorf("balance API returned non-OK status: %d, body: %s", code, string(respBody))
	}

	var resp NormalResponse
	err = json.Unmarshal(respBody, &resp)
	if err != nil {
		return 0, fmt.Errorf("failed to unmarshal balance response: %w", err)
	}

	type BalanceResponse struct {
		Balance float64 `json:"balance"`
	}

	var balanceResp BalanceResponse
	err = json.Unmarshal(resp.Data, &balanceResp)
	if err != nil {
		return 0, fmt.Errorf("failed to unmarshal balance response: %w", err)
	}

	return balanceResp.Balance, nil
}

type NormalResponse struct {
	Data json.RawMessage `json:"data"`
	Type string          `json:"type"`
	Msg  string          `json:"msg"`
}

// 计算消费金额 (50元/万字)
func calculateConsumptionAmount(wordCount int64) float64 {
	if wordCount <= 0 {
		return 0
	}
	// 计算费用,保留2位小数
	return math.Round(float64(wordCount)/UsageUnit*Price*100) / 100
}

// 处理 AI 续写和润色消费
func processContinuationAndRewritingAmount(token string, bookModel *model.BookModel, book *model.Book, wordCount int64, modelName string, tokenCount int64, aiType string) {
	// 消耗的字数折扣
	var consumedDiscount int64
	if book.Discount > 0 {
		if book.Discount > wordCount {
			consumedDiscount = wordCount
			book.Discount -= wordCount
		} else {
			consumedDiscount = book.Discount
			book.Discount = 0
		}

		// 更新折扣字数
		err := bookModel.UpdateDiscount(context.Background(), book.Id, book.Discount)
		if err != nil {
			logx.Error("Failed to update discount", logx.Field("error", err.Error()), logx.Field("bookID", book.Id), logx.Field("discount", book.Discount))
		}
	}

	callAppbaseConsumption(token, aiType, int64(wordCount-consumedDiscount), consumedDiscount, modelName, tokenCount)
}
