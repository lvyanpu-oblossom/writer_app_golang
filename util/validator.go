package util

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

type ResponseValidator struct {
	t          *testing.T // 测试对象
	statusCode int
	body       []byte
	jsonObj    map[string]interface{}
	err        error
}

func NewValidator(t *testing.T, code int, body []byte, err error) *ResponseValidator {
	return &ResponseValidator{
		t:          t,
		statusCode: code,
		body:       body,
		err:        err,
	}
}

// 解析JSON到结构体
func (v *ResponseValidator) ParseJSON(target interface{}) *ResponseValidator {
	if err := json.Unmarshal(v.body, target); err != nil {
		v.t.Fatalf("JSON解析失败: %v", err)
	}
	return v
}

// err 校验
func (v *ResponseValidator) ExpectError(expected error) *ResponseValidator {
	if v.err != expected {
		v.t.Errorf("错误校验失败: 期望 %v, 实际 %v", expected, v.err)
	}
	return v
}

// 状态码校验
func (v *ResponseValidator) ExpectNoError() *ResponseValidator {
	if v.err != nil {
		v.t.Errorf("错误校验失败: 期望 %v, 实际 %v", nil, v.err)
	}
	return v
}

// 状态码校验
func (v *ResponseValidator) ExpectStatusCode(expected int) *ResponseValidator {
	if v.statusCode != expected {
		v.t.Errorf("状态码错误: 期望 %d, 实际 %d", expected, v.statusCode)
	}
	return v
}

// 高级校验：JSON字段验证
func (v *ResponseValidator) ExpectJSONFieldAndValue(path string, expected interface{}) *ResponseValidator {
	var data map[string]interface{}
	if err := json.Unmarshal(v.body, &data); err != nil {
		v.t.Fatal("非JSON格式响应")
	}

	// 支持嵌套字段查询（示例：user.id）
	keys := strings.Split(path, ".")
	current := data
	for i, key := range keys {
		if i == len(keys)-1 {
			if current[key] != expected {
				v.t.Errorf("字段 %s 值错误: 期望 %v, 实际 %v", path, expected, current[key])
			}
		} else {
			current = current[key].(map[string]interface{})
		}
	}
	return v
}

// 校验某个字段是否存在，支持user.id这种嵌套字段查询
func (v *ResponseValidator) ExpectJSONFieldExists(path string) *ResponseValidator {
	var data map[string]interface{}
	if err := json.Unmarshal(v.body, &data); err != nil {
		v.t.Fatal("非JSON格式响应")
	}

	// 支持嵌套字段查询（示例：user.id）
	keys := strings.Split(path, ".")
	current := data
	for i, key := range keys {
		if i == len(keys)-1 {
			if current[key] == nil {
				v.t.Errorf("字段 %s 不存在", path)
			}
		} else {
			current = current[key].(map[string]interface{})
		}
	}
	return v
}

// 支持 orders[0].id 这种嵌套字段查询
func (v *ResponseValidator) ExpectJSONFieldExistsWithIndex(path string) *ResponseValidator {
	var data map[string]interface{}
	if err := json.Unmarshal(v.body, &data); err != nil {
		v.t.Fatal("非JSON格式响应")
	}

	// 支持 orders[0].id 这种嵌套字段查询
	keys := strings.Split(path, ".")
	current := data
	for i, key := range keys {
		// 检查是否包含数组索引 [n]
		if strings.Contains(key, "[") && strings.Contains(key, "]") {
			// 解析数组字段名和索引
			openBracket := strings.Index(key, "[")
			closeBracket := strings.Index(key, "]")
			fieldName := key[:openBracket]
			indexStr := key[openBracket+1 : closeBracket]

			// 获取数组
			arr, ok := current[fieldName].([]interface{})
			if !ok {
				v.t.Errorf("字段 %s 不是数组类型", fieldName)
				return v
			}

			// 解析索引
			var index int
			if _, err := fmt.Sscanf(indexStr, "%d", &index); err != nil {
				v.t.Errorf("无效的数组索引: %s", indexStr)
				return v
			}

			// 检查索引范围
			if index < 0 || index >= len(arr) {
				v.t.Errorf("数组索引超出范围: %d, 数组长度: %d", index, len(arr))
				return v
			}

			// 获取数组元素
			if i == len(keys)-1 {
				// 这是最后一个键，检查数组元素是否存在
				if arr[index] == nil {
					v.t.Errorf("字段 %s 不存在", path)
				}
			} else {
				// 继续遍历嵌套结构
				current = arr[index].(map[string]interface{})
			}
		} else {
			// 普通字段处理
			if i == len(keys)-1 {
				if current[key] == nil {
					v.t.Errorf("字段 %s 不存在", path)
				}
			} else {
				current = current[key].(map[string]interface{})
			}
		}
	}
	return v
}
