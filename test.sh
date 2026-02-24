#!/bin/bash

# ClipBridge 测试脚本

echo "🧪 ClipBridge Test Suite"
echo "========================"
echo ""

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 测试计数器
PASS=0
FAIL=0

# 检查配置文件
echo "📋 Step 1: Checking configuration..."
if [ -f "config.json" ]; then
    echo -e "${GREEN}✓${NC} config.json exists"
    ((PASS++))
    
    # 验证 JSON 格式
    if command -v jq &> /dev/null; then
        if jq empty config.json 2>/dev/null; then
            echo -e "${GREEN}✓${NC} config.json is valid JSON"
            ((PASS++))
        else
            echo -e "${RED}✗${NC} config.json is invalid JSON"
            ((FAIL++))
        fi
    else
        echo -e "${YELLOW}⚠${NC} jq not installed, skipping JSON validation"
    fi
else
    echo -e "${RED}✗${NC} config.json not found"
    echo -e "${YELLOW}→${NC} Run: cp config.json.example config.json"
    ((FAIL++))
fi
echo ""

# 检查 Go 环境
echo "🔧 Step 2: Checking Go environment..."
if command -v go &> /dev/null; then
    GO_VERSION=$(go version)
    echo -e "${GREEN}✓${NC} Go is installed: $GO_VERSION"
    ((PASS++))
else
    echo -e "${RED}✗${NC} Go is not installed"
    ((FAIL++))
fi
echo ""

# 检查依赖
echo "📦 Step 3: Checking Go dependencies..."
if [ -f "go.mod" ]; then
    echo -e "${GREEN}✓${NC} go.mod exists"
    ((PASS++))
    
    # 尝试下载依赖
    echo "   Downloading dependencies..."
    if go mod download 2>/dev/null; then
        echo -e "${GREEN}✓${NC} Dependencies downloaded"
        ((PASS++))
    else
        echo -e "${RED}✗${NC} Failed to download dependencies"
        ((FAIL++))
    fi
else
    echo -e "${RED}✗${NC} go.mod not found"
    ((FAIL++))
fi
echo ""

# 编译测试
echo "🔨 Step 4: Testing build..."
if go build -o /tmp/clipbridge-test client/main.go 2>/dev/null; then
    echo -e "${GREEN}✓${NC} Build successful"
    ((PASS++))
    rm -f /tmp/clipbridge-test
else
    echo -e "${RED}✗${NC} Build failed"
    echo -e "${YELLOW}→${NC} Run: go build client/main.go"
    ((FAIL++))
fi
echo ""

# 检查 Cloudflare 配置
echo "☁️  Step 5: Checking Cloudflare configuration..."
if [ -f "cloudflare/wrangler.toml" ]; then
    echo -e "${GREEN}✓${NC} wrangler.toml exists"
    ((PASS++))
else
    echo -e "${RED}✗${NC} wrangler.toml not found"
    ((FAIL++))
fi

if [ -f "cloudflare/worker.js" ]; then
    echo -e "${GREEN}✓${NC} worker.js exists"
    ((PASS++))
else
    echo -e "${RED}✗${NC} worker.js not found"
    ((FAIL++))
fi

if [ -f "cloudflare/durable-object.js" ]; then
    echo -e "${GREEN}✓${NC} durable-object.js exists"
    ((PASS++))
else
    echo -e "${RED}✗${NC} durable-object.js not found"
    ((FAIL++))
fi
echo ""

# 测试结果汇总
echo "========================"
echo "📊 Test Results:"
echo -e "   ${GREEN}Passed:${NC} $PASS"
echo -e "   ${RED}Failed:${NC} $FAIL"
echo ""

if [ $FAIL -eq 0 ]; then
    echo -e "${GREEN}✅ All tests passed!${NC}"
    echo ""
    echo "Next steps:"
    echo "  1. Deploy Worker: cd cloudflare && wrangler deploy"
    echo "  2. Configure config.json with your Worker URL and Token"
    echo "  3. Run client: go run client/main.go"
    exit 0
else
    echo -e "${RED}❌ Some tests failed. Please fix the issues above.${NC}"
    exit 1
fi
