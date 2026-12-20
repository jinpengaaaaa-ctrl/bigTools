# 为 big Tools 配置 Google 登录

这一步由发布安装包的维护者完成一次。安装 Antigravity 桌面端或填入中转供应商的 API Key，都不会自动为 big Tools 配置 Google 登录。配置随安装包发布后，普通用户在 Antigravity 的「添加账号」中点击「开始 OAuth 授权」，即可在浏览器选择 Google 账号。Google 授权并成功返回后，big Tools 才会创建账号卡片。

## 发布者设置

1. 在维护者管理的 Google Cloud 项目中打开 [Google Auth Platform](https://console.cloud.google.com/auth/overview)，设置 big Tools 的应用名称、受众和数据访问范围。在测试状态下，先将用于验证的 Google 账号加入测试用户。面向公众发布之前，按 Google 对所请求权限的要求完成审核。
2. 在「客户端」中新建 **桌面应用** 类型的客户端，专供 big Tools 使用。Google 的[桌面应用授权说明](https://developers.google.com/identity/protocols/oauth2/native-app)介绍了客户端注册和本机回调。Google 是否允许此项目使用所请求的 Antigravity 权限，以实际同意页面和授权结果为准。
3. 在 GitHub 仓库的 Settings → Secrets and variables → Actions 中设置两个 repository secrets。把该桌面客户端的 `client_id` 填入 `BIGTOOLS_PUBLIC_GOOGLE_DESKTOP_ID`，把同一个桌面客户端的 `client_secret` 填入 `BIGTOOLS_PUBLIC_GOOGLE_DESKTOP_SECRET`。
4. 可以先用 GitHub Actions 构建 Windows 测试包，无需发布给现有用户。在没有本机覆盖配置的安装中打开 Antigravity，点击「开始 OAuth 授权」。检查同意页显示 big Tools 的身份，并测试同意、取消和成功添加账号。修改 GitHub 设置不会改变已经发布的安装包。

**桌面应用中的注册信息可以从安装包读取。** 这两个 GitHub 项只适用于允许随 big Tools 公开分发的桌面应用注册信息。切勿使用网页应用的保密密钥、服务账号私钥、个人令牌或其他应用的注册信息。不要把客户端 JSON 加入 Git 或发到聊天中。未配置这两项时仍可使用供应商的 API Key 功能。

## 仅覆盖本机配置

需要在开发机上使用单独的注册信息时，可以在「设置 → Antigravity → 授权与连接」选择桌面应用的 JSON。本机环境变量和系统凭据库中明确配置的客户端优先于发布版本的默认值。普通用户无需进行此项设置。
