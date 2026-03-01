# Contributing

Thanks for contributing.

## Ground Rules

- Keep it educational and responsible
- Keep changes focused and small
- Add/update tests when behavior changes
- Keep files clean and readable

## Commit Format (Required)

Use Conventional Commits:

- `feat: ...`
- `fix: ...`
- `chore: ...`
- `docs: ...`
- `refactor: ...`
- `test: ...`
- `ci: ...`

Examples:

- `feat: add /status command for instance metrics`
- `chore: split access store into owner and user layers`

## Branch and PR

1. Create a branch from `main`
2. Open PR with clear description
3. Ensure CI is green before merge

## Release and Versioning

- Use SemVer tags: `vMAJOR.MINOR.PATCH`
- Tag push triggers Docker image publish workflow

## Security and Ethics

- Never commit secrets (`.env`, tokens, private keys)
- This project is for educational purposes only
