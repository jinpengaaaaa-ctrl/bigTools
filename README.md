<p align="center"><img src="public/bigTools.png" width="88" alt="big Tools"></p>

# big Tools

在同一个桌面窗口管理 Codex 账号和本地 API 服务。开始工作前，先看看各账号的剩余额度和重置时间，再切换账号或打开独立实例。需要把开发工具接到本地服务时，可以直接在「Codex API 服务」中配置成员、模型和访问密钥，查看请求日志与用量。

[下载桌面版](https://github.com/jinpengaaaaa-ctrl/bigTools/releases/latest) · [更新记录](CHANGELOG.zh-CN.md) · [桌面端源码](https://github.com/jinpengaaaaa-ctrl/bigTools/tree/main)

## 安装该软件图示教程
<img width="1116" height="882" alt="1120dfc6e1aca7b811d6059a9f757e3b" src="https://github.com/user-attachments/assets/cca481a2-d09d-4b38-9e8d-e1d7c5772fdf" />
<img width="1221" height="847" alt="eb2524df6c179a1bb60511078a8fdc51" src="https://github.com/user-attachments/assets/046b92c4-9d0e-4faf-9767-8fe1c13249ef" />
<img width="850" height="485" alt="1e3750227b18e7f06b8503aefa830a22" src="https://github.com/user-attachments/assets/bef389f3-36ab-4891-a899-18d306772594" />
<img width="426" height="314" alt="d50e1ebf66427549ee5cbd7355982731" src="https://github.com/user-attachments/assets/83672f06-94a6-4e8b-ae11-d8ddb70d5684" />


## 选择安装包

| 系统 | 推荐下载 |
| --- | --- |
| Windows 10 / 11 | 常用电脑选 `x64-setup.exe`，ARM 设备选 `arm64-setup.exe`。另有 x64 MSI 和便携压缩包。 |
| macOS | Apple 芯片选 `aarch64.dmg`，Intel 选 `x64.dmg`，也可选择 `universal.dmg`。 |
| Linux | 按架构选择 AppImage、DEB 或 RPM。无桌面环境可使用 `bigtools-cli` 压缩包。 |

安装前可用 `SHA256SUMS.txt` 核对文件。更新清单和 `.sig` 由应用自动读取，无需手动安装。当前安装包未使用 Windows 发布者证书或 Apple Developer ID 公证，系统可能提示来源未知。

## 开始使用

1. 打开「Codex」，添加你有权使用的账号。查看用量后，可按项目管理会话、实例、分组、供应商和代理。
2. 如需提供本地接口，打开「Codex API 服务」，选择成员和可用模型，设置密钥并启动服务。将页面中显示的地址及密钥填入客户端。请妥善保管密钥，只向可信客户端开放访问。
3. 桌面端会定期检查新版本，也可以从侧栏手动检查。点击更新后，应用会下载并校验签名，再调用对应平台的安装程序。系统权限确认仍需手动完成。使用系统包管理器安装的版本请按应用提示操作。

## 开发和发布

桌面端位于 `main` 分支。准备好 Node.js、Rust 和对应系统的 Tauri 2 构建依赖后，运行 `npm ci` 和 `npm run tauri:dev`。`npm run build` 构建前端，`npm run tauri -- build` 构建桌面应用。

新版本需同步调整 `package.json`、锁文件、Tauri 配置和双语更新日志。运行 `npm run sync-version`，核对 `Cargo.lock` 中的 `big-tools` 版本，提交后推送同版本的 `vX.Y.Z` 标签。GitHub Actions 将按平台打包，生成签名、校验和及更新清单。发布需要 `BIGTOOLS_UPDATER_KEY` 和 `BIGTOOLS_UPDATER_PASSWORD` 两个 Actions 密钥。请勿在仓库中存储私钥。

## 许可

big Tools 是独立项目，与 OpenAI 无隶属关系。
