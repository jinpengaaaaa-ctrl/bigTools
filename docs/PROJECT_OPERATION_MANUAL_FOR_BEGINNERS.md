# bigTools 项目小白操作手册模板

这份手册用于帮助接手人理�?bigTools 项目的日常操作方式。公开仓库中只保留通用模板，不记录任何真实生产 IP、真实域名、服务器用户名、数据库路径、备份目录、密钥、支付配置、卡密或用户数据�?
如果你正在维护自己的线上项目，请复制本文件到私有文档库，再把下面的占位符替换成自己的真实信息。不要把替换后的私有版本提交到公开 GitHub 仓库�?
## 1. 项目是什�?
bigTools 是基�?Dujiao-Next 二次开发的虚拟商品和卡密自动交付商城，通常包含�?
- 用户端商城：商品浏览、下单、订单查询、卡密查看、售后申请�?- 管理后台：商品、订单、用户、管理员、供货商、授权、库存和售后管理�?- 供货端：供货商注册、登录、查看授权商品、添加库存、查看统计和处理相关售后�?- 后端 API：负责鉴权、订单、库存、售后、配置、支付回调等业务�?- 运维层：Docker Compose、Caddy、Redis、数据库、日志、备份和回滚�?
## 2. 服务器信息如何记�?
请在私有文档中记录，不要提交公开仓库�?
```text
服务�?IP: <your-server-ip>
系统用户: <your-linux-user>
生产目录: /opt/bigtools
staging 目录: <your-staging-dir>
备份目录: /opt/backups
```

生产入口示例�?
```text
用户端商�? https://shop.example.com
管理后台:   https://admin.example.com
后端 API:   https://api.example.com
供货�?     https://supplier.example.com
```

staging 入口示例�?
```text
staging 商城:   https://staging-shop.example.com
staging 后台:   https://staging-admin.example.com
staging API:    https://staging-api.example.com
staging 供货�? https://staging-supplier.example.com
```

## 3. 常见目录说明

```text
/opt/bigtools
```

生产项目目录。通常包含 `compose.yaml`、部署脚本和 `runtime` 运行时目录�?
```text
/opt/bigtools/runtime
```

运行时数据目录。通常包含真实配置、数据库、上传文件、日志、Redis 数据�?Caddy 数据。不要删除，不要提交�?
```text
/opt/bigtools/runtime/config.yml
```

真实后端配置文件，可能包�?JWT secret、Redis 密码、邮箱、Telegram、支付等敏感配置。不要公开打印或提交�?
```text
/opt/bigtools/compose.yaml
```

生产 Docker Compose 配置。它决定 app、redis、caddy、supplier 等容器的镜像、网络和挂载目录�?
```text
/opt/backups
```

备份目录。可能包含数据库、配置、Caddyfile、compose、状态快照。不要公开�?
## 4. 如何查看服务是否正常

```bash
cd /opt/bigtools
sudo docker compose ps
curl -sS https://api.example.com/health
curl -I https://shop.example.com
curl -I https://admin.example.com
curl -I https://supplier.example.com
```

正常现象�?
- `docker compose ps` 中主要服务为 `Up`，有健康检查的服务应为 `healthy`�?- API health 返回类似 `{"status":"ok"}`�?- 页面入口返回 `200`、`301` �?`302` 都可能正常，关键是浏览器能打开正确页面�?
## 5. 如何查看日志

```bash
cd /opt/bigtools
sudo docker compose logs --tail=100 app
sudo docker compose logs --tail=100 caddy
sudo docker compose logs --tail=100 redis
sudo docker compose logs --tail=100 supplier
```

排查重点�?
- `panic`、`fatal`、`error` 是否持续出现�?- Redis、Queue、Rate limiter 是否连接失败�?- CORS 是否拒绝了某个前端域名�?- 登录、注册、售后接口是否返�?401/403/429/500�?
不要公开粘贴�?token、密码、卡密、用户联系方式、支付参数的日志�?
## 6. 功能开�?
功能开关通常�?`runtime/config.yml` �?`features` 段：

```yaml
features:
  supplier_portal_enabled: true
  supplier_registration_enabled: false
  after_sale_enabled: false
```

含义�?
- `supplier_portal_enabled`: 是否开启供货端门口和供货端 API�?- `supplier_registration_enabled`: 是否允许供货商自助注册�?- `after_sale_enabled`: 是否开启售后系统�?
改功能开关前必须备份，改完后通常只需要重�?app�?
```bash
cd /opt/bigtools
sudo docker compose restart app
```

不要因为改功能开关就随便重启 Redis �?Caddy�?
## 7. 如何安全备份

