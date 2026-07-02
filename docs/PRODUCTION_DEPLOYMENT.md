# 锦囊 MVP 生产部署准备指南

**目标**: 完成从开发环境到生产环境的迁移  
**预计时间**: 2-3 个工作日  
**最后更新**: 2026-07-02

---

## 1. 部署架构图

```
┌─────────────────────────────────────────────────────────────────┐
│                          用户层                                   │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────────┐ │
│  │ 微信小程序   │  │    H5      │  │      管理后台            │ │
│  │  (uni-app)  │  │  (uni-app)  │  │      (Future)          │ │
│  └──────┬──────┘  └──────┬──────┘  └─────────────────────────┘ │
└─────────┼────────────────┼─────────────────────────────────────┘
          │                │
          ▼                ▼
┌─────────────────────────────────────────────────────────────────┐
│                          接入层                                   │
│                    腾讯云/阿里云 CDN                            │
│                         (HTTPS)                                 │
└─────────────────────────┬───────────────────────────────────────┘
                          │
                          ▼
┌─────────────────────────────────────────────────────────────────┐
│                          服务层                                   │
│                      ┌─────────────┐                           │
│                      │   Nginx     │                           │
│                      │  (Reverse   │                           │
│                      │   Proxy)    │                           │
│                      └──────┬──────┘                           │
│                             │                                   │
│              ┌──────────────┼──────────────┐                  │
│              ▼              ▼              ▼                  │
│        ┌─────────┐    ┌─────────┐    ┌─────────┐               │
│        │Backend 1│    │Backend 2│    │Backend N│               │
│        │ :18080  │    │ :18081  │    │ :1808N  │               │
│        └────┬────┘    └────┬────┘    └────┬────┘               │
└─────────────┼──────────────┼──────────────┼──────────────────────┘
              │              │              │
              └──────────────┴──────────────┘
                             │
                             ▼
┌─────────────────────────────────────────────────────────────────┐
│                          数据层                                   │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────────┐  │
│  │  MySQL 8.0  │  │  Redis 7    │  │      OSS 存储          │  │
│  │  (主从集群)  │  │  (Cluster)  │  │   (阿里云/腾讯云)       │  │
│  │   :3306     │  │   :6379     │  │                         │  │
│  └─────────────┘  └─────────────┘  └─────────────────────────┘  │
└─────────────────────────────────────────────────────────────────┘
          │
          ▼
┌─────────────────────────────────────────────────────────────────┐
│                          第三方服务                              │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────────┐   │
│  │  微信API    │  │  短信服务   │  │      支付接口           │   │
│  │  (登录/支付) │  │ (阿里云短信) │  │   (微信支付)           │   │
│  └─────────────┘  └─────────────┘  └─────────────────────────┘   │
└─────────────────────────────────────────────────────────────────┘
```

---

## 2. 部署前检查清单

### 2.1 账号准备

| 服务 | 必需 | 推荐平台 | 预计时间 | 状态 |
|-----|------|---------|---------|------|
| 微信小程序账号 | ✅ 必需 | 微信公众平台 | 1-3 天 | ⬜ 待申请 |
| 企业认证 | ✅ 必需 | 微信 + 工商 | 3-7 天 | ⬜ 待认证 |
| 云服务器 | ✅ 必需 | 阿里云/腾讯云 | 即时 | ⬜ 待购买 |
| 域名 | ✅ 必需 | 阿里云/腾讯云 | 即时 | ⬜ 待注册 |
| 短信服务 | ✅ 必需 | 阿里云短信 | 即时 | ⬜ 待开通 |
| OSS 存储 | ⚠️ 推荐 | 阿里云OSS | 即时 | ⬜ 待开通 |
| SSL 证书 | ✅ 必需 | Let's Encrypt/云厂商 | 即时 | ⬜ 待申请 |
| 备案 | ⚠️ 国内必需 | 工信部 | 7-20 天 | ⬜ 待备案 |

### 2.2 技术准备

- [ ] 后端代码构建通过
- [ ] 前端代码构建通过
- [ ] 数据库迁移脚本测试
- [ ] 环境变量配置完成
- [ ] Docker 镜像构建
- [ ] 健康检查端点可访问
- [ ] 日志收集方案确定

---

## 3. 分步配置指南

### 步骤 1: 注册微信小程序 (1-3 天)

#### 1.1 注册流程

```
1. 访问 https://mp.weixin.qq.com
2. 点击"立即注册" -> 选择"小程序"
3. 填写邮箱 (未注册过微信服务的邮箱)
4. 邮箱验证 -> 设置密码
5. 主体信息登记:
   - 选择主体类型: 企业
   - 填写企业名称、营业执照注册号
   - 管理员信息 (姓名、手机号、身份证)
6. 提交审核，等待 1-3 个工作日
```

