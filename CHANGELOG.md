# big Tools changelog

## [1.0.16] - 2026-12-21

- Fix Antigravity account switching after launching an API provider card: automatically restore `~/.gemini/config/config.json` (disabling the API gateway) and force a full desktop restart when switching back to a Google account card or launching a bound default instance.
- Fix macOS Universal DMG packaging (`hdiutil detach` `Resource busy`) by closing the Finder DMG layout window, flushing disk writes, and increasing detach retry backoff.
- Remove the redundant desktop switch and sign-in scope hint paragraphs from the Antigravity client launch dialog.
- Build and publish installers for all platforms (Windows x64/ARM64, macOS Apple Silicon/Intel/Universal, Linux x64/ARM64, and Linux CLI).

## [1.0.15] - 2026-12-21

- Keep the top promo banner fixed when switching to Antigravity pages, matching Codex.
- Remove the installed desktop version badge from the Antigravity header bar.
- Match the Codex rounded card style for the Antigravity pagination footer and keep it pinned to the bottom of the window across all window sizes and zoom levels.
- Build and publish installers for all platforms (Windows x64/ARM64, macOS Apple Silicon/Intel/Universal, Linux x64/ARM64, and Linux CLI).

## [1.0.14] - 2026-12-21

- Fix Rust visibility of `resolve_antigravity_launch_path` so the Windows release build compiles cleanly (includes all unified Google authorization and Windows background worker fixes from v1.0.13).

## [1.0.13] - 2026-12-21

- Fix Windows background worker dispatch in `src-tauri/src/main.rs` so official `agy` CLI invocations (`agy login --no-browser`, quota refresh, token renewal, and plan tier sync) execute properly instead of exiting early.
- Adopt the latest unified Google authorization flow (`Google 授权`): open the official Google authorization URL in the browser, paste the Google authorization code, and click confirm to create or reauthorize the Antigravity account card.
- Support unified OAuth credential storage (`antigravity-unified`) and active account sync for seamless Antigravity Desktop / IDE / CLI switching and quota refresh without hardcoded Google OAuth secrets.

## [1.0.12] - 2026-12-21

- Sign in to Antigravity accounts directly through the official Antigravity CLI (`agy login`) in an isolated per-session profile, without requiring publisher Google OAuth secrets or client JSON files.
- Offer one-click installation of the official `agy` CLI inside the OAuth dialog if it is not yet installed, then prepare the Google authorization link automatically.
- Renew CLI-backed account tokens and refresh Gemini/Claude quotas seamlessly through the official `agy` CLI.

## [1.0.10] - 2026-12-20

- Fixed a version mismatch that blocked Windows packaging. Users on v1.0.8 can update directly to v1.0.10.
- Browser sign-in now tries Google Chrome first and falls back to the system default when Chrome is unavailable. You can also choose a browser manually.
- The Antigravity account dialog keeps the authorization button visible and explains missing configuration. This build does not include a Google desktop registration, so fresh installations cannot add account cards through OAuth. API key providers remain available.
- Includes Windows x64 and ARM64 installers, an x64 MSI, and an x64 portable archive.

