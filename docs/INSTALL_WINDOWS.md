# Install on Windows

Recommended Windows setup:

1. Install Windows 11 or Windows 10 with virtualization enabled.
2. Install WSL2.
3. Install Docker Desktop and enable the WSL2 backend.
4. Install Git for Windows.
5. Clone the repository inside the WSL filesystem when possible.

```powershell
wsl --install
git clone https://github.com/your-org/bigtools.git
cd bigtools
copy .env.example .env
```

Edit `.env`, then follow `DEPLOY_DOCKER.md`.

Common issues:

- Docker Desktop not running.
- Project stored under a slow Windows-mounted path.
- Ports `80` or `443` already used by another program.
- WSL2 memory too low for frontend builds.
