#!/bin/bash
# SSL 证书生成脚本 (Let's Encrypt)

set -e

DOMAIN="${1:-api.jinang.example.com}"
EMAIL="${2:-admin@example.com}"

echo "=================================="
echo "Let's Encrypt SSL 证书申请"
echo "域名: $DOMAIN"
echo "邮箱: $EMAIL"
echo "=================================="

# 检查 certbot
if ! command -v certbot &> /dev/null; then
    echo "安装 certbot..."
    apt-get update
    apt-get install -y certbot python3-certbot-nginx
fi

# 确保目录存在
mkdir -p /opt/jinang/nginx/ssl
mkdir -p /opt/jinang/nginx/www/.well-known/acme-challenge

# 申请证书
echo "申请证书..."
certbot certonly \
    --manual \
    --preferred-challenges dns \
    --agree-tos \
    --no-eff-email \
    --email "$EMAIL" \
    -d "$DOMAIN"

# 复制证书到项目目录
CERT_PATH="/etc/letsencrypt/live/$DOMAIN"
if [ -d "$CERT_PATH" ]; then
    cp "$CERT_PATH/fullchain.pem" /opt/jinang/nginx/ssl/
    cp "$CERT_PATH/privkey.pem" /opt/jinang/nginx/ssl/
    echo "✅ 证书已复制到 /opt/jinang/nginx/ssl/"
else
    echo "❌ 证书目录不存在: $CERT_PATH"
    exit 1
fi

# 配置自动续期
echo "配置自动续期..."
echo "0 0,12 * * * root certbot renew --quiet --deploy-hook 'docker restart jinang-nginx'" \
    > /etc/cron.d/certbot-jinang

echo ""
echo "✅ SSL 证书配置完成!"
echo "证书路径: /opt/jinang/nginx/ssl/"
echo "续期配置: /etc/cron.d/certbot-jinang"
echo ""
echo "注意: DNS 验证需要手动添加 TXT 记录"
echo "请按照 certbot 提示操作"
