# big Tools 更新记录

## [1.0.16] - 2026-12-21

- 修复先使用 API 供应商卡片启动 Antigravity 后，再切换其他 Google 账号卡片启动时未切回对应账号的问题：切回账号或启动绑定默认实例时自动恢复 `~/.gemini/config/config.json` 退出 API 网关模式，并确保完整重启桌面端以加载目标账号凭据。
- 修复 macOS Universal DMG 打包阶段 `hdiutil detach` 偶发 `Resource busy` 导致构建失败的问题：调整 Finder 布局后主动关闭窗口、刷新磁盘缓冲并增加卸载重试退避。
- 移除 Antigravity「选择客户端」弹窗中「仅切号会更新登录凭据…」与「缺少新版桌面端权限…」两行提示文案。
- 全平台构建发布（Windows x64/ARM64、macOS Apple Silicon/Intel/Universal、Linux x64/ARM64 及 Linux CLI）。

## [1.0.15] - 2026-12-21

- 左侧切换到 Antigravity 时同步固定展示顶部横幅栏，与 Codex 页面保持一致。
- 移除 Antigravity 顶部标题栏中的「桌面版 版本号」徽章。
- Antigravity 底部分页栏统一改为 Codex 卡片样式，并在任意窗口大小与界面缩放比例下始终固定贴底。
- 恢复全平台构建发布（Windows x64/ARM64、macOS Apple Silicon/Intel/Universal、Linux x64/ARM64 及 Linux CLI）。

## [1.0.14] - 2026-12-21

- 修复 `resolve_antigravity_launch_path` 可见性导致的 Windows 编译失败问题，完整包含 v1.0.13 的统一「Google 授权」流程与 Windows 后台工作进程修复。

## [1.0.13] - 2026-12-21

- 修复 Windows 入口缺少 `try_run_antigravity_background_worker` 分发导致的「官方 agy login 未返回授权链接」问题，确保后台静默调用官方 `agy` CLI 正常执行。
- 同步最新 Antigravity 统一「Google 授权」流程：点击「打开浏览器授权」后在浏览器完成登录，复制页面显示的授权码粘贴到输入框并点击「确认授权」即可自动生成账号卡片。
- 完整支持统一授权凭据存储（`antigravity-unified`）、令牌自动续期、配额刷新与桌面端 / IDE / CLI 切号启动，同时保留自定义供应商功能，无需配置任何第三方 OAuth 密钥。

## [1.0.12] - 2026-12-21

- Antigravity 添加账号现通过独立隔离环境调用官方 `agy login` 生成 Google 授权链接并创建账号卡片，无需配置发布者 Google OAuth 密钥或导入客户端 JSON。
- 若本机尚未安装官方 `agy` CLI，授权弹窗内支持一键自动下载安装并在完成后自动生成授权链接。
- 支持通过官方 `agy` CLI 自动续期账号令牌、刷新配额及切号启动 Antigravity 桌面端。

## [1.0.10] - 2026-12-20

- 修复 Windows 构建时版本号不同步的问题。使用 v1.0.8 的用户可以直接更新到 v1.0.10。
- 浏览器授权默认优先打开 Google Chrome。找不到 Chrome 时自动尝试系统默认浏览器，也可以手动指定浏览器。
- Antigravity 添加账号时会显示授权按钮和配置状态。本版未内置 Google 桌面登录配置，全新安装后暂时无法通过 OAuth 添加账号卡。中转供应商仍可使用 API Key。
- 提供 Windows x64 和 ARM64 安装程序，以及 x64 MSI 和便携压缩包。

