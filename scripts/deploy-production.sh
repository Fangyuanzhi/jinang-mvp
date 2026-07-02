#!/bin/bash
set -e

# 锦囊 MVP 生产部署脚本
# 用法: ./scripts/deploy-production.sh <env-file> <host> [ssh-key]

ENV_FILE="${1:-.env.production}"
HOST="${2:-}"
SSH_KEY="${3:-~/.ssh/id_rsa}"

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

print_status() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# 检查参数
if [ -z "$HOST" ]; then
    echo "用法: $0 <env-file> <host> [ssh-key]"
    echo "示例: $0 .env.production 123.456.789.012 ~/.ssh/id_rsa"
    exit 1
fi

print_status "🚀 开始生产部署..."
print_status "环境文件: $ENV_FILE"
print_status "目标主机: $HOST"

# 1. 检查环境文件
if [ ! -f "$ENV_FILE" ]; then
    print_error "环境文件不存在: $ENV_FILE"
    print_error "请复制 .env.example 并填入真实配置: cp .env.example $ENV_FILE"
    exit 1
fi

# 检查关键配置
print_status "🔍 检查环境配置..."
required_vars=("APP_JWT_SECRET" "APP_SIGN_SECRET" "WECHAT_MP_APPID" "WECHAT_MP_SECRET")
for var in "${required_vars[@]}"; do
    if ! grep -q "^$var=" "$ENV_FILE" || grep -q "^$var=<" "$ENV_FILE"; then
        print_error "未配置或无效: $var"
        exit 1
    fi
done
print_status "✅ 环境配置检查通过"

# 2. 构建镜像
print_status "📦 构建 Docker 镜像..."
docker-compose -f docker-compose.prod.yml build --no-cache

# 3. 保存镜像
print_status "💾 保存镜像..."
docker save jinang-mvp_backend:latest | gzip > /tmp/jinang-backend.tar.gz
print_status "✅ 镜像已保存: /tmp/jinang-backend.tar.gz ($(du -h /tmp/jinang-backend.tar.gz | cut -f1))"

# 4. 准备部署包
print_status "📂 准备部署文件..."
DEPLOY_DIR=$(mktemp -d)
cp /tmp/jinang-backend.tar.gz "$DEPLOY_DIR/"
cp "$ENV_FILE" "$DEPLOY_DIR/.env.production"
cp docker-compose.prod.yml "$DEPLOY_DIR/"
cp words.txt "$DEPLOY_DIR/"
cp -r scripts/nginx "$DEPLOY_DIR/" 2>/dev/null || mkdir -p "$DEPLOY_DIR/nginx"

# 创建远程部署脚本
cat > "$DEPLOY_DIR/remote-deploy.sh" << 'REMOTESCRIPT'
#!/bin/bash
set -e

cd /opt/jinang

# 加载镜像
print_status() { echo "[INFO] $1"; }

print_status "📥 加载 Docker 镜像..."
docker load < jinang-backend.tar.gz

# 停止旧服务
print_status "🛑 停止旧服务..."
docker-compose -f docker-compose.prod.yml down || true

# 启动新服务
print_status "🚀 启动新服务..."
docker-compose -f docker-compose.prod.yml up -d

# 等待服务启动
print_status "⏳ 等待服务启动..."
sleep 10

# 健康检查
print_status "🏥 健康检查..."
for i in {1..10}; do
    if curl -sf http://localhost:18080/healthz > /dev/null; then
        print_status "✅ 服务健康检查通过"
        break
    fi
    if [ $i -eq 10 ]; then
        echo "❌ 服务启动失败"
        docker logs jinang-backend --tail 50
        exit 1
    fi
    echo "等待服务启动... ($i/10)"
    sleep 5
done

# 清理旧镜像
print_status "🧹 清理旧镜像..."
docker image prune -f

print_status "🎉 部署完成!"
print_status "访问: https://api.your-domain.com/healthz"
REMOTESCRIPT

chmod +x "$DEPLOY_DIR/remote-deploy.sh"

# 5. 上传到服务器
print_status "📤 上传到服务器..."

# 确保远程目录存在
ssh -i "$SSH_KEY" -o StrictHostKeyChecking=no "root@$HOST" "mkdir -p /opt/jinang" || {
    print_error "无法连接到服务器 $HOST"
    exit 1
}

# 上传文件
scp -i "$SSH_KEY" -o StrictHostKeyChecking=no -r "$DEPLOY_DIR/*" "root@$HOST:/opt/jinang/"

# 6. 执行远程部署
print_status "🔧 执行远程部署..."
ssh -i "$SSH_KEY" -o StrictHostKeyChecking=no "root@$HOST" "cd /opt/jinang && bash remote-deploy.sh"

# 7. 本地验证
print_status "🧪 验证部署..."
sleep 5

HEALTH_URL="https://api.$(grep '^DOMAIN=' "$ENV_FILE" 2>/dev/null | cut -d= -f2 || echo '$HOST')/healthz"
if curl -sf "$HEALTH_URL" > /dev/null 2>&1; then
    print_status "✅ 远程验证通过: $HEALTH_URL"
else
    print_warning "⚠️ 远程验证失败，请手动检查: $HEALTH_URL"
fi

# 8. 清理
print_status "🧹 清理临时文件..."
rm -rf "$DEPLOY_DIR" /tmp/jinang-backend.tar.gz

print_status "🎉 生产部署完成!"
echo ""
echo "后续步骤:"
echo "1. 配置域名解析指向: $HOST"
echo "2. 申请并配置 SSL 证书"
echo "3. 测试微信登录功能"
echo "4. 提交小程序审核"
