package util

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	Timeout = 30 * time.Minute
)

func HttpPostJsonObject(url string, body interface{}) (respBody []byte, code int, err error) {
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, 0, err
	}
	return HttpPostJson(url, jsonBody)
}

func HttpPostJson(url string, body []byte) (respBody []byte, code int, err error) {
	return HttpPostJsonWithToken(url, "", body)
}

func HttpGet(url string) (respBody []byte, code int, err error) {
	return HttpGetWithToken(url, "")
}

func HttpGetWithBody(url string, body []byte) (respBody []byte, code int, err error) {
	return httpJsonWithToken("GET", url, "", body)
}

func HttpGetWithQueryParams(url string, params map[string]string) (respBody []byte, code int, err error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, 0, err
	}

	q := req.URL.Query()
	for k, v := range params {
		q.Add(k, v)
	}
	req.URL.RawQuery = q.Encode()
	client := &http.Client{
		Timeout: Timeout,
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	respBody, err = io.ReadAll(resp.Body)
	if err != nil {
		return nil, 0, err
	}
	return respBody, resp.StatusCode, nil
}

func HttpPostJsonWithToken(url, token string, body []byte) (respBody []byte, code int, err error) {
	return httpJsonWithToken("POST", url, token, body)
}

func httpJsonWithToken(method, url, token string, body []byte) (respBody []byte, code int, err error) {
	req, err := http.NewRequest(method, url, bytes.NewBuffer(body))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{
		Timeout: Timeout,
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	respBody, err = io.ReadAll(resp.Body)
	if err != nil {
		return nil, 0, err
	}

	return respBody, resp.StatusCode, nil
}

func HttpGetWithToken(url, token string) (respBody []byte, code int, err error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{
		Timeout: Timeout,
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	respBody, err = io.ReadAll(resp.Body)
	if err != nil {
		return nil, 0, err
	}

	return respBody, resp.StatusCode, nil
}

func HttpPatchJsonWithToken(url, token string, body []byte) (respBody []byte, code int, err error) {
	return httpJsonWithToken("PATCH", url, token, body)
}

// HttpPostUrlEncoded sends form data using application/x-www-form-urlencoded content type
func HttpPostUrlEncoded(urlStr string, body map[string]string) (respBody []byte, code int, err error) {
	values := url.Values{}
	for k, v := range body {
		values.Add(k, v)
	}

	req, err := http.NewRequest("POST", urlStr, strings.NewReader(values.Encode()))
	if err != nil {
		return nil, 0, err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{
		Timeout: Timeout,
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	respBody, err = io.ReadAll(resp.Body)
	if err != nil {
		return nil, 0, err
	}

	return respBody, resp.StatusCode, nil
}

// HttpPostMultipartFormData sends multipart form data with files
func HttpPostMultipartFormData(urlStr string, formFields map[string]string, files map[string][]byte) (respBody []byte, code int, err error) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	// Add regular form fields
	for key, value := range formFields {
		fw, err := writer.CreateFormField(key)
		if err != nil {
			return nil, 0, err
		}
		_, err = fw.Write([]byte(value))
		if err != nil {
			return nil, 0, err
		}
	}

	// Add files
	for fieldName, fileContent := range files {
		fw, err := writer.CreateFormFile(fieldName, fieldName) // Use fieldName as filename
		if err != nil {
			return nil, 0, err
		}
		_, err = fw.Write(fileContent)
		if err != nil {
			return nil, 0, err
		}
	}

	// Close writer
	err = writer.Close()
	if err != nil {
		return nil, 0, err
	}

	req, err := http.NewRequest("POST", urlStr, body)
	if err != nil {
		return nil, 0, err
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())

	client := &http.Client{
		Timeout: Timeout,
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	respBody, err = io.ReadAll(resp.Body)
	if err != nil {
		return nil, 0, err
	}

	return respBody, resp.StatusCode, nil
}
