# Install on macOS

Install:

- Git
- Docker Desktop for macOS
- Node.js and Corepack for frontend development
- Go for backend development

Apple Silicon notes:

- Prefer current Docker Desktop builds.
- Some third-party images may require multi-arch support.
- If an image is amd64-only, build with the correct platform flag.

Intel notes:

- Standard Docker Compose workflow usually works without platform flags.

```bash
git clone https://github.com/your-org/bigtools.git
cd bigtools
cp .env.example .env
```

Then follow `DEPLOY_DOCKER.md`.
