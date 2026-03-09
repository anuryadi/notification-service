# Contributing Guide

## Development Setup

1. Clone repository
2. Copy `.env.example` to `.env`
3. Install dependencies: `go mod download`
4. Run database: `docker-compose up -d postgres redis`
5. Run migrations: `make migrate-up`
6. Run application: `make run`

## Code Style

- Follow Go conventions
- Use `gofmt` for formatting
- Run linters before commit: `make lint`
- Write tests for new features
- Keep functions small and focused

## Commit Messages

Format: `type(scope): message`

Types:
- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation
- `style`: Formatting
- `refactor`: Code restructuring
- `test`: Adding tests
- `chore`: Maintenance

Examples:
```
feat(auth): add JWT refresh token
fix(user): handle duplicate email error
docs(readme): update installation steps
```

## Pull Request Process

1. Create feature branch: `git checkout -b feat/your-feature`
2. Make changes
3. Run tests: `make test`
4. Run linters: `make lint`
5. Commit with conventional format
6. Push and create PR
7. Wait for review

## Testing

- Write unit tests for business logic
- Mock external dependencies
- Aim for >80% coverage
- Test error cases

## Documentation

- Update README if adding features
- Add comments for complex logic
- Update API documentation (Swagger)
- Create guide for major features
