package tests

import (
	"net/http"
	"strconv"
	"testing"
	"writer_service_golang/util"
)

const (
	WRITER_HOST = "http://localhost:9000"
	TOKEN       = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhcHAiOiJ3cml0ZXIiLCJleHAiOjM1NDUyNDMwMjAsImlhdCI6MTc0NTI0MzAyMCwibmFtZSI6IlVzZXJfOFhLVHM5Iiwic3ViIjoiMTkxNDMxNDA5MDUyNDcwODg2NCJ9.-RBX_PbFMh2tkGLGZCiPmdfqAf1Qdd0gqo7ILVSpyvc"
)

func TestCreateMainTextBatch(t *testing.T) {
	BOOK_ID := 465
	util.NewHttpClient(http.MethodPost, WRITER_HOST+"/writer/book/"+strconv.Itoa(BOOK_ID)+"/ai/main_text_batch").
		SetHeader("Authorization", "Bearer "+TOKEN).
		SetJSONBody(map[string]interface{}{
			"book_type": "autobiography",
			"stories": []map[string]interface{}{
				{
					"story": map[string]interface{}{
						"title":         "神奇记忆法让种子生根发芽",
						"time_keywords": []string{"1986年高考", "三个月复习期", "中越自卫战争时期"},
						"write_demand":  "",
						"perspective":   "first",
						"protagonist":   "张娜",
					},
				},
				{
					"story": map[string]interface{}{
						"title":         "遭遇不幸，如何走出困境",
						"time_keywords": []string{"2020年", "疫情", "失业"},
						"write_demand":  "",
						"perspective":   "first",
						"protagonist":   "李明",
					},
				},
				{
					"story": map[string]interface{}{
						"title":         "如何成为一名优秀的程序员",
						"time_keywords": []string{"2020年", "疫情", "失业"},
						"write_demand":  "",
						"perspective":   "first",
						"protagonist":   "张三",
					},
				},
			},
		}).
		SendAndValidate(t).
		ExpectNoError().
		ExpectStatusCode(http.StatusOK).ExpectJSONFieldAndValue("success", true)
}
