package util

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
)

// CreateMultipartUploadRequest 创建一个multipart/form-data请求
// url: 请求地址
// params: 普通表单字段
// fileParams: 文件字段，key是表单字段名，value是multipart.FileHeader
// 返回: 请求对象和错误
func CreateMultipartUploadRequest(url string, params map[string]string, fileParams map[string]*multipart.FileHeader) (*http.Request, error) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	// 添加普通表单字段
	for key, val := range params {
		if err := writer.WriteField(key, val); err != nil {
			return nil, err
		}
	}

	// 添加文件字段
	for fieldName, fileHeader := range fileParams {
		file, err := fileHeader.Open()
		if err != nil {
			return nil, err
		}
		defer file.Close()

		part, err := writer.CreateFormFile(fieldName, fileHeader.Filename)
		if err != nil {
			return nil, err
		}

		_, err = io.Copy(part, file)
		if err != nil {
			return nil, err
		}
	}

	// 关闭writer
	err := writer.Close()
	if err != nil {
		return nil, err
	}

	// 创建请求
	req, err := http.NewRequest("POST", url, body)
	if err != nil {
		return nil, err
	}

	// 设置Content-Type
	req.Header.Set("Content-Type", writer.FormDataContentType())

	return req, nil
}

// CreateFileUploadRequest 从本地文件创建一个multipart/form-data请求
// url: 请求地址
// params: 普通表单字段
// fileParams: 文件字段，key是表单字段名，value是文件路径
// 返回: 请求对象和错误
func CreateFileUploadRequest(url string, params map[string]string, fileParams map[string]string) (*http.Request, error) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	// 添加普通表单字段
	for key, val := range params {
		if err := writer.WriteField(key, val); err != nil {
			return nil, err
		}
	}

	// 添加文件字段
	for fieldName, filePath := range fileParams {
		file, err := os.Open(filePath)
		if err != nil {
			return nil, err
		}
		defer file.Close()

		filename := filepath.Base(filePath)
		part, err := writer.CreateFormFile(fieldName, filename)
		if err != nil {
			return nil, err
		}

		_, err = io.Copy(part, file)
		if err != nil {
			return nil, err
		}
	}

	// 关闭writer
	err := writer.Close()
	if err != nil {
		return nil, err
	}

	// 创建请求
	req, err := http.NewRequest("POST", url, body)
	if err != nil {
		return nil, err
	}

	// 设置Content-Type
	req.Header.Set("Content-Type", writer.FormDataContentType())

	return req, nil
}