#### 1.2 获取关键配置

注册完成后，在"开发" -> "开发设置"中获取:

| 配置项 | 位置 | 用途 |
|-------|------|------|
| AppID (小程序ID) | 开发设置 -> AppID | 小程序唯一标识 |
| AppSecret | 开发设置 -> AppSecret | 服务端调用微信接口 |
| 服务器域名 | 开发设置 -> 服务器域名 | 配置 API 域名 |
| 业务域名 | 开发设置 -> 业务域名 | H5 页面域名 |

#### 1.3 配置服务器域名

需要配置的域名:
```
request合法域名:
  - https://api.jinang.example.com    (后端 API)
  
socket合法域名:
  - wss://api.jinang.example.com      (WebSocket，如需要)
  
uploadFile合法域名:
  - https://jinang-oss.example.com    (OSS 上传)
  
downloadFile合法域名:
  - https://jinang-oss.example.com    (OSS 下载)
```

### 步骤 2: 购买云服务器

#### 2.1 推荐配置

| 组件 | 开发环境 | 生产环境(起步) | 生产环境(推荐) |
|-----|---------|---------------|---------------|
| CPU | 2 核 | 2 核 | 4 核 |
| 内存 | 4 GB | 4 GB | 8 GB |
| 磁盘 | 50 GB SSD | 100 GB SSD | 200 GB SSD |
| 带宽 | 5 Mbps | 5 Mbps | 10 Mbps |
| 月流量 | 不限 | 1 TB | 5 TB |
| 预计费用 | - | ¥200-400/月 | ¥600-1000/月 |

#### 2.2 推荐厂商

**阿里云**
- 轻量应用服务器 (适合起步)
- ECS 共享型/计算型 (适合规模应用)
- 地址: https://www.aliyun.com

**腾讯云**
- 轻量应用服务器
- 云服务器 CVM
- 地址: https://cloud.tencent.com

#### 2.3 操作系统选择

推荐: **Ubuntu 22.04 LTS** 或 **CentOS 8 Stream**

```bash
# 购买后需要配置:
1. 安全组: 开放 22(SSH), 80(HTTP), 443(HTTPS), 18080(Backend)
2. 密钥对: 创建并下载 SSH 密钥
3. 初始密码: 设置 root 密码或使用密钥登录
```

### 步骤 3: 注册域名

#### 3.1 域名选择建议

```
推荐后缀优先级:
1. .com (国际通用，首选)
2. .cn (国内首选)
3. .com.cn (国内企业)
4. .app (应用类)
5. .net (备选)

命名建议:
- jinang.com (已被注册可能性高)
- jinangapp.com
- myjinang.com
- 51jinang.com
- jinang-gift.com
```

#### 3.2 域名注册平台

- 阿里云: https://wanwang.aliyun.com
- 腾讯云: https://dnspod.cloud.tencent.com
- GoDaddy: https://www.godaddy.com (国际)

#### 3.3 域名解析配置

购买后添加 DNS 记录:

```
类型    主机记录    记录值                  说明
A       api         <服务器IP>              API 服务
A       www         <服务器IP>              官网/落地页
CNAME   oss         <OSS域名>               文件存储
```

### 步骤 4: ICP 备案 (国内必需)

#### 4.1 备案流程

```
1. 域名实名认证 (1-2 天)
   - 域名注册商处完成实名认证
   
2. 准备备案材料:
   - 营业执照副本 (彩色扫描件)
   - 法人身份证正反面
   - 网站负责人身份证正反面
   - 网站负责人半身照片 (服务商提供幕布)
   
3. 在服务器提供商处提交备案:
   - 阿里云: 登录控制台 -> ICP备案
   - 腾讯云: 登录控制台 -> 网站备案
   
4. 等待审核:
   - 服务商初审: 1-2 天
   - 管局审核: 7-20 天
   
5. 备案成功后:
   - 在网站底部添加备案号
   - 链接到工信部网站
```

#### 4.2 备案期间部署方案

备案期间无法使用 80/443 端口，可以:
1. 使用非标准端口 (如 8080, 18080)
2. 先部署测试环境进行功能验证
3. 使用境外服务器临时部署 (不推荐)

### 步骤 5: 配置 SSL 证书

#### 5.1 免费证书 (Let's Encrypt)

