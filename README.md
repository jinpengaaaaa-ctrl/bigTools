<p align="center"><img src="public/bigTools.png" width="88" alt="big Tools"></p>

# big Tools

在同一个桌面窗口管理 Codex、Codex API 服务和 Antigravity。Antigravity 支持账号与中转供应商，选好模型后可以从卡片直接启动客户端。开始工作前，先看看各账号的剩余额度和重置时间，再切换账号或打开独立实例。需要把开发工具接到本地服务时，可以直接在「Codex API 服务」中配置成员、模型和访问密钥，查看请求日志与用量。

[下载桌面版](https://github.com/jinpengaaaaa-ctrl/bigTools/releases/latest) · [更新记录](CHANGELOG.zh-CN.md) · [桌面端源码](https://github.com/jinpengaaaaa-ctrl/bigTools/tree/main)

# 安装该软件图示教程

1. 打开仓库首页，点击右侧的 **Releases**。

   ![仓库首页右侧标出的 Releases 入口](docs/install/01-open-releases.png)

2. 选择带有 **Latest** 标记的版本。如果下载列表已折叠，点击 **Show all … assets** 展开。

   ![在发布页面选择版本并展开全部下载文件](docs/install/02-show-assets.png)

3. 根据电脑系统和处理器选择安装包。以 Windows x64 为例，点击文件名以 `x64-setup.exe` 结尾的安装程序。图中的版本号仅作示例。

   ![Windows x64 安装程序在下载列表中的位置](docs/install/03-download-installer.png)

4. 下载完成后，双击安装程序，按窗口提示完成安装。

   ![双击已下载的 Windows 安装程序](docs/install/04-run-installer.png)

## 选择安装包

v1.0.10 提供 Windows 安装包。macOS 和 Linux 用户请到 [v1.0.6 下载页](https://github.com/jinpengaaaaa-ctrl/bigTools/releases/tag/v1.0.6) 选择对应文件。

| 系统 | 推荐下载 |
| --- | --- |
| Windows 10 / 11 | 常用电脑选 `x64-setup.exe`，ARM 设备选 `arm64-setup.exe`。另有 x64 MSI 和便携压缩包。 |
| macOS | Apple 芯片选 `aarch64.dmg`，Intel 选 `x64.dmg`，也可选择 `universal.dmg`。 |
| Linux | 按架构选择 AppImage、DEB 或 RPM。无桌面环境可使用 `bigtools-cli` 压缩包。 |

安装前可用 `SHA256SUMS.txt` 核对文件。更新清单和 `.sig` 由应用自动读取，无需手动安装。当前安装包未使用 Windows 发布者证书或 Apple Developer ID 公证，系统可能提示来源未知。

## 开始使用

1. 打开「Codex」，添加你有权使用的账号。查看用量后，可按项目管理会话、实例、分组、供应商和代理。
2. 如需提供本地接口，打开「Codex API 服务」，选择成员和可用模型，设置密钥并启动服务。将页面中显示的地址及密钥填入客户端。请妥善保管密钥，只向可信客户端开放访问。
3. 在「Antigravity」中可以添加中转供应商。填写请求地址和 API Key 后，可以按 ID 搜索该密钥列出的模型。自定义配置默认使用 Gemini 原生协议。使用个人 Google 账号时，可在 Antigravity 官方应用内登录。关于官方登录与 big Tools 账号卡的区别，请参阅 [Antigravity 登录说明](docs/antigravity-google-login.md)。
4. 桌面端会定期检查新版本，也可以从侧栏手动检查。点击更新后，应用会下载并校验签名，再调用对应平台的安装程序。系统权限确认仍需手动完成。使用系统包管理器安装的版本请按应用提示操作。

## 开发和发布

桌面端位于 `main` 分支。准备好 Node.js、Rust 和对应系统的 Tauri 2 构建依赖后，运行 `npm ci` 和 `npm run tauri:dev`。`npm run build` 构建前端，`npm run tauri -- build` 构建桌面应用。

准备新版本时，先更新 `package.json`、`package-lock.json` 和双语更新日志。运行 `npm run sync-version`，将版本号同步到 Tauri 配置、`src-tauri/Cargo.toml` 和根目录的 `Cargo.lock`。提交这些变更后推送同版本的 `vX.Y.Z` 标签。GitHub Actions 将按平台打包，生成签名、校验和及更新清单。发布需要 `BIGTOOLS_UPDATER_KEY` 和 `BIGTOOLS_UPDATER_PASSWORD` 两个 Actions 密钥。请勿在仓库中存储私钥。

Windows x64 发布会复用 `main` 上的依赖缓存。Rust 依赖或构建配置变动后，`Windows release cache` 会自动检查缓存，完全匹配时跳过编译。更换工具链或缓存过期时，也可在 Actions 中选择 `main` 手动运行此工作流。它不读取签名密钥，也不发布软件。缓存缺失时，正式发布仍会正常编译和签名。

## 许可

big Tools 是独立项目，与 OpenAI 无隶属关系。
