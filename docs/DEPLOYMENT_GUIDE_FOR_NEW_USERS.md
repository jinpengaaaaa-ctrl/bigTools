# bigTools 从零部署说明

这份文档给其他用户把项目部署到自己的服务器使用。这里所有域名、IP、密钥和账号都是占位符，请替换成你自己的值。

不要把当前项目的真实生产域名、服务器 IP、密钥、数据库或支付配置当成默认值复制。

## 1. 服务器要求

建议最低配置：

```text
CPU: 2 核起步
内存: 2 GB 起步
系统: Ubuntu 22.04/24.04 或相近版本
运行环境: Docker + Docker Compose v2
开放端口: 22, 80, 443
域名: 至少 4 个子域名
HTTPS: 推荐必须开启
```

## 2. 域名规划

生产建议准备：

```text
shop.example.com
admin.example.com
api.example.com
supplier.example.com
```

staging 可选：

```text
staging-shop.example.com
staging-admin.example.com
staging-api.example.com
staging-supplier.example.com
```

DNS 中把这些域名的 A 记录指向你的服务器公网 IP。

## 3. 需要替换哪些字段

部署前至少替换：

- `example.com`
- `shop.example.com`
- `admin.example.com`
- `api.example.com`
- `supplier.example.com`
- `CHANGE_ME`
- app secret
- admin JWT secret
- user JWT secret
- supplier JWT secret
- Redis password
- 数据库路径
- CORS allowed origins
- Caddyfile 域名
- 前端 API base URL
- 站点名称和 logo
- 初始管理员账号
- 支付配置
- 邮件配置
- Telegram 配置

## 4. 当前仓库中可能出现域名的位置

整理仓库时执行过硬编码域名扫描。通用部署时重点看这些位置：

```text
.env.example
deploy/examples/config.example.yml
deploy/examples/compose.example.yaml
deploy/examples/Caddyfile.example
deploy/install.sh
deploy/deploy-remote.ps1
deploy/configure.py
deploy/change_admin.py
deploy/brand_sources.py
deploy/staging/compose.yaml
deploy/staging/Caddyfile.routes
scripts/deploy/prod-closed-deploy.sh
src/*/vite.config.ts
src/api/config.yml.example
```

说明：

- `docs/phase-*` 是历史阶段记录，里面可能保留当前项目真实域名和 IP，用于运维复盘，不是新部署默认值。
- `src/api/internal/*_test.go` 中可能出现 staging 域名，用于测试 CORS 行为，不是生产默认值。
- 新用户部署应优先使用 `deploy/examples` 下的脱敏模板。

## 5. 配置文件说明

推荐从模板复制：

```bash
cp .env.example .env
mkdir -p runtime
cp deploy/examples/config.example.yml runtime/config.yml
cp deploy/examples/compose.example.yaml compose.yaml
cp deploy/examples/Caddyfile.example runtime/Caddyfile
```

模板文件只包含占位符：

```text
.env.example
deploy/examples/config.example.yml
deploy/examples/compose.example.yaml
deploy/examples/Caddyfile.example
```

不要把真实 `.env`、`runtime/config.yml`、数据库文件、日志或备份提交到 Git。

## 6. 部署步骤

1. 克隆仓库：

```bash
git clone <your-repo-url> bigtools
cd bigtools
```

2. 准备运行目录：

```bash
mkdir -p runtime/api/db runtime/api/uploads runtime/api/logs runtime/redis runtime/caddy/data runtime/caddy/config
chmod 700 runtime
```

3. 复制模板：

```bash
cp .env.example .env
cp deploy/examples/config.example.yml runtime/config.yml
cp deploy/examples/compose.example.yaml compose.yaml
cp deploy/examples/Caddyfile.example runtime/Caddyfile
```

4. 修改 `.env`：