```bash
# 安装 certbot
sudo apt-get update
sudo apt-get install certbot python3-certbot-nginx

# 申请证书 (使用 DNS 验证，不需要 80 端口)
sudo certbot certonly --manual --preferred-challenges dns \
  -d api.jinang.example.com \
  -d www.jinang.example.com

# 自动续期配置
echo "0 0,12 * * * root certbot renew --quiet" | sudo tee -a /etc/crontab
```

#### 5.2 云厂商证书 (推荐)

**阿里云 SSL 证书**
- 每年有 20 个免费证书额度
- 支持自动部署到 CDN/SLB
- 地址: https://www.aliyun.com/product/cas

**腾讯云 SSL 证书**
- 免费额度充足
- 地址: https://cloud.tencent.com/product/ssl

#### 5.3 证书文件位置

```
Nginx 配置需要:
- 证书文件: /etc/nginx/ssl/fullchain.pem
- 私钥文件: /etc/nginx/ssl/privkey.pem
```

### 步骤 6: 开通短信服务

#### 6.1 阿里云短信服务

```
1. 登录阿里云控制台
2. 搜索"短信服务" -> 开通服务
3. 申请短信签名:
   - 签名类型: 通用
   - 签名名称: 锦囊 (需与小程序名称一致)
   - 适用场景: 验证码
   
4. 申请短信模板:
   模板名称: 登录验证码
   模板内容: 您的验证码是${code}，5分钟内有效，请勿泄露。
   
5. 获取 AccessKey:
   - AccessKey ID
   - AccessKey Secret
```

#### 6.2 腾讯云短信服务

```
1. 登录腾讯云控制台
2. 搜索"短信" -> 短信控制台
3. 创建应用: "锦囊小程序"
4. 申请短信签名和模板 (同上)
5. 获取 SDK AppID 和 App Key
```

#### 6.3 配置到项目

```bash
# .env 文件配置
SMS_ACCESS_KEY=your_access_key_id
SMS_SECRET=your_access_key_secret
SMS_SIGN_NAME=锦囊
SMS_TEMPLATE_CODE=SMS_12345678
```

### 步骤 7: 开通 OSS 存储

#### 7.1 阿里云 OSS

```
1. 登录阿里云控制台
2. 搜索"对象存储 OSS" -> 创建 Bucket
3. Bucket 配置:
   - Bucket 名称: jinang-data (全局唯一)
   - 地域: 选择与服务器相同的地域
   - 存储类型: 标准存储
   - 读写权限: 私有 (通过 STS 临时授权访问)
   
4. 配置跨域规则:
   - 来源: https://api.jinang.example.com
   - 允许 Methods: GET, POST, PUT
   - 允许 Headers: *
   
5. 获取访问密钥:
   - AccessKey ID
   - AccessKey Secret
   - Endpoint (如: oss-cn-beijing.aliyuncs.com)
```

#### 7.2 配置到项目

```bash
# .env 文件配置
OSS_ENDPOINT=https://oss-cn-beijing.aliyuncs.com
OSS_ACCESS_KEY=your_access_key
OSS_SECRET=your_access_secret
OSS_BUCKET=jinang-data
```

### 步骤 8: 生产环境配置

#### 8.1 创建生产环境文件

```bash
# 复制并编辑生产配置
cp .env.example .env.production

# 编辑 .env.production，填入真实值
vim .env.production
```

#### 8.2 生成强密钥

```bash
# JWT Secret (至少 32 字符)
openssl rand -base64 48

# 签名 Secret
openssl rand -hex 32

# MySQL 密码
openssl rand -base64 24
```

#### 8.3 完整的 .env.production 模板

```bash
# ============================================
# 锦囊 MVP 生产环境配置
# 警告: 请勿将此文件提交到 Git！
# ============================================

# 应用配置
APP_ENV=production
APP_PORT=18080
APP_JWT_SECRET=<生成 48 位 base64 密钥>
APP_SIGN_SECRET=<生成 32 位 hex 密钥>

# 微信配置
WECHAT_MP_APPID=wx_<你的小程序AppID>
WECHAT_MP_SECRET=<你的小程序AppSecret>
WECHAT_H5_APPID=wx_<你的H5应用AppID>
WECHAT_H5_SECRET=<你的H5应用AppSecret>

# 短信服务 (阿里云)
SMS_ACCESS_KEY=<阿里云AccessKey ID>
SMS_SECRET=<阿里云AccessKey Secret>
SMS_SIGN_NAME=锦囊
SMS_TEMPLATE_CODE=SMS_<你的模板CODE>

# OSS 存储 (阿里云)
OSS_ENDPOINT=https://oss-<地域>.aliyuncs.com
OSS_ACCESS_KEY=<阿里云AccessKey ID>
OSS_SECRET=<阿里云AccessKey Secret>
OSS_BUCKET=<你的Bucket名称>

# 数据库 (生产环境使用云数据库或自行搭建)
DB_HOST=<数据库主机>
DB_PORT=3306
DB_USER=jinang
DB_PASSWORD=<强密码>
DB_NAME=jinang
DB_CHARSET=utf8mb4

# Redis (生产环境使用云Redis或自行搭建)
REDIS_ADDR=<Redis主机>:6379
REDIS_PASSWORD=<Redis密码>
REDIS_DB=0

# 日志级别
LOG_LEVEL=warn
```