备份原则：复制文件，不打印文件内容�?
```bash
cd /opt/bigtools
TS="$(date +%Y%m%d-%H%M%S)"
BACKUP_DIR="/opt/backups/bigtools-manual-backup-${TS}"
sudo mkdir -p "$BACKUP_DIR"
sudo chmod 700 "$BACKUP_DIR"

sudo cp -a compose.yaml "$BACKUP_DIR/compose.yaml"
sudo cp -a .env "$BACKUP_DIR/env"
sudo cp -a runtime/config.yml "$BACKUP_DIR/config.yml"
sudo cp -a runtime/Caddyfile "$BACKUP_DIR/Caddyfile"
sudo cp -a runtime/bootstrap-credentials.txt "$BACKUP_DIR/bootstrap-credentials.txt" 2>/dev/null || true

sudo sqlite3 runtime/api/db/dujiao.db ".backup '$BACKUP_DIR/dujiao.db'"
sudo sqlite3 "$BACKUP_DIR/dujiao.db" "PRAGMA integrity_check;"

sudo docker compose ps > "$BACKUP_DIR/docker-compose-ps.txt"
sudo docker compose images > "$BACKUP_DIR/docker-compose-images.txt"
```

不要执行�?
```bash
cat .env
cat runtime/config.yml
sqlite3 runtime/api/db/dujiao.db "select * from card_secrets;"
```

## 8. 如何只读查看 SQLite

数据库路径以实际私有配置为准，常见示例：

```text
/opt/bigtools/runtime/api/db/dujiao.db
```

只读查看�?
```bash
cd /opt/bigtools
sudo sqlite3 runtime/api/db/dujiao.db ".tables"
sudo sqlite3 runtime/api/db/dujiao.db "select count(*) from suppliers;"
sudo sqlite3 runtime/api/db/dujiao.db "select count(*) from after_sale_tickets;"
```

不要随手执行 `delete`、`update`、`drop table`。改数据库前必须备份，并先在 staging 或副本上验证�?
## 9. 代码在哪�?
```text
src/user      用户端商�?src/admin     管理后台
src/supplier  供货�?src/api       后端 API
deploy        部署脚本、Dockerfile、Caddy 示例
docs          操作、部署、安全和维护文档
scripts       测试和部署辅助脚�?```

## 10. 修改后如何测�?
后端�?
```bash
cd src/api
go test ./internal/config -count=1
go test ./internal/router -count=1
go test ./internal/service -count=1
```

前端�?
```bash
cd src/user
corepack pnpm build

cd ../admin
corepack pnpm build

cd ../supplier
corepack pnpm build
```

如果遇到本机缺少 Go、pnpm、esbuild 审批等问题，要如实记录为环境问题，不要伪造测试结果�?
## 11. staging 部署建议

新功能应先部�?staging�?
1. 备份 staging 当前 compose、config、数据库�?Caddy 路由�?2. 更新 staging source 或镜像�?3. 只重�?staging 相关容器�?4. 检�?staging API health 和三端页面�?5. 浏览器冒烟：后台登录、供货端注册、用户端订单和售后入口�?
不要�?staging 数据导入 production�?
## 12. production 部署建议

生产部署步骤�?
1. 创建备份�?2. 确认当前容器状态�?3. 构建新镜像，使用明确 tag�?4. 更新 `compose.yaml` 的目标镜像�?5. 只重启必要服务�?6. 检�?API health、页面和日志�?7. 异常时按备份回滚�?
生产上不要随便执行：

```bash
docker compose down
docker system prune
rm -rf runtime
rm runtime/api/db/dujiao.db
```

�?Caddy 前必�?validate�?
```bash
cd /opt/bigtools
sudo docker compose exec -T caddy caddy validate --config /etc/caddy/Caddyfile
```

## 13. 常见问题排查

- 页面白屏：检查浏览器控制台、前�?bundle、API 地址、Caddy 转发�?- 登录网络失败：检�?API health、CORS、登录接口路径和浏览器网络面板�?- CORS 错误：检�?`cors.allowed_origins` 是否包含对应前端域名�?- supplier 注册失败：检查功能开关、Redis、限流服务和 API 日志�?- after-sale API 403：检查售后开关、token、订单归属、权限和工单状态�?- app 跑回旧镜像：检�?`compose.yaml` image 和运行容�?image 是否一致�?- SQLite 锁：先查日志和长事务，不要删除数据库文件�?
## 14. 回滚方案

常见回滚�?
1. 找到部署前备份目录�?2. 恢复 `compose.yaml` �?`runtime/config.yml`�?3. �?app image 改回�?tag�?4. 只重�?app�?5. 检�?health、页面和日志�?
数据库回滚要非常谨慎。除非明确确认要恢复旧数据，否则不要用旧数据库覆盖当前数据库�?