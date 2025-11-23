package writer

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCalcWordCount(t *testing.T) {
	content := "Hello, world!你好，世界！"
	wordCount := calcWordCount(content)
	// 4个中文字符(你好世界) + 2个英文单词(Hello, world) = 6
	assert.Equal(t, 6, wordCount)
}