[桌面端源码与许可声明](https://github.com/jinpengaaaaa-ctrl/bigTools/blob/v1.0.10/NOTICE.md)

## [1.0.9] - 2026-12-20

- 改进 Antigravity OAuth 浏览器授权流程和账号启动处理。
- 增加 Windows 浏览器回退逻辑，并完善 Google 桌面 OAuth 配置提示。
- 本版构建未完成，相关改动包含在 v1.0.10 中。

## [1.0.8] - 2026-12-20

- Antigravity 供应商的模型列表会显示返回总数，支持输入 `Gemini 4` 等关键词筛选。带版本号的 Gemini 模型按版本从高到低展示，已有卡片的默认模型保持不变。
- 获取模型时会继续读取后续分页。如果原生目录中找不到想要的型号，可以手动查询同一供应商的兼容目录。卡片仍使用原先选择的协议。
- 修复 Antigravity 添加账号时一直显示「正在生成授权链接」的问题。此安装包未内置 big Tools 的 Google 登录配置，首次安装时会说明原因。供应商模型列表可直接使用供应商的 API Key 查询。
- 本版提供 Windows x64 和 ARM64 更新。已使用 x64 安装程序的用户可从侧栏点击「检查更新」。

[桌面端源码与许可声明](https://github.com/jinpengaaaaa-ctrl/bigTools/blob/v1.0.8/NOTICE.md)

## [1.0.7] - 2026-12-20

- Antigravity 现在有独立的侧栏入口。可添加账号或中转供应商，在卡片中选择模型并启动客户端。自定义供应商默认使用 Gemini 原生协议。
- 供应商和账号卡片共用七个底部按钮。供应商支持标签、备注、刷新可用模型、导出配置和回收站恢复。导出不含 API Key、标签或私人备注。
- Codex API 服务可从 Codex 下方展开。更新了 Codex 账号、会话和本地 API 服务的相关功能。
- 本版提供 Windows x64 和 ARM64 安装包，并为 x64 提供 MSI 和便携包。macOS 和 Linux 继续使用 v1.0.6。

[桌面端源码与许可声明](https://github.com/jinpengaaaaa-ctrl/bigTools/blob/v1.0.7/NOTICE.md)

## [1.0.6] - 2026-12-19

- Codex 新手指引可以连续点击「下一步」走完四步，无需登录。第 4 步会在默认 API 服务卡片右侧显示同等大小的示例账号卡片，点击三角形即可完成演示。
- API 服务卡片底部的七个操作按钮已放大并均匀排开。原有按钮顺序和功能保持不变。
- 此版本提供 Windows、macOS 和 Linux 安装包、Linux 命令行工具和桌面应用更新。

[桌面端源码与许可声明](https://github.com/jinpengaaaaa-ctrl/bigTools/blob/v1.0.6/NOTICE.md)

## [1.0.5] - 2026-12-19

- 首次打开默认进入 Codex。引导会依次指出添加账号、OAuth 浏览器授权以及新账号卡片上的启动按钮。
- Codex API 服务首次打开时会介绍账号池、客户端 Key、服务开关和连接地址。两套引导都支持随时跳过，也可以点各自「账号管理」右侧的问号重看。
- 默认窗口的账号卡片每行显示三张，速度选择靠右。顶部优先展示能放下的按钮，缩窄窗口后可在「更多」里找到其余操作。
- 侧栏可以收起。展开时，导航下方用浅色文字提示其他 AI 功能正在开发。README 新增四步图示安装教程。

本次提供 Windows x64 安装程序。已使用 x64 setup.exe 安装的用户可在软件左下角点击「检查更新」升级。

[桌面端源码与许可声明](https://github.com/jinpengaaaaa-ctrl/bigTools/blob/v1.0.5/NOTICE.md)

## [1.0.4] - 2026-12-19

- Windows 默认打开常规 Codex 桌面端，不再弹出 Skydive 选择框。
- 修复添加账号时「在浏览器中打开」报错，恢复系统默认浏览器、已安装浏览器列表和自定义浏览器选择。
- 账号总览缩短搜索框，突出「添加账号」，放大工具栏和卡片操作按钮，并增加四周留白。
- API 服务在卡片视图中默认排在第一格，保留空账号池插图，监听范围和速度设置移至卡片底部。

本次提供 Windows x64 安装程序，可从软件左下角「检查更新」升级。

[桌面端源码与许可声明](https://github.com/jinpengaaaaa-ctrl/bigTools/blob/v1.0.4/NOTICE.md)

## [1.0.3] - 2026-12-19

- Windows 商店版 Codex 同时提供两个启动入口时，可以选择常规桌面端 app 或 Skydive。选择适用于默认客户端和独立实例。
- 账号列表支持独立滚动，分页栏固定在底部。API 服务的账号状态靠右显示，侧栏使用机器人标识。
- 更新 Windows 图标和现有桌面快捷方式。推广条增加点击粒子动画，小猫提示链接打不开时可以关闭代理后重试。
- 设置页新增备份目录切换与迁移、背景预设和本地图片，恢复通用设置。

本次提供 Windows x64 安装程序。使用 setup.exe 安装的用户可在左下角点击「检查更新」。

[桌面端源码与许可声明](https://github.com/jinpengaaaaa-ctrl/bigTools/blob/v1.0.3/NOTICE.md)

## [1.0.2] - 2026-12-19

### Windows 更新测试

- 更新应用图标、浅色与深色主题。账号页改用单行导航、分层工具栏、横向 API 服务卡片和分区账号卡片。
- 调整 API 服务、代理管理、悬浮窗、入门引导和设置页的布局。将鼠标移到推广条上，可以看到小猫提示。
- 仅发布 Windows 版。已用 x64 安装程序安装的用户可在左下角点击「检查更新」。macOS 与 Linux 仍使用 [1.0.1](https://github.com/jinpengaaaaa-ctrl/bigTools/releases/tag/v1.0.1)。

[桌面端源码与许可声明](https://github.com/jinpengaaaaa-ctrl/bigTools/blob/v1.0.2/NOTICE.md)

## [1.0.1] - 2026-12-18

### 新增

- 在 Codex 和 API 服务页顶部新增推广条，点击「选购」即可打开商店。
- 在「Codex」中管理账号、查看剩余额度和重置时间，切换会话与独立实例。
- 在「Codex API 服务」中管理服务成员、访问密钥和模型，查看请求日志及用量。
- 支持桌面端更新提醒和签名校验。收到提醒后点击更新即可开始下载安装。

Windows 常用电脑请选择 `x64-setup.exe`。macOS 可选择通用版 `universal.dmg`。Linux 请按系统和架构选择 AppImage、DEB 或 RPM。安装包未经 Windows 发布者证书签名或 Apple 公证，安装时可能出现安全提示。

[桌面端源码与许可声明](https://github.com/jinpengaaaaa-ctrl/bigTools/blob/main/NOTICE.md)
