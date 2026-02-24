package file

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
)

// Uploader 文件上传器
type Uploader struct {
	serverURL string
	token     string
}

// NewUploader 创建新的上传器
func NewUploader(serverURL, token string) *Uploader {
	return &Uploader{
		serverURL: serverURL,
		token:     token,
	}
}

// UploadResponse 上传响应
type UploadResponse struct {
	URL       string `json:"url"`
	ExpiresAt int64  `json:"expires_at"`
	Size      int64  `json:"size"`
	Name      string `json:"name"`
}

// Upload 上传文件
func (u *Uploader) Upload(filePath string) (*UploadResponse, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	// 检查文件大小
	fileInfo, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("failed to stat file: %w", err)
	}

	if fileInfo.Size() > 100*1024*1024 {
		return nil, errors.New("FILE_TOO_LARGE: 文件大小超过100MB限制")
	}

	// 创建 multipart 请求
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	part, err := writer.CreateFormFile("file", filepath.Base(filePath))
	if err != nil {
		return nil, err
	}

	_, err = io.Copy(part, file)
	if err != nil {
		return nil, err
	}

	writer.Close()

	// 构建上传 URL（移除 /ws 路径，替换为 /upload）
	uploadURL := u.getUploadURL()

	// 发送请求
	req, err := http.NewRequest("POST", uploadURL, body)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+u.token)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("upload request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("upload failed with status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var result UploadResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}

// UploadBytes 上传字节数据（用于图片）
func (u *Uploader) UploadBytes(data []byte, filename string) (*UploadResponse, error) {
	// 检查大小
	if len(data) > 100*1024*1024 {
		return nil, errors.New("FILE_TOO_LARGE: 文件大小超过100MB限制")
	}

	// 创建 multipart 请求
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return nil, err
	}

	_, err = part.Write(data)
	if err != nil {
		return nil, err
	}

	writer.Close()

	// 构建上传 URL
	uploadURL := u.getUploadURL()

	// 发送请求
	req, err := http.NewRequest("POST", uploadURL, body)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+u.token)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("upload request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("upload failed with status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var result UploadResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}

// getUploadURL 从 WebSocket URL 转换为上传 URL
func (u *Uploader) getUploadURL() string {
	// serverURL 格式: wss://xxx.workers.dev/ws
	// 需要转换为: https://xxx.workers.dev/upload
	url := u.serverURL
	url = replacePrefix(url, "wss://", "https://")
	url = replacePrefix(url, "ws://", "http://")
	url = replaceSuffix(url, "/ws", "/upload")
	return url
}

func replacePrefix(s, old, new string) string {
	if len(s) >= len(old) && s[:len(old)] == old {
		return new + s[len(old):]
	}
	return s
}

func replaceSuffix(s, old, new string) string {
	if len(s) >= len(old) && s[len(s)-len(old):] == old {
		return s[:len(s)-len(old)] + new
	}
	return s
}
