# 为 big Tools 配置 Google 登录

普通用户无需创建 Google Cloud 项目或提供客户端 JSON。在 Antigravity 官方应用中点击「登录」，按浏览器提示完成授权。如果已安装官方 CLI，也可以运行 `agy login`，再用 `agy login --status` 查看登录状态。官方桌面应用、CLI 和 IDE 扩展共享本机登录状态。此次登录不会自动在 big Tools 中新增可独立切换的账号卡。详见 [Antigravity 官方登录说明](https://antigravity.google/docs/install/)。

[Antigravity 官方 FAQ](https://antigravity.google/docs/faq/) 允许第三方界面通过受支持的接口调用未经修改的官方程序，禁止第三方软件在官方运行环境之外直接使用 Antigravity 的订阅权益或 OAuth 令牌。注册 Google 桌面客户端能标识应用，无法单独取得这些权限。中转供应商的 API Key 与 Google 登录无关。

## 已获准集成时的发布配置

仅在 Google 已明确支持你的应用和用途时进行以下配置。请先确认获准的权限覆盖实际功能，再测试授权返回、账号卡创建和续期。仅看到 Google 登录页不能证明这些功能可用。

1. 在维护者管理的 Google Cloud 项目中打开 [Google Auth Platform](https://console.cloud.google.com/auth/overview)，设置 big Tools 的应用名称、受众和获准的数据访问范围。在测试状态下，先将用于验证的 Google 账号加入测试用户。面向公众发布之前，按 Google 对所请求权限的要求完成审核。
2. 在「客户端」中新建 **桌面应用** 类型的客户端，专供 big Tools 使用。Google 的[桌面应用授权说明](https://developers.google.com/identity/protocols/oauth2/native-app)介绍了客户端注册和本机回调。Google 是否允许此项目使用所请求的 Antigravity 权限，以实际同意页面和授权结果为准。
3. 先在本机测试，无需发版。将桌面客户端 JSON 保存到仓库外，在 big Tools 的「设置 → Antigravity → 授权与连接 → 选择客户端文件」中导入。如提示重启，先重启软件。重新打开「Antigravity → 添加账号 → OAuth 授权」，点击「开始 OAuth 授权」。核对 Google 同意页上的应用和权限，测试取消、授权返回、账号卡创建和刷新。如果 Google 拒绝所需权限，请先核实应用能否获得这些权限。
4. 本机验证通过后，在 GitHub 仓库的 Settings → Secrets and variables → Actions 中设置两个 repository secrets。把该桌面客户端的 `client_id` 填入 `BIGTOOLS_PUBLIC_GOOGLE_DESKTOP_ID`，把同一个桌面客户端的 `client_secret` 填入 `BIGTOOLS_PUBLIC_GOOGLE_DESKTOP_SECRET`。
5. 用 GitHub Actions 构建 Windows 测试包。在没有本机覆盖配置的环境中，分别测试全新安装和从上一个公开版本升级。确认无需导入文件即可进入 Google 登录并完成账号卡创建、刷新和切换。导入过 JSON 的开发机优先使用本机配置，无法验证安装包是否内置了客户端。修改 GitHub 设置不会改变已经发布的安装包。
6. 获准使用且验证通过后，可将仓库的 Actions 变量 `BIGTOOLS_REQUIRE_GOOGLE_DESKTOP` 设为 `true`，使正式发布在两项注册信息都缺失时停止。默认情况下，两项都缺失会给出警告，其他功能仍可发布。只提供一项、格式错误或编译产物未包含已配置的注册信息都会导致检查失败。打包检查无法验证 Google 授权结果。

**桌面应用中的注册信息可以从安装包读取。** 这两个 GitHub 项只适用于允许随 big Tools 公开分发的桌面应用注册信息。切勿使用网页应用的保密密钥、服务账号私钥、个人令牌或其他应用的注册信息。不要把客户端 JSON 加入 Git 或发到聊天中。未配置这两项时仍可使用供应商的 API Key 功能。

## 仅覆盖本机配置

需要在开发机上使用单独的注册信息时，可以在「设置 → Antigravity → 授权与连接」选择桌面应用的 JSON。本机环境变量和系统凭据库中明确配置的客户端优先于发布版本的默认值。普通用户无需进行此项设置。
