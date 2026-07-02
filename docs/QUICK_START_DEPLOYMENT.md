# 锦囊 MVP 生产部署快速开始

**目标**: 5 个步骤完成生产环境部署  
**预计时间**: 2-4 小时 (不含备案)  
**前提**: 已有企业营业执照 (个体工商户也可)

---

## 快速部署流程图

```
Step 1          Step 2          Step 3          Step 4          Step 5
注册小程序  ->  购买云服务   ->  配置服务   ->   部署应用   ->   测试上线
(1-3天)        (即时)         (1小时)        (30分钟)       (持续)
   │               │              │              │              │
   ▼               ▼              ▼              ▼              ▼
┌──────┐      ┌──────┐      ┌──────┐      ┌──────┐      ┌──────┐
│微信   │      │阿里云│      │短信  │      │Docker│      │健康  │
│小程序 │      │服务器│      │OSS   │      │Compose│      │检查  │
│AppID │      │域名  │      │SSL   │      │Nginx │      │微信  │
└──────┘      └──────┘      └──────┘      └──────┘      └──────┘
```

---

## Step 1: 注册微信小程序 (1-3 天)

### 1.1 立即执行

```bash
# 访问微信公众平台
open https://mp.weixin.qq.com

# 点击"立即注册" -> 选择"小程序"
# 按提示完成邮箱验证和信息登记
```

### 1.2 需要准备

| 材料 | 说明 |
|-----|------|
| 未注册微信的邮箱 | 建议: 使用企业邮箱 |
| 企业营业执照 | 照片或扫描件 |
| 管理员身份证 | 正反面照片 |
| 管理员手机号 | 用于接收验证码 |
| 小程序名称 | 提前查询是否可用 |

### 1.3 获取关键信息

注册完成后，在"开发"->"开发设置"中复制:

```
AppID(小程序ID):  wx********************************
AppSecret:        ********************************
```

⚠️ **立即保存**，AppSecret 只显示一次！

---

## Step 2: 购买云资源 (30 分钟)

### 2.1 推荐配置 (起步)

| 服务 | 配置 | 预估费用 |
|-----|------|---------|
| 云服务器 | 2核4G, 5M带宽, 100G SSD | ¥200-400/月 |
| 域名 | .com 首年 | ¥60-100/年 |
| MySQL | 云数据库 1核1G | ¥100-200/月 |
| Redis | 云数据库 256MB | ¥50-100/月 |
| OSS | 按量付费 | ¥0-50/月 |
| 短信 | 按量付费 | ¥0.05/条 |

**首月合计**: ¥500-800

### 2.2 阿里云一键购买

```bash
# 访问阿里云
open https://www.aliyun.com

# 推荐产品:
# 1. 轻量应用服务器 (适合起步)
#    https://www.aliyun.com/product/swas
#
# 2. 云服务器 ECS (适合扩展)
#    https://www.aliyun.com/product/ecs
#
# 3. 域名注册
#    https://wanwang.aliyun.com
```

### 2.3 腾讯云一键购买

```bash
# 访问腾讯云
open https://cloud.tencent.com

# 推荐产品:
# 1. 轻量应用服务器
#    https://cloud.tencent.com/product/lighthouse
#
# 2. 云服务器 CVM
#    https://cloud.tencent.com/product/cvm
```

### 2.4 配置安全组

购买后，在控制台配置安全组规则:

```
入站规则:
  - 22 (SSH)      来源: 你的IP
  - 80 (HTTP)     来源: 0.0.0.0/0
  - 443 (HTTPS)   来源: 0.0.0.0/0
  - 18080 (Backend) 来源: 127.0.0.1 (仅本地访问)
```

---

## Step 3: 开通服务 & 配置 (1 小时)

### 3.1 配置域名解析

```
类型    主机记录    记录值
A       api         <服务器IP>
A       www         <服务器IP>
```

### 3.2 开通阿里云短信

```bash
# 1. 登录阿里云控制台
# 2. 搜索"短信服务" -> 立即开通
# 3. 国内消息 -> 添加签名
#    签名名称: 锦囊
#    适用场景: 验证码
# 4. 添加模板
#    模板类型: 验证码
#    模板内容: 您的验证码是${code}，5分钟内有效。
# 5. 获取 AccessKey:
#    https://ram.console.aliyun.com/manage/ak
```

