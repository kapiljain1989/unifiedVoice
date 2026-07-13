# Contributing to UnifiedVoice

Thank you for your interest in contributing to UnifiedVoice! This document provides guidelines and instructions for contributing.

## Code of Conduct

Be respectful, inclusive, and constructive. We are committed to providing a welcoming and harassment-free experience for everyone.

## How to Contribute

### Reporting Issues

- Search existing issues before creating a new one
- Use a clear, descriptive title
- Include steps to reproduce bugs, expected behavior, and actual behavior
- Include relevant logs, screenshots, or error messages

### Submitting Changes

1. **Fork** the repository and create a feature branch from `main`:
   ```bash
   git checkout -b feature/your-feature-name
   ```

2. **Set up** your development environment:
   ```bash
   make setup    # Generate JWT keys, start Docker Compose, run migrations
   cd web && npm install
   ```

3. **Make your changes** following the conventions below.

4. **Test** your changes:
   ```bash
   make test         # Unit tests
   make lint         # Linting
   make e2e-test     # E2E tests (requires services running)
   ```

5. **Commit** with a clear message describing the change and its motivation.

6. **Open a Pull Request** against `main` with:
   - A clear title and description of what changed and why
   - Reference to any related issues
   - Confirmation that tests pass

## Development Guidelines

### Go Services

- Follow the existing service layout: `cmd/server/main.go`, `internal/{domain,handler,service,repository,consumer}/`
- Use shared packages from `pkg/` (config, database, kafka, auth, errors, httputil, etc.)
- Wrap errors with context: `apperrors.Wrap(err, "context")`
- Use structured logging: `observability.Logger().Named("component")`
- Include `tenant_id` in WHERE clauses for all tenant-scoped queries
- Never store secrets in code — use environment variables and config files

### Frontend (Next.js)

- Components go in `web/src/components/`
- API hooks use TanStack Query wrappers in `web/src/hooks/`
- State management via Zustand stores in `web/src/stores/`
- UI built with shadcn/ui components and Tailwind CSS

### Database

- Each service owns its database — no cross-service queries
- Migrations use golang-migrate format in `migrations/<service>/`
- Use ULID primary keys, TIMESTAMPTZ for timestamps, JSONB for nested data

### Protobuf

- Definitions in `proto/` with package `unifiedvoice.<service>.v1`
- Regenerate with `make proto` after changes

## Pull Request Process

1. Ensure all tests pass and linting is clean
2. Update documentation if your change affects public APIs or configuration
3. Add database migrations if your change modifies schema
4. PRs require at least one approving review before merge
5. Squash-merge is preferred for feature branches

## License

By contributing to UnifiedVoice, you agree that your contributions will be licensed under the [Apache License 2.0](LICENSE).