[Desktop source and license notices](https://github.com/jinpengaaaaa-ctrl/bigTools/blob/v1.0.10/NOTICE.md)

## [1.0.9] - 2026-12-20

- Improve the Antigravity OAuth browser authorization flow and account launch handling.
- Add Windows browser fallback behavior and clearer Google desktop OAuth configuration guidance.
- This build did not complete. Its changes are included in v1.0.10.

## [1.0.8] - 2026-12-20

- The Antigravity provider editor shows the model count and supports searches such as `Gemini 4`. Higher numbered Gemini versions appear first. Existing cards keep their default model.
- Model discovery follows catalog pagination. If the native catalog does not list a model, you can check the same provider's compatible catalog without changing the card's protocol.
- Fixed the Antigravity sign-in dialog getting stuck while preparing the authorization link. This installer does not include a big Tools Google login registration. A fresh installation explains what is missing. Provider model discovery works with the provider's API key.
- Windows x64 and ARM64 updates are available in this release. Existing x64 setup installations can use **Check for updates** in the sidebar.

[Desktop source and license notices](https://github.com/jinpengaaaaa-ctrl/bigTools/blob/v1.0.8/NOTICE.md)

## [1.0.7] - 2026-12-20

- Open Antigravity from its own sidebar entry to add accounts or API providers, choose a model, and launch the client. Custom providers default to the Gemini native protocol.
- Account and provider cards share seven footer actions. Providers support tags, notes, model availability checks, configuration export, and recycle bin recovery. Exports omit the API key, tags, and private notes.
- Open Codex API Service under Codex in the sidebar. This release also updates Codex account, session, and local API service handling.
- Windows x64 and ARM64 installers are included, along with an x64 MSI and portable archive. macOS and Linux remain on v1.0.6.

[Desktop source and license notices](https://github.com/jinpengaaaaa-ctrl/bigTools/blob/v1.0.7/NOTICE.md)

## [1.0.6] - 2026-12-19

- Walk through all four Codex onboarding steps with Next, without signing in. The last step places a sample account beside the default API service card at the same size. Click its triangular launch button to finish the demo.
- The seven actions at the bottom of the API service card are larger and evenly spaced. Their order and behavior stay the same.
- This release includes Windows, macOS, and Linux packages, Linux CLI archives, and desktop updater files.

[Desktop source and notices](https://github.com/jinpengaaaaa-ctrl/bigTools/blob/v1.0.6/NOTICE.md)

## [1.0.5] - 2026-12-19

- New installations open on Codex. The guide walks through adding an account, authorizing it in the browser, and finding its launch button.
- Codex API Service has its own guide to members, client keys, the service switch, and the connection address. Skip either guide at any time or replay it from the question mark beside Account Management.
- The default window fits three account cards per row. Speed controls sit on the right, and navigation actions move into More as the window narrows.
- The sidebar can collapse. When expanded, a faint note indicates that more AI features are in development. The README includes a four-step illustrated installation guide.

This release includes the Windows x64 setup executable. Existing x64 setup installations can upgrade using Check for updates in the sidebar.

[Source and attribution](https://github.com/jinpengaaaaa-ctrl/bigTools/blob/v1.0.5/NOTICE.md)

## [1.0.4] - 2026-12-19

- Windows opens the regular Codex desktop app without prompting for Skydive.
- Fixed the browser launch error when adding an account. The system default, installed browsers, and custom browsers are available again.
- Enlarged toolbar and card actions, emphasized Add account, shortened the search field, and increased padding.
- The API service now occupies the first grid cell. Its empty illustration remains, with network scope and speed controls in the footer.

This release provides the Windows x64 setup executable. Use Check for updates in the sidebar to upgrade.

[Source and attribution](https://github.com/jinpengaaaaa-ctrl/bigTools/blob/v1.0.4/NOTICE.md)

## [1.0.3] - 2026-12-19

- Choose app or Skydive when the Windows Store installation registers both Codex entries. The choice applies to default and managed desktop launches.
- Scroll the account list with pagination anchored at the bottom. The API account status sits beside its value, and the sidebar features the robot logo.
- Updated Windows installer and shortcut icons. The shop banner scatters into particles and reforms when clicked.
- Choose or migrate the backup directory, select a background or local image, and adjust general preferences in Settings.

This release provides the Windows x64 setup executable. Existing setup.exe installations can use Check for updates in the sidebar.

[Source and attribution](https://github.com/jinpengaaaaa-ctrl/bigTools/blob/v1.0.3/NOTICE.md)

## [1.0.2] - 2026-12-19

### Windows update test

- Updated the app icon and both color themes. The accounts view now groups navigation, controls, local API status and quota information into distinct sections.
- Refreshed API service, proxy, floating window, onboarding and settings views. Hover over the shop banner to see the kitten's reminder.
- Windows only. Existing Windows installations can check for updates from the lower-left corner. [Version 1.0.1](https://github.com/jinpengaaaaa-ctrl/bigTools/releases/tag/v1.0.1) remains available for macOS and Linux.

[Source and attribution](https://github.com/jinpengaaaaa-ctrl/bigTools/blob/v1.0.2/NOTICE.md)

## [1.0.1] - 2026-12-18

### Added

- Open the shop directly from a compact banner above the Codex and API service views.
- Manage Codex accounts, inspect quota resets and work with sessions and isolated instances.
- Configure local API service members, keys and models. Review requests and usage in one place.
- Check for desktop updates and start a signature-verified download and installation with one click.

Choose `x64-setup.exe` for most Windows PCs or `universal.dmg` for macOS. On Linux, choose the AppImage, DEB or RPM for your architecture. These builds lack Windows publisher signing and Apple notarization. Your system may display a security warning.

[Desktop source and attribution](https://github.com/jinpengaaaaa-ctrl/bigTools/blob/main/NOTICE.md)
