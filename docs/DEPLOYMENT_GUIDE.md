# 锦囊 MVP 部署验证指南

## 概述

本文档提供完整的本地 Docker 部署验证流程，确保所有 10 个 Change 功能在容器环境中正常运行。

## 部署架构

```
┌─────────────────────────────────────────────────────────┐
│                      Docker Compose                      │
├─────────────────────────────────────────────────────────┤
│  ┌──────────────┐   ┌──────────────┐   ┌─────────────┐  │
│  │   jinang-    │   │   jinang-    │   │   jinang-   │  │
│  │   backend    │◄──│   mysql      │   │   redis     │  │
│  │   :18080     │   │   :13306     │   │   :6379     │  │
│  └──────────────┘   └──────────────┘   └─────────────┘  │
│         ▲                                               │
│         │                                               │
│  ┌──────────────┐                                      │
│  │   jinang-    │                                      │
│  │   migrate    │ (一次性运行)                         │
│  └──────────────┘                                      │
└─────────────────────────────────────────────────────────┘
```

## 文件清单

| 文件 | 用途 |
|-----|-----|
| `Dockerfile.backend` | 后端服务镜像构建 |
| `docker-compose.yml` | 完整服务编排 |
| `.env.example` | 环境变量模板 |
| `scripts/deploy-local.sh` | 部署脚本 |
| `scripts/test-api.sh` | API 测试脚本 |

## 部署步骤

### 1. 环境准备

```bash
# 1. 确保 Docker 和 Docker Compose 已安装
docker --version
docker-compose --version  # 或 docker compose version

# 2. 克隆/进入项目目录
cd /home/fanghaitao/jinang-mvp

# 3. 复制环境变量模板
cp .env.example .env

# 4. 编辑 .env 文件，填入实际密钥
vim .env
```

### 2. 构建镜像

```bash
# 构建所有镜像
./scripts/deploy-local.sh start

# 或手动构建
docker-compose build --no-cache
```

### 3. 启动服务

```bash
# 完整启动（自动迁移数据库）
./scripts/deploy-local.sh start

# 服务状态检查
./scripts/deploy-local.sh status
```

### 4. 验证部署

```bash
# 健康检查
curl http://localhost:18080/healthz
curl http://localhost:18080/ready

# 完整 API 测试
./scripts/test-api.sh
```

## 验证清单

### 基础服务验证

- [ ] MySQL 服务正常 (端口 13306)
- [ ] Redis 服务正常 (端口 6379)
- [ ] 后端 API 服务正常 (端口 18080)
- [ ] 健康检查端点返回 200
- [ ] 数据库迁移成功执行

### 功能链路验证

#### 链路 1: 用户认证
```bash
# 测试微信登录 (模拟)
curl -X POST http://localhost:18080/api/v1/auth/login/wechat \
  -H "Content-Type: application/json" \
  -d '{"code":"test_code","appid":"test_appid"}'

# 期望: 返回 token 和用户信息
```

#### 链路 2: 联系人管理
```bash
# 需要登录后的 Token
TOKEN="your_jwt_token"

# 创建联系人
curl -X POST http://localhost:18080/api/v1/contacts \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"测试","birthday":"1990-01-01","relation":"friend"}'

# 期望: 联系人创建成功，自动触发生日锦囊创建
```

#### 链路 3: 日历节点
```bash
# 获取系统节日
curl http://localhost:18080/api/v1/nodes \
  -H "Authorization: Bearer $TOKEN"

# 创建用户节点
curl -X POST http://localhost:18080/api/v1/nodes \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"type":"anniversary","title":"纪念日","node_date":"2026-12-25"}'
```

#### 链路 4: 日常锦囊
```bash
# 触发日常生成 (admin 接口)
curl -X POST http://localhost:18080/api/v1/_cron/daily/generate \
  -H "Authorization: Bearer $TOKEN"

# 获取今日锦囊
curl http://localhost:18080/api/v1/pouch/daily \
  -H "Authorization: Bearer $TOKEN"

# 开锦囊
curl -X POST http://localhost:18080/api/v1/pouch/1/open \
  -H "Authorization: Bearer $TOKEN"
```

#### 链路 5: 专项锦囊
```bash
# 获取配额
curl http://localhost:18080/api/v1/pouch/special/quota \
  -H "Authorization: Bearer $TOKEN"

# 获取场景列表
curl http://localhost:18080/api/v1/pouch/special/scenes \
  -H "Authorization: Bearer $TOKEN"

# 生成专项锦囊
curl -X POST http://localhost:18080/api/v1/pouch/special/generate \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"scene":"gift","params":{"budget":200,"recipient":"朋友"}}'
```