---

## 4. 部署脚本

### 4.1 生产部署脚本

```bash
#!/bin/bash
# scripts/deploy-production.sh

set -e

ENV_FILE="${1:-.env.production}"
HOST="${2:-your-server-ip}"
SSH_KEY="${3:-~/.ssh/id_rsa}"

echo "🚀 开始生产部署..."
echo "环境文件: $ENV_FILE"
echo "目标主机: $HOST"

# 1. 检查环境文件
if [ ! -f "$ENV_FILE" ]; then
    echo "❌ 环境文件不存在: $ENV_FILE"
    exit 1
fi

# 2. 构建镜像
echo "📦 构建 Docker 镜像..."
docker-compose -f docker-compose.prod.yml build

# 3. 保存镜像
echo "💾 保存镜像..."
docker save jinang-mvp_backend:latest | gzip > jinang-backend.tar.gz

# 4. 上传到服务器
echo "📤 上传到服务器..."
scp -i "$SSH_KEY" jinang-backend.tar.gz "$ENV_FILE" "root@$HOST:/opt/jinang/"

# 5. 远程部署
echo "🔧 远程部署..."
ssh -i "$SSH_KEY" "root@$HOST" << 'EOF'
    cd /opt/jinang
    
    # 加载镜像
    docker load < jinang-backend.tar.gz
    
    # 停止旧服务
    docker-compose down || true
    
    # 启动新服务
    docker-compose up -d
    
    # 健康检查
    sleep 10
    curl -sf http://localhost:18080/healthz || exit 1
    
    echo "✅ 部署完成"
EOF

# 6. 清理
echo "🧹 清理本地文件..."
rm jinang-backend.tar.gz

echo "🎉 生产部署成功！"
```

### 4.2 生产环境 Docker Compose

```yaml
# docker-compose.prod.yml
version: '3.8'

services:
  backend:
    image: jinang-mvp_backend:latest
    container_name: jinang-backend
    restart: always
    env_file:
      - .env.production
    ports:
      - "127.0.0.1:18080:18080"  # 只监听本地，通过 Nginx 反向代理
    volumes:
      - ./words.txt:/root/words.txt:ro
      - /var/log/jinang:/var/log
    networks:
      - jinang-network
    healthcheck:
      test: ["CMD", "wget", "--no-verbose", "--tries=1", "--spider", "http://localhost:18080/healthz"]
      interval: 30s
      timeout: 10s
      retries: 3
      start_period: 40s

  nginx:
    image: nginx:alpine
    container_name: jinang-nginx
    restart: always
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - ./nginx/nginx.conf:/etc/nginx/nginx.conf:ro
      - ./nginx/ssl:/etc/nginx/ssl:ro
      - ./nginx/logs:/var/log/nginx
    networks:
      - jinang-network
    depends_on:
      - backend

networks:
  jinang-network:
    driver: bridge
```

### 4.3 Nginx 配置

```nginx
# nginx/nginx.conf

upstream backend {
    server backend:18080;
}

# HTTP -> HTTPS 重定向
server {
    listen 80;
    server_name api.jinang.example.com;
    return 301 https://$server_name$request_uri;
}

# HTTPS 配置
server {
    listen 443 ssl http2;
    server_name api.jinang.example.com;

    # SSL 证书
    ssl_certificate /etc/nginx/ssl/fullchain.pem;
    ssl_certificate_key /etc/nginx/ssl/privkey.pem;
    
    # SSL 优化
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256;
    ssl_prefer_server_ciphers off;
    ssl_session_cache shared:SSL:10m;
    ssl_session_timeout 1d;

    # 安全头
    add_header X-Frame-Options "SAMEORIGIN" always;
    add_header X-Content-Type-Options "nosniff" always;
    add_header X-XSS-Protection "1; mode=block" always;
    add_header Referrer-Policy "strict-origin-when-cross-origin" always;

    # 日志
    access_log /var/log/nginx/api-access.log;
    error_log /var/log/nginx/api-error.log;

    # 限流
    limit_req_zone $binary_remote_addr zone=api:10m rate=10r/s;
    limit_req zone=api burst=20 nodelay;

    # 反向代理
    location / {
        proxy_pass http://backend;
        proxy_http_version 1.1;
        
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        
        proxy_connect_timeout 60s;
        proxy_send_timeout 60s;
        proxy_read_timeout 60s;
    }

    # 健康检查 (不记录日志)
    location /healthz {
        proxy_pass http://backend/healthz;
        access_log off;
    }
}
```

