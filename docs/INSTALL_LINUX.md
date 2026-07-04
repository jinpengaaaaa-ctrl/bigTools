# Install on Linux

Recommended server distributions:

- Ubuntu
- Debian
- Rocky Linux
- CentOS Stream
- openEuler

Install Docker and Git, then clone the project:

```bash
git clone https://github.com/your-org/bigtools.git
cd bigtools
cp .env.example .env
```

For Ubuntu/Debian:

```bash
sudo apt-get update
sudo apt-get install -y ca-certificates curl git
```

For RHEL-compatible systems:

```bash
sudo dnf install -y git curl ca-certificates
```

Open firewall ports `80` and `443`, configure DNS, then follow
`DEPLOY_DOCKER.md`.
