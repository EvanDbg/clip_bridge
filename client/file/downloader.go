package file

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

// Downloader 文件下载器
type Downloader struct {
	token string
}

// NewDownloader 创建新的下载器
func NewDownloader(token string) *Downloader {
	return &Downloader{
		token: token,
	}
}

// Download 下载文件到指定目录
func (d *Downloader) Download(url, saveDir string) (string, error) {
	// 创建请求
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", "Bearer "+d.token)

	// 发送请求
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("download request failed: %w", err)
	}
	defer resp.Body.Close()

	// 检查状态码
	if resp.StatusCode == 404 || resp.StatusCode == 410 {
		return "", fmt.Errorf("文件已过期或不存在")
	}

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("download failed with status: %d", resp.StatusCode)
	}

	// 提取文件名
	fileName := filepath.Base(url)
	savePath := filepath.Join(saveDir, fileName)

	// 确保目录存在
	if err := os.MkdirAll(saveDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory: %w", err)
	}

	// 保存文件
	out, err := os.Create(savePath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to save file: %w", err)
	}

	return savePath, nil
}

// DownloadToBytes 下载文件到内存（用于图片）
func (d *Downloader) DownloadToBytes(url string) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+d.token)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("download failed with status: %d", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}
