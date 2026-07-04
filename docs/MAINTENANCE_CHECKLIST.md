# 日常维护检查清单

这份清单使用占位域名和占位路径。维护真实线上项目时，请在私有文档中替换为自己的服务器信息，不要把替换后的文件提交到公开仓库。

## 每天快速检查

```bash
cd /opt/bigtools
sudo docker compose ps
curl -sS https://api.example.com/health
sudo docker compose logs --tail=100 app | grep -E "panic|fatal|error" || true
```

确认：

- app/redis/caddy/supplier 处于预期状态。
- API health 正常。
- 日志没有持续 panic/fatal。
- 备份任务正常产生文件。

## 每周检查

- 随机打开用户端、管理端、供货端。
- 检查售后工单是否有超时未处理。
- 检查供货商 pending_review 列表。
- 检查磁盘空间：

```bash
df -h
du -sh /opt/bigtools/runtime/*
du -sh /opt/backups/*
```

- 检查备份是否可读：

```bash
sqlite3 /opt/backups/<backup-dir>/dujiao.db "PRAGMA integrity_check;"
```

## 部署前检查

- 已在 staging 验证。
- 已创建生产备份。
- 已确认 compose 当前 image 和运行 image 一致。
- 已确认是否需要重启 Redis/Caddy。
- 已准备回滚 image tag。
- 已确认不会修改支付配置和数据库敏感数据。

## 部署后检查

```bash
curl -sS https://api.example.com/health
curl -I https://shop.example.com
curl -I https://admin.example.com
curl -I https://supplier.example.com
sudo docker compose logs --since=10m app | grep -E "panic|fatal" || true
```

浏览器检查：

- 用户端首页和订单查询。
- 管理端登录。
- 供货端登录/注册入口。
- 售后入口和工单详情。

## 故障时先做什么

1. 不要删除数据。
2. 不要执行 `docker compose down`。
3. 先确认 health 和容器状态。
4. 再看最近 100 行日志。
5. 如果是刚部署导致，优先回滚 app 镜像或配置。
6. 数据库恢复必须二次确认。

## 禁止操作

```bash
docker system prune -a
docker compose down -v
rm -rf /opt/bigtools/runtime
rm /opt/bigtools/runtime/api/db/dujiao.db
```

这些命令可能直接删除生产数据。除非已经完整备份且明确知道后果，不要执行。