#### 链路 6: 分享与邀请
```bash
# 生成邀请链接
curl http://localhost:18080/api/v1/share/invite/link \
  -H "Authorization: Bearer $TOKEN"

# 记录分享回调
curl -X POST http://localhost:18080/api/v1/share/callback \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"kind":"invite","channel":"mp","target_id":"invite_123"}'
```

#### 链路 7: 用户中心
```bash
# 个人资料
curl http://localhost:18080/api/v1/user/profile \
  -H "Authorization: Bearer $TOKEN"

# 锦囊历史
curl http://localhost:18080/api/v1/user/pouches \
  -H "Authorization: Bearer $TOKEN"

# 数据导出
curl -X POST http://localhost:18080/api/v1/user/export \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"format":"json"}'
```

#### 链路 8: 埋点与限流
```bash
# 匿名埋点上报
curl -X POST http://localhost:18080/api/v1/events/batch \
  -H "Content-Type: application/json" \
  -d '{"events":[{"name":"page_view","ts":1234567890}],"anon_id":"anon_test"}'

# 限流测试 (10 次快速请求)
for i in {1..10}; do
  curl -s -o /dev/null -w "%{http_code}\n" \
    http://localhost:18080/api/v1/healthz
done
```

### 数据库验证

```bash
# 进入 MySQL 容器
docker-compose exec mysql mysql -ujinang -pjinang_dev_pwd jinang

# 验证表结构
SHOW TABLES;

# 验证关键表数据
SELECT COUNT(*) FROM users;
SELECT COUNT(*) FROM contacts;
SELECT COUNT(*) FROM pouches;
SELECT COUNT(*) FROM events;
```

### Redis 验证

```bash
# 进入 Redis 容器
docker-compose exec redis redis-cli

# 检查连接数
INFO clients

# 检查限流 key
KEYS ratelimit:*
```

## 故障排查

### 服务启动失败

```bash
# 查看日志
docker-compose logs backend
docker-compose logs mysql
docker-compose logs redis

# 检查端口占用
netstat -tlnp | grep 18080
netstat -tlnp | grep 13306
netstat -tlnp | grep 6379
```

### 数据库连接失败

```bash
# 检查 MySQL 健康状态
docker-compose ps

# 手动连接测试
docker-compose exec mysql mysql -uroot -p -e "SELECT 1"

# 重新运行迁移
docker-compose run --rm migrate
```

### 权限问题

```bash
# 修复脚本权限
chmod +x scripts/*.sh

# Docker 权限（Linux）
sudo usermod -aG docker $USER
```

## 生产部署建议

### 1. 环境变量安全

- 使用 Docker Secrets 或 Kubernetes Secrets
- JWT Secret 必须更换为强随机字符串（32+ 字符）
- 数据库密码使用复杂随机字符串

### 2. 数据库配置

```yaml
# docker-compose.prod.yml 增加
mysql:
  environment:
    MYSQL_ROOT_PASSWORD: <强密码>
    MYSQL_PASSWORD: <强密码>
  volumes:
    - mysql_data:/var/lib/mysql
    - ./mysql/my.cnf:/etc/mysql/conf.d/my.cnf  # 生产配置
```

### 3. 网络隔离

```yaml
networks:
  frontend:
    driver: bridge
  backend:
    driver: bridge
    internal: true  # 内部网络，不暴露到外部
```

### 4. 监控与日志

```yaml
# 增加日志轮转
logging:
  driver: "json-file"
  options:
    max-size: "10m"
    max-file: "3"
```

## 回滚方案

```bash
# 1. 停止服务
./scripts/deploy-local.sh stop

# 2. 回滚到上一版本（使用旧镜像）
docker-compose up -d --no-build

# 3. 数据库回滚（如有必要）
# 使用备份恢复
```

## 验证完成标准

所有以下检查项通过后，部署验证完成：

- [ ] Docker 镜像构建成功
- [ ] 所有服务正常启动
- [ ] 数据库迁移成功
- [ ] 健康检查 API 返回 200
- [ ] 基础 API 测试通过 (./scripts/test-api.sh)
- [ ] 8 条业务链路手动验证通过
- [ ] 限流功能验证
- [ ] 埋点数据入库验证

## 文档更新记录

| 日期 | 版本 | 更新内容 |
|-----|-----|---------|
| 2026-07-02 | v1.0 | 初始部署验证指南 |
