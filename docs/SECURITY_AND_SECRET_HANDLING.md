# 安全与敏感信息处理

这份文档说明哪些内容不能提交、不能公开粘贴，以及提交 GitHub 前如何自查。

## 绝对不要提交的内容

```text
.env
runtime/config.yml
runtime/api/db/*.db
*.sqlite
*.sqlite3
logs/
backups/
*.pem
*.key
id_rsa
id_ed25519
authorized_keys
```

业务敏感内容也不要写入文档或 issue：

- JWT secret、supplier JWT secret、app secret。
- 支付商户号、支付密钥、证书、回调签名。
- Telegram bot token、OIDC secret。
- 邮箱 SMTP 密码。
- 管理员密码、服务器密码、GitHub token。
- 完整卡密、用户联系方式、订单隐私数据。

## 可以提交的内容

只提交脱敏模板：

```text
.env.example
deploy/examples/config.example.yml
deploy/examples/compose.example.yaml
deploy/examples/Caddyfile.example
```

模板中只能使用：

```text
example.com
203.0.113.10
CHANGE_ME
your-secret-here
```

## 提交前扫描

推荐命令：

```bash
git status --short
git diff --check
rg -n "BEGIN .*PRIVATE KEY|sk-|AKIA|ghp_|github_pat_|xox[baprs]-" .
rg -n "JWT_SECRET|PAYMENT_SECRET|password|secret|token" .
```

说明：

- `password`、`secret`、`token` 在文档和 example 中可能作为占位说明出现，需要人工判断。
- 如果你知道历史上出现过的真实用户名、密码片段或密钥片段，请额外对这些片段做本地扫描，但不要把片段写进文档。
- 如果命中真实值，先停止提交，删除或替换为占位符后再扫描。
- 不要把扫描输出中的真实密钥粘贴到聊天。

## 日志处理

排查问题时可以提供：

- HTTP 状态码。
- 接口路径。
- 脱敏后的错误类型。
- 容器健康状态。

不要提供：

- Authorization header。
- Cookie。
- 完整卡密。
- 用户联系方式。
- 支付回调原文。
- `.env` 或 `config.yml` 内容。

## GitHub 授权

不要索要或公开 GitHub 密码。推荐方式：

- 用户先创建空仓库，提供 HTTPS/SSH repo URL。
- 或使用本机已登录的 `gh`，在执行前确认仓库名和 public/private。
- 如必须使用 Personal Access Token，不要写入文档、remote URL 或 shell history。
