#!/bin/bash
set -e

# 本地 Docker 部署脚本
# 用法: ./scripts/deploy-local.sh [start|stop|restart|logs]

PROJECT_NAME="jinang-mvp"
COMPOSE_FILE="docker-compose.yml"

cd "$(dirname "$0")/.."

# 检查 .env 文件
if [ ! -f .env ]; then
    echo "⚠️  .env 文件不存在，使用默认配置"
    echo "建议复制 .env.example 并修改: cp .env.example .env"
fi

# 检查 Docker 是否安装
if ! command -v docker &> /dev/null; then
    echo "❌ Docker 未安装，请先安装 Docker"
    exit 1
fi

if ! command -v docker-compose &> /dev/null && ! docker compose version &> /dev/null; then
    echo "❌ Docker Compose 未安装"
    exit 1
fi

# 使用新版或旧版 compose 命令
if docker compose version &> /dev/null; then
    COMPOSE_CMD="docker compose"
else
    COMPOSE_CMD="docker-compose"
fi

case "${1:-start}" in
    start)
        echo "🚀 启动锦囊 MVP 服务..."
        $COMPOSE_CMD up -d --build
        
        echo ""
        echo "⏳ 等待服务启动..."
        sleep 10
        
        # 运行数据库迁移
        echo "🔄 执行数据库迁移..."
        $COMPOSE_CMD run --rm migrate || true
        
        echo ""
        echo "✅ 服务已启动!"
        echo ""
        echo "访问地址:"
        echo "  - API 服务: http://localhost:18080"
        echo "  - MySQL:    localhost:13306"
        echo "  - Redis:    localhost:6379"
        echo ""
        echo "健康检查: curl http://localhost:18080/healthz"
        ;;
    
    stop)
        echo "🛑 停止服务..."
        $COMPOSE_CMD down
        echo "✅ 服务已停止"
        ;;
    
    restart)
        echo "🔄 重启服务..."
        $COMPOSE_CMD down
        $COMPOSE_CMD up -d --build
        sleep 5
        echo "✅ 服务已重启"
        ;;
    
    logs)
        echo "📋 查看日志..."
        $COMPOSE_CMD logs -f
        ;;
    
    migrate)
        echo "🔄 执行数据库迁移..."
        $COMPOSE_CMD run --rm migrate
        ;;
    
    clean)
        echo "🧹 清理所有数据（包括数据库）..."
        read -p "确定要删除所有数据吗? (y/N) " -n 1 -r
        echo
        if [[ $REPLY =~ ^[Yy]$ ]]; then
            $COMPOSE_CMD down -v
            echo "✅ 数据已清理"
        else
            echo "已取消"
        fi
        ;;
    
    status)
        echo "📊 服务状态:"
        $COMPOSE_CMD ps
        ;;
    
    *)
        echo "用法: $0 [start|stop|restart|logs|migrate|clean|status]"
        exit 1
        ;;
esac