记录以下信息:
```
AccessKey ID:     LTAI****************
AccessKey Secret: ************************
签名名称:         锦囊
模板CODE:         SMS_**********
```

### 3.3 开通阿里云 OSS (可选)

```bash
# 1. 搜索"对象存储 OSS" -> 立即开通
# 2. 创建 Bucket:
#    名称: jinang-data-<随机后缀>
#    地域: 与服务器相同
#    权限: 私有
# 3. 跨域配置:
#    来源: https://api.your-domain.com
#    允许 Methods: GET, POST, PUT
```

---

## Step 4: 应用部署 (30 分钟)

### 4.1 服务器准备

```bash
# SSH 登录服务器
ssh root@<服务器IP>

# 安装 Docker
curl -fsSL https://get.docker.com | sh
systemctl enable docker
systemctl start docker

# 安装 Docker Compose
docker compose version  # 检查是否已安装
# 如未安装:
# https://docs.docker.com/compose/install/

# 创建工作目录
mkdir -p /opt/jinang
cd /opt/jinang
```

### 4.2 配置环境变量

```bash
cd /opt/jinang

# 创建环境文件
cat > .env.production << 'EOF'
APP_ENV=production
APP_PORT=18080
APP_JWT_SECRET=<生成: openssl rand -base64 48>
APP_SIGN_SECRET=<生成: openssl rand -hex 32>

WECHAT_MP_APPID=wx_你的AppID
WECHAT_MP_SECRET=你的AppSecret

SMS_ACCESS_KEY=你的AccessKey
SMS_SECRET=你的Secret
SMS_SIGN_NAME=锦囊
SMS_TEMPLATE_CODE=SMS_你的模板CODE

DB_HOST=你的数据库主机
DB_PORT=3306
DB_USER=jinang
DB_PASSWORD=你的数据库密码
DB_NAME=jinang
DB_CHARSET=utf8mb4

REDIS_ADDR=你的Redis主机:6379
REDIS_PASSWORD=你的Redis密码
REDIS_DB=0

LOG_LEVEL=warn
EOF

# 验证配置
./scripts/check-env.sh .env.production
```

### 4.3 上传并部署

**方式一: 自动部署 (推荐)**

```bash
# 在本地开发机执行
cd /path/to/jinang-mvp
./scripts/deploy-production.sh .env.production <服务器IP>
```

**方式二: 手动部署**

```bash
# 在服务器上执行
cd /opt/jinang

# 下载项目代码
git clone https://github.com/your-repo/jinang-mvp.git .

# 构建镜像
docker build -t jinang-backend -f Dockerfile.backend .

# 启动服务
docker-compose -f docker-compose.prod.yml up -d

# 验证
curl http://localhost:18080/healthz
```

### 4.4 配置 Nginx & SSL

```bash
# 申请 SSL 证书
cd /opt/jinang
./scripts/nginx/generate-ssl.sh api.your-domain.com your-email@example.com

# 配置 Nginx
cp scripts/nginx/nginx.conf nginx/nginx.conf

# 重启 Nginx
docker restart jinang-nginx
```

---

## Step 5: 测试 & 上线 (持续)

### 5.1 部署验证清单

```bash
# 1. 健康检查
curl https://api.your-domain.com/healthz
# 期望: {"status":"ok"}

# 2. 匿名埋点测试
curl -X POST https://api.your-domain.com/api/v1/events/batch \
  -H "Content-Type: application/json" \
  -d '{"events":[{"name":"test","ts":1234567890}],"anon_id":"test"}'
# 期望: {"tracked":1}

# 3. 查看服务状态
docker ps
docker logs jinang-backend --tail 50
```

### 5.2 小程序配置

```bash
# 登录微信小程序后台
# https://mp.weixin.qq.com

# 开发 -> 开发设置 -> 服务器域名
request合法域名: https://api.your-domain.com
uploadFile合法域名: https://your-oss-endpoint.com
downloadFile合法域名: https://your-oss-endpoint.com
```

### 5.3 提交审核