---

## 5. 验证清单

### 5.1 部署前验证

```bash
# 1. 环境变量检查
./scripts/check-env.sh .env.production

# 2. 后端构建测试
cd backend && go build ./...

# 3. 前端构建测试
cd frontend && npm run build:h5 && npm run build:mp-weixin

# 4. Docker 构建测试
docker-compose -f docker-compose.prod.yml build

# 5. 本地集成测试
./scripts/test-api.sh
```

### 5.2 部署后验证

```bash
# 1. 服务状态
curl https://api.jinang.example.com/healthz

# 2. 微信登录测试
# 使用小程序开发者工具测试登录流程

# 3. 短信测试
# 调用 /auth/sms/send 测试短信发送

# 4. 数据库检查
# 连接生产数据库验证表结构

# 5. 日志检查
docker logs jinang-backend
```

---

## 6. 监控与告警

### 6.1 基础监控 (推荐)

```yaml
# docker-compose.monitoring.yml
version: '3.8'

services:
  prometheus:
    image: prom/prometheus
    volumes:
      - ./prometheus.yml:/etc/prometheus/prometheus.yml
    ports:
      - "9090:9090"

  grafana:
    image: grafana/grafana
    ports:
      - "3000:3000"
    volumes:
      - grafana_data:/var/lib/grafana

  node-exporter:
    image: prom/node-exporter
    ports:
      - "9100:9100"
```

### 6.2 关键指标

| 指标 | 告警阈值 | 检查频率 |
|-----|---------|---------|
| CPU 使用率 | > 80% | 1 分钟 |
| 内存使用率 | > 80% | 1 分钟 |
| 磁盘使用率 | > 85% | 5 分钟 |
| API 错误率 | > 1% | 1 分钟 |
| 响应时间 P99 | > 500ms | 1 分钟 |
| MySQL 连接数 | > 80% | 1 分钟 |

---

## 7. 回滚方案

### 7.1 快速回滚

```bash
#!/bin/bash
# scripts/rollback.sh

VERSION="${1:-last}"

echo "⏮️  回滚到版本: $VERSION"

# 1. 停止当前服务
docker-compose down

# 2. 加载历史镜像
docker load < /opt/jinang/backups/jinang-$VERSION.tar.gz

# 3. 启动服务
docker-compose up -d

# 4. 验证
curl -sf http://localhost:18080/healthz || exit 1

echo "✅ 回滚完成"
```

### 7.2 数据库回滚

```bash
# 恢复数据库备份
mysql -h <host> -u <user> -p jinang < backup.sql
```

---

## 8. 时间规划

| 阶段 | 任务 | 预计时间 | 依赖 |
|-----|------|---------|------|
| 第 1 天 | 注册微信小程序 + 企业认证 | 1-3 天 | - |
| 第 2 天 | 购买域名 + 云服务器 | 即时 | - |
| 第 3 天 | 开始 ICP 备案 | 7-20 天 | 域名实名认证 |
| 第 3 天 | 配置 SSL 证书 | 1 小时 | 域名解析 |
| 第 3 天 | 开通短信 + OSS 服务 | 2 小时 | - |
| 第 4 天 | 部署生产环境 | 4 小时 | 服务器就绪 |
| 第 5 天 | 功能验证 + 压力测试 | 1 天 | 部署完成 |
| 待定 | 小程序审核提交 | 1-7 天 | ICP 备案完成 |

---

## 9. 常见问题

### Q: 备案期间如何测试？
A: 使用非标准端口 (8080) 或境外服务器临时部署。

### Q: 微信审核需要多久？
A: 首次审核 1-7 天，常规更新 1-3 天。

### Q: 服务费用预估？
A: 起步阶段约 ¥300-500/月，包含服务器、域名、短信、OSS。

### Q: 如何保护敏感配置？
A: 使用环境变量 + Docker Secrets，密钥不提交 Git。

---

## 10. 联系支持

| 服务 | 支持渠道 |
|-----|---------|
| 阿里云 | 工单 + 电话 95187 |
| 腾讯云 | 工单 + 电话 4009-100-100 |
| 微信开放社区 | https://developers.weixin.qq.com |

---

**下一步**: 完成以上准备后，执行生产部署脚本 `scripts/deploy-production.sh`