```text
SHOP_DOMAIN=shop.example.com
ADMIN_DOMAIN=admin.example.com
API_DOMAIN=api.example.com
SUPPLIER_DOMAIN=supplier.example.com
REDIS_PASSWORD=CHANGE_ME_TO_A_RANDOM_VALUE
```

5. 修改 `runtime/config.yml`：

- 替换所有 `CHANGE_ME`。
- 设置 CORS 为你的四个前端域名。
- 设置 Redis 密码和 `.env` 一致。
- 设置支付、邮箱、Telegram 等业务配置。

6. 修改 `runtime/Caddyfile`：

- 确认四个域名与你的 DNS 一致。
- 确认 API 转发到 app。
- 确认 supplier 转发到 supplier 前端或你的部署方式。

7. 启动：

```bash
docker compose up -d --build
docker compose ps
curl -sS https://api.example.com/health
```

8. 打开页面：

```text
https://shop.example.com
https://admin.example.com
https://supplier.example.com
```

9. 创建或初始化管理员：

- 如果使用安装脚本生成管理员，凭据通常保存在 `runtime/bootstrap-credentials.txt`。
- 生产环境创建后请尽快修改管理员用户名和密码。
- 不要把管理员密码提交到仓库或发到公开聊天。

## 7. 首次功能开关建议

首次部署建议先保守开启：

```yaml
features:
  supplier_portal_enabled: true
  supplier_registration_enabled: false
  after_sale_enabled: false
```

确认登录、下单、发货、后台、CORS、邮件、支付回调都正常后，再考虑：

```yaml
features:
  supplier_registration_enabled: true
  after_sale_enabled: true
```

改功能开关后通常重启 app：

```bash
docker compose restart app
```

## 8. 数据库初始化和备份

默认 SQLite 路径示例：

```text
runtime/api/db/dujiao.db
```

备份：

```bash
TS="$(date +%Y%m%d-%H%M%S)"
mkdir -p "backups/$TS"
sqlite3 runtime/api/db/dujiao.db ".backup 'backups/$TS/dujiao.db'"
sqlite3 "backups/$TS/dujiao.db" "PRAGMA integrity_check;"
cp -a .env compose.yaml runtime/config.yml runtime/Caddyfile "backups/$TS/"
```

不要直接修改生产数据库。迁移和改表应先在备份副本或 staging 上验证。

## 9. 支付配置

支付配置必须使用你自己的商户信息、密钥和回调域名。没有配置支付前，不建议正式营业。

注意：

- 支付回调域名通常应指向 API 域名。
- 支付密钥不要提交 GitHub。
- 支付配置不要写进 README、issue、聊天或截图。
- 上线前用小额订单完整测试支付、回调、发货和售后。

## 10. 安全注意事项

不要提交：

- `.env`
- `runtime/config.yml`
- `dujiao.db`
- 任何 `.sqlite`、`.db` 文件
- 卡密
- 日志
- 备份压缩包
- JWT secret
- 支付密钥
- Telegram token
- 邮箱密码
- SSH 私钥
- GitHub token

建议：

- 管理后台使用强密码。
- 只开放 22/80/443。
- 定期备份数据库和配置。
- staging 先验证，production 再部署。
- 生产部署不要使用 `docker compose down`。

## 11. 更新和回滚

更新建议：

1. 备份。
2. 构建新镜像。
3. 修改 compose 的 image tag。
4. 只重启必要服务。
5. 检查 health、页面和日志。

回滚建议：

1. 恢复旧 compose/config。
2. 切回旧镜像 tag。
3. 只重启 app 或必要前端服务。
4. 不要恢复数据库，除非明确确认要回滚数据。

## 12. 部署后检查

```bash
docker compose ps
curl -sS https://api.example.com/health
curl -I https://shop.example.com
curl -I https://admin.example.com
curl -I https://supplier.example.com
docker compose logs --tail=100 app
```

如果页面白屏，先检查前端 bundle 是否请求了正确 API 域名。如果登录失败，先检查 API health、CORS、浏览器网络面板和 app 日志。
