# Pinned upstream sources

The source trees under `src/` are vendored into this workspace so that bigTools
feature development, testing, and deployment do not depend on mutable upstream
branches during a build.

| Component | Upstream | Pinned commit |
| --- | --- | --- |
| API | https://github.com/dujiao-next/dujiao-next | `b4368cbf14d431993b4c8cd0e930f6b5d86b240c` |
| Admin | https://github.com/dujiao-next/admin | `6b40196713b8a86057d92a630e9a8a930afbe5ba` |
| Storefront | https://github.com/dujiao-next/user | `3004e6bf3c1bfcaf325d763858f74c9a4e559174` |
| Supplier portal | bigTools local scaffold | Phase 1, no upstream |

Upstream updates must be imported deliberately, reviewed, and tested before the
pinned commits in this file are changed.