```bash
# 1. 使用微信开发者工具上传代码
# 2. 微信公众平台 -> 版本管理
# 3. 提交审核
# 4. 等待审核 (1-7天)
```

---

## 一键部署脚本

```bash
#!/bin/bash
# 一键部署脚本 (在本地执行)

set -e

DOMAIN="api.jinang.example.com"
SERVER_IP="123.456.789.012"

echo "🚀 锦囊 MVP 生产部署"
echo "域名: $DOMAIN"
echo "服务器: $SERVER_IP"

# 1. 检查配置
echo "📋 检查环境配置..."
./scripts/check-env.sh .env.production || exit 1

# 2. 构建
echo "📦 构建镜像..."
docker-compose -f docker-compose.prod.yml build

# 3. 部署
echo "🚀 部署到服务器..."
./scripts/deploy-production.sh .env.production $SERVER_IP

# 4. 验证
echo "🧪 验证部署..."
sleep 5
curl -sf https://$DOMAIN/healthz && echo "✅ 部署成功!" || echo "⚠️ 请手动检查"

echo ""
echo "🎉 部署完成!"
echo "API地址: https://$DOMAIN"
echo "下一步: 配置小程序服务器域名并提交审核"
```

---

## 故障排查

### 服务无法启动

```bash
# 查看日志
docker logs jinang-backend

# 检查端口占用
netstat -tlnp | grep 18080

# 检查环境变量
docker exec jinang-backend env | grep APP_
```

### SSL 证书问题

```bash
# 检查证书
openssl x509 -in nginx/ssl/fullchain.pem -text -noout

# 重新申请
certbot renew --force-renewal
```

### 数据库连接失败

```bash
# 测试连接
docker exec jinang-backend wget -qO- \
  "http://localhost:18080/ready" 2>/dev/null || echo "后端未就绪"

# 检查 MySQL
mysql -h<DB_HOST> -u<DB_USER> -p -e "SELECT 1"
```

---

## 部署后监控

### 基础命令

```bash
# 查看服务状态
docker ps

# 查看实时日志
docker logs -f jinang-backend

# 查看资源使用
docker stats

# 重启服务
docker-compose restart

# 更新部署 (代码更新后)
./scripts/deploy-production.sh .env.production <服务器IP>
```

### 设置告警

```bash
# 简单监控脚本
cat > /opt/jinang/monitor.sh << 'EOF'
#!/bin/bash
HEALTH=$(curl -sf http://localhost:18080/healthz && echo "ok" || echo "fail")
if [ "$HEALTH" != "ok" ]; then
    echo "服务异常: $(date)" | mail -s "锦囊告警" admin@example.com
fi
EOF
chmod +x /opt/jinang/monitor.sh

# 每5分钟检查
echo "*/5 * * * * root /opt/jinang/monitor.sh" >> /etc/crontab
```

---

## 时间规划

| 任务 | 时间 | 备注 |
|-----|------|-----|
| 注册小程序 | 1-3 天 | 企业认证需1-3天 |
| 购买云资源 | 30 分钟 | 即时开通 |
| 域名注册 | 即时 | 需实名认证 |
| ICP 备案 | 7-20 天 | 可并行开发 |
| 部署配置 | 1-2 小时 | 按本指南 |
| 测试验证 | 2-4 小时 | 功能测试 |
| 微信审核 | 1-7 天 | 首次审核较长 |

**最短上线时间**: 备案完成后 1 天
**建议提前准备**: 先完成备案再开发

---

## 下一步

1. ⚙️ **配置生产环境**: 按 `docs/PRODUCTION_DEPLOYMENT.md` 完成详细配置
2. 🔐 **安全加固**: 配置防火墙、SSH 密钥、定期备份
3. 📊 **监控告警**: 接入 Prometheus/Grafana 或云监控
4. 🚀 **V2.0 规划**: 开始新功能开发

---

## 获取帮助

| 问题类型 | 支持渠道 |
|---------|---------|
| 部署问题 | 查看 `docs/PRODUCTION_DEPLOYMENT.md` |
| 微信审核 | https://developers.weixin.qq.com |
| 阿里云问题 | 工单/电话 95187 |
| 腾讯云问题 | 工单/电话 4009-100-100 |

---

**祝部署顺利！🎉**
