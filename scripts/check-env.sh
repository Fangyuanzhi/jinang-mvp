#!/bin/bash
# 环境变量检查脚本

ENV_FILE="${1:-.env.production}"

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

errors=0
warnings=0

print_error() {
    echo -e "${RED}❌ $1${NC}"
    ((errors++))
}

print_warning() {
    echo -e "${YELLOW}⚠️  $1${NC}"
    ((warnings++))
}

print_ok() {
    echo -e "${GREEN}✅ $1${NC}"
}

check_var() {
    local var=$1
    local min_len=${2:-1}
    local is_secret=${3:-false}
    
    value=$(grep "^${var}=" "$ENV_FILE" 2>/dev/null | cut -d'=' -f2-)
    
    if [ -z "$value" ]; then
        print_error "未设置: $var"
        return
    fi
    
    if [[ "$value" == "<"* ]] || [[ "$value" == "your_"* ]] || [[ "$value" == "请填写"* ]]; then
        print_error "占位符未替换: $var = $value"
        return
    fi
    
    if [ ${#value} -lt $min_len ]; then
        print_error "长度不足 (${#value} < $min_len): $var"
        return
    fi
    
    if [ "$is_secret" = true ] && [ ${#value} -lt 32 ]; then
        print_warning "密钥长度建议 >= 32: $var (当前 ${#value})"
    fi
    
    if [ "$is_secret" = true ]; then
        print_ok "$var = $(echo "$value" | cut -c1-8)... (已隐藏)"
    else
        print_ok "$var = $value"
    fi
}

echo "=========================================="
echo "  环境变量检查: $ENV_FILE"
echo "=========================================="
echo ""

if [ ! -f "$ENV_FILE" ]; then
    print_error "文件不存在: $ENV_FILE"
    exit 1
fi

echo "[应用配置]"
check_var "APP_ENV" 1
check_var "APP_PORT" 1
check_var "APP_JWT_SECRET" 32 true
check_var "APP_SIGN_SECRET" 32 true

echo ""
echo "[微信配置]"
check_var "WECHAT_MP_APPID" 10
check_var "WECHAT_MP_SECRET" 10 true
check_var "WECHAT_H5_APPID" 10
check_var "WECHAT_H5_SECRET" 10 true

echo ""
echo "[短信配置]"
check_var "SMS_ACCESS_KEY" 5
check_var "SMS_SECRET" 5 true
check_var "SMS_SIGN_NAME" 2
check_var "SMS_TEMPLATE_CODE" 5

echo ""
echo "[OSS配置]"
check_var "OSS_ENDPOINT" 10
check_var "OSS_ACCESS_KEY" 5
check_var "OSS_SECRET" 5 true
check_var "OSS_BUCKET" 3

echo ""
echo "[数据库配置]"
check_var "DB_HOST" 3
check_var "DB_PORT" 1
check_var "DB_USER" 1
check_var "DB_PASSWORD" 8 true
check_var "DB_NAME" 1

echo ""
echo "[Redis配置]"
check_var "REDIS_ADDR" 5
check_var "REDIS_PASSWORD" 0 true
check_var "REDIS_DB" 1

echo ""
echo "=========================================="
echo "检查结果: 错误 $errors, 警告 $warnings"
echo "=========================================="

if [ $errors -gt 0 ]; then
    exit 1
else
    echo -e "${GREEN}✅ 检查通过，可以部署${NC}"
    exit 0
fi
