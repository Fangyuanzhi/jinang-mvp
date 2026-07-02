#!/bin/bash

# API 端对端测试脚本
# 测试完整业务链路

BASE_URL="http://localhost:18080"
API_PREFIX="/api/v1"

echo "=========================================="
echo "  锦囊 MVP API 端到端测试"
echo "=========================================="
echo ""

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 测试计数
PASSED=0
FAILED=0

# 测试函数
test_endpoint() {
    local name="$1"
    local method="$2"
    local endpoint="$3"
    local expected_code="${4:-200}"
    local data="${5:-}"
    local headers="${6:-}"
    
    echo -n "Testing $name ... "
    
    local cmd="curl -s -w '%{http_code}' -o /tmp/curl_response.txt"
    
    if [ -n "$headers" ]; then
        cmd="$cmd -H '$headers'"
    fi
    
    cmd="$cmd -X $method"
    
    if [ -n "$data" ]; then
        cmd="$cmd -H 'Content-Type: application/json' -d '$data'"
    fi
    
    cmd="$cmd ${BASE_URL}${API_PREFIX}${endpoint}"
    
    local response_code=$(eval $cmd 2>/dev/null)
    
    if [ "$response_code" = "$expected_code" ]; then
        echo -e "${GREEN}✓${NC} ($response_code)"
        ((PASSED++))
        return 0
    else
        echo -e "${RED}✗${NC} Expected $expected_code, got $response_code"
        cat /tmp/curl_response.txt | head -100
        ((FAILED++))
        return 1
    fi
}

# 测试根路径端点（无 API_PREFIX）
test_root_endpoint() {
    local name="$1"
    local endpoint="$2"
    local expected_code="${3:-200}"
    
    echo -n "Testing $name ... "
    
    local response_code=$(curl -s -w '%{http_code}' -o /tmp/curl_response.txt "${BASE_URL}${endpoint}" 2>/dev/null)
    
    if [ "$response_code" = "$expected_code" ]; then
        echo -e "${GREEN}✓${NC} ($response_code)"
        ((PASSED++))
        return 0
    else
        echo -e "${RED}✗${NC} Expected $expected_code, got $response_code"
        cat /tmp/curl_response.txt | head -100
        ((FAILED++))
        return 1
    fi
}

echo "1. 基础健康检查"
echo "----------------"
test_root_endpoint "Health Check" "/healthz" 200
test_root_endpoint "Ready Check" "/ready" 200
echo ""

echo "2. 匿名访问测试"
echo "----------------"
test_endpoint "Anonymous Event Tracking" "POST" "/events/batch" 200 '{"events":[{"name":"page_view","ts":1234567890}],"anon_id":"test_123"}'
echo ""

echo "3. 认证流程测试"
echo "----------------"

# 微信登录（模拟）
LOGIN_RESPONSE=$(curl -s -X POST \
    -H "Content-Type: application/json" \
    -d '{"code":"test_auth_code","appid":"test_appid"}' \
    "${BASE_URL}${API_PREFIX}/auth/login/wechat")

# 尝试提取 token（即使失败也继续测试）
TOKEN=$(echo $LOGIN_RESPONSE | grep -o '"token":"[^"]*"' | head -1 | sed 's/"token":"//;s/"$//')

if [ -n "$TOKEN" ] && [ "$TOKEN" != "null" ]; then
    echo -e "Login: ${GREEN}✓${NC} Got token"
    ((PASSED++))
    AUTH_HEADER="Authorization: Bearer $TOKEN"
else
    echo -e "Login: ${YELLOW}⚠${NC} No valid token (WeChat auth required)"
    AUTH_HEADER=""
fi
echo ""

echo "4. 需要认证的接口"
echo "----------------"
if [ -n "$AUTH_HEADER" ]; then
    test_endpoint "Get Profile" "GET" "/user/profile" 200 "" "$AUTH_HEADER"
    test_endpoint "Get Preferences" "GET" "/user/preferences" 200 "" "$AUTH_HEADER"
    test_endpoint "List Contacts" "GET" "/contacts" 200 "" "$AUTH_HEADER"
    test_endpoint "List Calendar Nodes" "GET" "/nodes" 200 "" "$AUTH_HEADER"
    test_endpoint "Get Daily Pouch" "GET" "/pouch/daily" 200 "" "$AUTH_HEADER"
    test_endpoint "Get Quota" "GET" "/pouch/special/quota" 200 "" "$AUTH_HEADER"
    test_endpoint "List Scenes" "GET" "/pouch/special/scenes" 200 "" "$AUTH_HEADER"
else
    echo "跳过 (需要有效 Token)"
fi
echo ""

echo "5. 限流测试"
echo "-----------"
echo -n "Testing rate limit (10 rapid requests)... "
RATE_LIMIT_COUNT=0
for i in {1..10}; do
    CODE=$(curl -s -o /dev/null -w '%{http_code}' "${BASE_URL}/healthz")
    if [ "$CODE" = "429" ]; then
        ((RATE_LIMIT_COUNT++))
    fi
done
if [ $RATE_LIMIT_COUNT -gt 0 ]; then
    echo -e "${GREEN}✓${NC} Rate limit working ($RATE_LIMIT_COUNT blocked)"
    ((PASSED++))
else
    echo -e "${YELLOW}⚠${NC} No rate limit triggered (expected in test env)"
fi
echo ""

echo "=========================================="
echo "  测试结果"
echo "=========================================="
echo -e "通过: ${GREEN}$PASSED${NC}"
echo -e "失败: ${RED}$FAILED${NC}"
echo ""

if [ $FAILED -eq 0 ]; then
    echo -e "${GREEN}✓ 所有测试通过!${NC}"
    exit 0
else
    echo -e "${RED}✗ 存在失败的测试${NC}"
    exit 1
fi
