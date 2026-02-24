package tray

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
)

// generateCircleIcon 生成圆形图标
func generateCircleIcon(c color.RGBA, size int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	center := float64(size) / 2
	radius := float64(size) / 2 * 0.8

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx := float64(x) - center + 0.5
			dy := float64(y) - center + 0.5
			dist := dx*dx + dy*dy

			if dist <= radius*radius {
				// 内部填充颜色
				img.Set(x, y, c)
			} else if dist <= (radius+1.5)*(radius+1.5) {
				// 边缘抗锯齿
				alpha := uint8(float64(c.A) * (1 - (dist-radius*radius)/((radius+1.5)*(radius+1.5)-radius*radius)))
				img.Set(x, y, color.RGBA{c.R, c.G, c.B, alpha})
			} else {
				// 透明背景
				img.Set(x, y, color.RGBA{0, 0, 0, 0})
			}
		}
	}

	var buf bytes.Buffer
	png.Encode(&buf, img)
	return buf.Bytes()
}

// 预生成的图标缓存
var (
	iconRed    []byte
	iconGreen  []byte
	iconYellow []byte
	iconBlue   []byte
	iconGray   []byte
)

func init() {
	size := 64 // macOS 推荐 22x22 或 64x64

	// 红色 - 离线/错误
	iconRed = generateCircleIcon(color.RGBA{220, 53, 69, 255}, size)

	// 绿色 - 在线
	iconGreen = generateCircleIcon(color.RGBA{40, 167, 69, 255}, size)

	// 黄色 - 上传中
	iconYellow = generateCircleIcon(color.RGBA{255, 193, 7, 255}, size)

	// 蓝色 - 下载中
	iconBlue = generateCircleIcon(color.RGBA{0, 123, 255, 255}, size)

	// 灰色 - 暂停
	iconGray = generateCircleIcon(color.RGBA{108, 117, 125, 255}, size)
}

func getIconRed() []byte {
	return iconRed
}

func getIconGreen() []byte {
	return iconGreen
}

func getIconYellow() []byte {
	return iconYellow
}

func getIconBlue() []byte {
	return iconBlue
}

func getIconGray() []byte {
	return iconGray
}
