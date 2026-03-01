# ChatGPT Account Bot

Small Telegram bot for educational automation experiments with account flow simulation.

## Educational Use Only

This project is for learning and controlled testing only.

- Do not use it for abuse, spam, fraud, or bypassing platform rules
- You are fully responsible for how you use this code

## Quick Start (Use Published Image)

1. Copy env template:

```bash
cp .env.example .env
```

2. Fill your `TELEGRAM_BOT_TOKEN` in `.env`
3. Pull latest images and run:

```bash
docker compose pull
docker compose up -d
```

That will run:

- `playwright` container for browser engine
- `bot` container from `ghcr.io/codewithwan/chatgpt-acc-bot:latest`

## First Bot Setup

In Telegram chat with your bot:

1. `/start`
2. `/setup` (first user becomes owner)
3. `/add-user 123456789` (allow other user IDs)

Useful commands:

- `/status`
- `/create <password> <count> [--debug]`
- `/remove-user 123456789`
- `/list-user`

## Data Persistence

SQLite data is stored on host at `./data` (mounted to `/app/data`).

## Local Development Build

If you want local image build instead of pulling registry image:

```bash
docker compose -f docker-compose.yml -f docker-compose.dev.yml up -d --build
```

## CI/CD

- CI runs tests, vet checks, and Docker build on PR and push
- Release workflow publishes Docker image to GHCR
- `latest` is published from `main`
- SemVer tags like `v1.2.3` publish versioned image tags

## Versioning

This repo follows SemVer via git tags:

- `vMAJOR.MINOR.PATCH` (example: `v1.0.0`)

## Contributing

Please read `CONTRIBUTING.md` before opening PR.
