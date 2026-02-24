# macOS .app Bundle 打包

ClipBridge 在 macOS 上需要打包成 .app bundle 才能正常显示托盘图标。

## 快速构建

```bash
# 构建 .app bundle
./build_macos_app.sh

# 运行应用（GUI 模式）
open build/ClipBridge.app

# 运行应用（查看日志）
build/ClipBridge.app/Contents/MacOS/clipbridge
```

## 配置文件

确保项目中存在以下任一配置文件，构建脚本会自动复制到应用中：
- `build/config.json`（优先）
- `config.json`（项目根目录）

配置文件会被复制到：`build/ClipBridge.app/Contents/MacOS/config.json`

## 重新构建

每次修改配置或代码后，重新运行构建脚本：

```bash
./build_macos_app.sh
```

## 分发

将整个 `build/ClipBridge.app` 文件夹压缩后即可分发：

```bash
cd build
zip -r ClipBridge-macOS.zip ClipBridge.app
```

> **注意**：未签名的应用在其他 Mac 上首次运行时，需要在"系统偏好设置 > 安全性与隐私"中允许。
