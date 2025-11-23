package util

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"
)

func MapToJSON(m interface{}) string {
	// 使用 json.Marshal 将 map 转换为 JSON 字节切片
	jsonData, err := json.Marshal(m)
	if err != nil {
		// 若转换失败，打印错误信息并返回空字符串
		fmt.Printf("Failed to convert map to JSON: %v\n", err)
		return ""
	}
	// 将 JSON 字节切片转换为字符串
	return string(jsonData)
}

func StringSliceContains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func CalcTime(create int64) float64 {
	if create == 0 {
		return 0
	}
	//将 Unix 时间戳转换为 time.Time 类型
	createdTime := time.Unix(create, 0)
	// 获取当前时间
	currentTime := time.Now()
	// 计算耗时，单位为秒，保留两位小数
	elapsedSeconds := currentTime.Sub(createdTime).Seconds()
	formattedElapsed := fmt.Sprintf("%.2f", elapsedSeconds)
	res, err := strconv.ParseFloat(formattedElapsed, 64)
	if err != nil {
		fmt.Printf("Failed to ParseFloat: %v\n", err)
		return 0
	}
	return res
}

func IsStandardType(bookType string) bool {
	if bookType == "" {
		return false
	}
	return bookType == "short" || bookType == "long"
}

func IsConsumeAsset(bookType string) bool {
	return IsStandardType(bookType)
}
