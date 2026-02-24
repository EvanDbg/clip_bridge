#!/bin/bash
# ClipBridge 调试测试脚本
# 用于诊断 Windows → Mac 剪切板同步问题

echo "🔧 ClipBridge 剪切板同步调试测试"
echo "=================================="
echo ""
echo "📋 测试场景: Windows → Mac 同步"
echo ""
echo "✅ 前提条件已确认:"
echo "   - device_id 不重复 ✓"
echo ""
echo "🚀 开始测试..."
echo ""

# 进入build目录
cd "$(dirname "$0")/build"

# 检查配置
echo "📝 当前配置:"
cat config.json | jq '.'
echo ""

# 启动客户端
echo "🎯 启动 ClipBridge 客户端 (带详细日志)..."
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

# 运行客户端
../clipbridge-debug

echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "✅ 测试完成"
