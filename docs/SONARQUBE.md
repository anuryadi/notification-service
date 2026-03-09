# SonarQube Integration Guide

## Overview

SonarQube provides continuous code quality inspection and security analysis for your Go application.

## Local Setup

### 1. Start SonarQube Server

Using Docker Compose:

```bash
# Start SonarQube and PostgreSQL
docker-compose -f docker-compose.sonar.yml up -d

# Wait for SonarQube to start (takes ~2 minutes)
# Access: http://localhost:9000
# Default credentials: admin/admin
```

### 2. Configure SonarQube

1. Login to http://localhost:9000 (admin/admin)
2. Change default password when prompted
3. Create a new project:
   - Project key: `go-boilerplate`
   - Display name: `Go Boilerplate`
4. Generate a token:
   - Go to My Account → Security → Generate Token
   - Save the token securely

### 3. Update Configuration

Edit `sonar-project.properties` if needed:

```properties
sonar.projectKey=go-boilerplate
sonar.projectName=Go Boilerplate - Clean Architecture
sonar.host.url=http://localhost:9000
sonar.login=<your-token>
```

### 4. Install SonarQube Scanner

**macOS:**
```bash
brew install sonar-scanner
```

**Linux:**
```bash
# Download from https://docs.sonarqube.org/latest/analysis/scan/sonarscanner/
wget https://binaries.sonarsource.com/Distribution/sonar-scanner-cli/sonar-scanner-cli-4.8.0.2856-linux.zip
unzip sonar-scanner-cli-4.8.0.2856-linux.zip
sudo mv sonar-scanner-4.8.0.2856-linux /opt/sonar-scanner
sudo ln -s /opt/sonar-scanner/bin/sonar-scanner /usr/local/bin/sonar-scanner
```

**Windows:**
Download from [SonarQube website](https://docs.sonarqube.org/latest/analysis/scan/sonarscanner/)

### 5. Run Analysis

```bash
# Run SonarQube scan
make sonar

# Or manually
chmod +x scripts/sonar-scan.sh
./scripts/sonar-scan.sh
```

## CI/CD Integration

### GitHub Actions

The project includes a GitHub Actions workflow for automatic SonarQube analysis.

**Setup:**

1. Add secrets to your GitHub repository:
   - `SONAR_TOKEN`: Your SonarQube token
   - `SONAR_HOST_URL`: Your SonarQube server URL (e.g., http://localhost:9000)

2. The workflow runs automatically on:
   - Push to main/develop branches
   - Pull requests

**Workflow file:** `.github/workflows/sonarqube.yml`

## What SonarQube Analyzes

### Code Quality
- **Bugs**: Potential runtime errors
- **Code Smells**: Maintainability issues
- **Vulnerabilities**: Security issues
- **Security Hotspots**: Security-sensitive code
- **Duplications**: Duplicated code blocks

### Metrics
- **Coverage**: Test coverage percentage
- **Complexity**: Cyclomatic complexity
- **Lines of Code**: Total lines of code
- **Technical Debt**: Estimated time to fix issues

### Go-Specific Rules
- Error handling
- Unused variables
- Inefficient code
- Security vulnerabilities
- Best practices violations

## Quality Gates

Default quality gate conditions:
- Coverage > 80%
- Duplicated Lines < 3%
- Maintainability Rating = A
- Reliability Rating = A
- Security Rating = A

## Configuration

### sonar-project.properties

```properties
# Project identification
sonar.projectKey=go-boilerplate
sonar.projectName=Go Boilerplate
sonar.projectVersion=1.0.0

# Source code
sonar.sources=.
sonar.exclusions=**/*_test.go,**/vendor/**,**/mocks/**

# Tests
sonar.tests=.
sonar.test.inclusions=**/*_test.go

# Coverage
sonar.go.coverage.reportPaths=coverage.out

# Linting
sonar.go.golangci-lint.reportPaths=golangci-lint-report.xml
```

### Exclusions

Files excluded from analysis:
- Test files (`*_test.go`)
- Vendor dependencies
- Generated mocks
- Documentation
- Scripts

## Reports

SonarQube generates several reports:

1. **Coverage Report**: `coverage.out`
2. **Test Report**: `test-report.json`
3. **Lint Report**: `golangci-lint-report.xml`

## Viewing Results

### Web Dashboard

Access SonarQube dashboard:
```
http://localhost:9000/dashboard?id=go-boilerplate
```

### Key Metrics

- **Reliability**: Bugs and reliability rating
- **Security**: Vulnerabilities and security rating
- **Maintainability**: Code smells and technical debt
- **Coverage**: Test coverage percentage
- **Duplications**: Duplicated code percentage

## Best Practices

### 1. Run Before Commit

```bash
make sonar
```

### 2. Fix Critical Issues First

Priority order:
1. Bugs
2. Vulnerabilities
3. Security Hotspots
4. Code Smells

### 3. Maintain Quality Gates

Ensure all quality gates pass before merging:
- Coverage ≥ 80%
- No critical bugs
- No vulnerabilities
- Technical debt < 5%

### 4. Regular Scans

- Run locally before pushing
- Automatic scan on CI/CD
- Weekly full project scan

## Troubleshooting

### SonarQube Not Starting

```bash
# Check logs
docker-compose -f docker-compose.sonar.yml logs sonarqube

# Restart
docker-compose -f docker-compose.sonar.yml restart
```

### Scanner Fails

```bash
# Check scanner version
sonar-scanner --version

# Update scanner
brew upgrade sonar-scanner  # macOS
```

### Coverage Not Showing

Ensure coverage file exists:
```bash
go test -coverprofile=coverage.out ./...
ls -la coverage.out
```

### Authentication Error

Check token in `sonar-project.properties` or environment:
```bash
export SONAR_TOKEN=your-token
```

## Integration with IDEs

### VS Code

Install SonarLint extension:
1. Open Extensions (Cmd+Shift+X)
2. Search "SonarLint"
3. Install and configure

### IntelliJ IDEA / GoLand

1. Install SonarLint plugin
2. Configure connection to SonarQube server
3. Bind project to SonarQube project

## Advanced Configuration

### Custom Quality Profile

1. Go to Quality Profiles
2. Create new profile for Go
3. Activate/deactivate rules
4. Set as default

### Custom Quality Gate

1. Go to Quality Gates
2. Create new gate
3. Add conditions
4. Assign to project

### Webhooks

Configure webhooks for notifications:
1. Go to Project Settings → Webhooks
2. Add webhook URL
3. Configure events

## Resources

- [SonarQube Documentation](https://docs.sonarqube.org/)
- [SonarQube for Go](https://docs.sonarqube.org/latest/analysis/languages/go/)
- [Quality Gates](https://docs.sonarqube.org/latest/user-guide/quality-gates/)
- [SonarLint](https://www.sonarlint.org/)

## Stopping SonarQube

```bash
# Stop SonarQube
docker-compose -f docker-compose.sonar.yml down

# Stop and remove volumes
docker-compose -f docker-compose.sonar.yml down -v
```
