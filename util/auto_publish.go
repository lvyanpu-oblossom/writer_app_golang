package util

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

func AutoPublishMain() {
	ReadExcel("/Users/phantom/lingfeng/panda_writer/writer_app_golang/util/books.xlsx")
}

// notFoundBook := []string{
// 		"五十六号",
// 		"精确到婚姻学",
// 		"罪与罚",
// 		"基斯的传说",
// 		"兄弟鲁迅",
// "首师",
// "年轻的时候",
// "评估之谜",
// "赤金岭",
// "致无尽岁月",
// "埃莉诺小姐的斗篷", // 莫名其妙查不出来
// 	}

// errBook := []string{
//	"章鱼", // 字数不够
// }

func ReadExcel(filePath string) error {
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		fmt.Println("OpenFile err:", err)
		return err
	}
	defer f.Close()

	// 获取第一个工作表
	sheetName := f.GetSheetName(2)
	fmt.Println("sheetName => ", sheetName)
	// return nil

	// 读取所有行数据
	rows, err := f.GetRows(sheetName)
	if err != nil {
		fmt.Println("GetRows err:", err)
		return err
	}

	notFoundBook := []string{}

	// 打印所有行数据
	for index, row := range rows {
		fmt.Println("currentIndex => ", index)
		fmt.Println("row => ", row)
		if index < 4 {
			continue
		}

		// if index > 3 {
		// 	break
		// }

		// if index <= 1887 {
		// 	continue
		// }

		// if index > 800 {
		// 	break
		// }

		// 13列
		bookName := strings.TrimSpace(row[2])
		// bookName = strings.NewReplacer("《", "", "》", "").Replace(bookName) // 移除中文书名号

		// if bookName != "埃莉诺小姐的斗篷" {
		// 	continue
		// }

		// isPreview := strings.TrimSpace(row[1])

		tags := []string{}
		tags = append(tags, row[6], row[7])

		// isFinish := strings.TrimSpace(row[9])
		// isPass := strings.TrimSpace(row[10])
		// isQualified := strings.TrimSpace(row[11]) // 是否合格
		wordCount := strings.TrimSpace(row[4])
		wordCountInt, err := strconv.Atoi(wordCount)

		if err != nil {
			fmt.Println("Failed to convert word count to int", err, row)
			continue
		}

		// if isFinish == "是" && isPass == "是" && isQualified == "是" && wordCountInt >= 3000 && wordCountInt < 40000 {
		// 	fmt.Println("符合发布条件")
		// } else {
		// 	continue
		// }
		fmt.Println("wordCountInt => ", wordCountInt)
		if wordCountInt >= 3000 && wordCountInt < 40000 {
			fmt.Println("符合发布条件")
		} else {
			//continue
			break
		}

		originBookId, err := PublishStories(bookName, tags)

		if err != nil {
			if err.Error() != "" && strings.TrimSpace(err.Error()) == "failed to publish stories: book_is_auditing" {
				continue
			}
			if err.Error() != "" && strings.TrimSpace(err.Error()) == "failed to publish stories: sql: no rows in result set" {
				notFoundBook = append(notFoundBook, bookName)
				continue
			} else {
				fmt.Println("Failed to publish stories", err.Error())
				break
			}
		}

		fmt.Println("Successfully published stories", originBookId)

		// if isPreview != "1" {
		// 	continue
		// }

		// 审核作品
		// err = AutoPreview(originBookId, tags)
		// if err != nil {
		// 	fmt.Println("Failed to preview stories", err.Error())
		// 	fmt.Println(bookName, " => ", index)
		// 	break
		// } else {
		// 	fmt.Println("Successfully previewed stories => ", bookName, " => ", index)
		// }

		// time.Sleep(time.Second * 10)
	}

	fmt.Println("notFoundBook => ", notFoundBook)

	return nil
}

func PublishStories(bookName string, tags []string) (int64, error) {
	// 预览版
	aiServiceURL := fmt.Sprintf("https://writer-view-app-writer-service-nvrxggutvo.cn-shanghai.fcapp.run/writer/book/auto_publish")

	reqBody := map[string]interface{}{
		"book_name": bookName,
		"tags":      tags,
		"auto_key":  "5dbce40f-7f86-4f40-a36f-6e",
	}

	// Convert to JSON
	reqJSON, err := json.Marshal(reqBody)
	if err != nil {
		fmt.Println("Failed to marshal request body", err)
		return 0, err
	}

	// Create HTTP request
	httpReq, err := createHTTPRequest(aiServiceURL, reqJSON)
	if err != nil {
		fmt.Println("Failed to create HTTP request", err)
		return 0, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	// Send the request
	client := &http.Client{}
	httpResp, err := client.Do(httpReq)
	if err != nil {
		fmt.Println("Failed to send request to AI service", err)
		return 0, err
	}
	defer httpResp.Body.Close()

	if httpResp.StatusCode == http.StatusOK {
		body, err := io.ReadAll(httpResp.Body) // 读取响应体到字节数组
		if err != nil {
			fmt.Println("Error reading response body:", err)
			return 0, err
		}

		fmt.Println("Response from AI service:", string(body))

		var chunk struct {
			OriginBookId int64 `json:"origin_book_id"`
		}

		err = json.Unmarshal(body, &chunk) // 解析JSON到map或结构体中
		if err != nil {
			fmt.Println("Error parsing JSON:", err)
			return 0, err
		}

		return chunk.OriginBookId, nil
	} else {
		body, err := io.ReadAll(httpResp.Body) // 读取响应体到字节数组
		if err != nil {
			fmt.Println("Error reading response body:", err)
			return 0, err
		}
		return 0, fmt.Errorf("failed to publish stories: %s", string(body))
	}
}

func createHTTPRequest(url string, reqJSON []byte) (*http.Request, error) {
	fmt.Println(http.MethodPost, url, strings.NewReader(string(reqJSON)))
	httpReq, err := http.NewRequestWithContext(context.Background(), http.MethodPost, url, strings.NewReader(string(reqJSON)))
	if err != nil {
		fmt.Println("Failed to create HTTP request", err)
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	return httpReq, nil
}

func AutoPreview(originBookId int64, tags []string) error {
	aiServiceURL := fmt.Sprintf("https://zhizhi-admin-zhizhi-service-zveyadnbji.cn-beijing.fcapp.run/api/stories/publish/%d/review", originBookId)

	reqBody := map[string]interface{}{
		"status":    3,
		"book_type": "short",
		"tags":      tags,
	}

	// Convert to JSON
	reqJSON, err := json.Marshal(reqBody)
	if err != nil {
		fmt.Println("Failed to marshal request body", err)
		return err
	}

	// Create HTTP request
	httpReq, err := createHTTPRequest(aiServiceURL, reqJSON)
	if err != nil {
		fmt.Println("Failed to create HTTP request", err)
		return err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	// Send the request
	client := &http.Client{}
	httpResp, err := client.Do(httpReq)
	if err != nil {
		fmt.Println("Failed to send request to AI service", err)
		return err
	}
	defer httpResp.Body.Close()

	if httpResp.StatusCode == http.StatusOK {
		return nil
	} else {
		return fmt.Errorf("failed to auto preview stories: %s", httpResp.Status)
	}
}
