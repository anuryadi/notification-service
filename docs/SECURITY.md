# Security Best Practices

## Authentication & Authorization

### JWT Tokens
- ✅ Use strong secret keys (min 32 characters)
- ✅ Set appropriate expiration times
- ✅ Implement refresh tokens for long sessions
- ✅ Store tokens securely on client (httpOnly cookies)
- ✅ Validate tokens on every protected request
- ⚠️ Never log JWT tokens
- ⚠️ Rotate secrets periodically

### Password Security
- ✅ Use bcrypt with cost factor 12+
- ✅ Enforce strong password policies
- ✅ Implement password reset with OTP
- ✅ Rate limit login attempts
- ⚠️ Never store plain text passwords
- ⚠️ Never log passwords

## Data Protection

### Encryption
- ✅ Use AES-256 for sensitive data
- ✅ Encrypt data at rest
- ✅ Use HTTPS/TLS in production
- ✅ Rotate encryption keys periodically

### Sensitive Data
- ⚠️ Never log sensitive data (passwords, tokens, credit cards)
- ⚠️ Mask sensitive data in logs
- ⚠️ Use environment variables for secrets
- ⚠️ Never commit secrets to git

## API Security

### Rate Limiting
```go
// Already implemented
RATE_LIMIT_RPS=100
RATE_LIMIT_BURST=200
```

### Input Validation
- ✅ Validate all user inputs
- ✅ Use custom validators
- ✅ Sanitize inputs
- ✅ Validate file uploads

### CORS
```go
// Configure allowed origins
CORS_ALLOWED_ORIGINS=https://yourdomain.com
```

### Security Headers
- ✅ X-XSS-Protection
- ✅ X-Content-Type-Options
- ✅ X-Frame-Options
- ✅ HSTS
- ✅ Content-Security-Policy

## Database Security

### SQL Injection Prevention
- ✅ Use parameterized queries (SQLX)
- ✅ Never concatenate SQL strings
- ✅ Validate inputs

### Connection Security
- ✅ Use connection pooling
- ✅ Set connection limits
- ✅ Use SSL/TLS for connections
- ✅ Rotate database credentials

## File Upload Security

### Validation
```go
// File size limit
MAX_UPLOAD_SIZE=10485760

// Validate MIME types
AllowedTypes: []string{"image/jpeg", "image/png"}

// Validate extensions
AllowedExts: []string{"jpg", "png"}
```

### Storage
- ✅ Generate unique filenames
- ✅ Store outside web root
- ✅ Scan for malware
- ⚠️ Never execute uploaded files

## Environment Variables

### Required in Production
```bash
# Strong secrets
JWT_SECRET=<min-32-chars-random-string>
ENCRYPTION_KEY=<32-byte-random-key>

# Database
DB_PASSWORD=<strong-password>

# Email
EMAIL_PASSWORD=<app-specific-password>

# Redis
REDIS_PASSWORD=<strong-password>
```

### Generate Secrets
```bash
# Generate random secret
openssl rand -base64 32

# Generate encryption key
openssl rand -hex 32
```

## Monitoring & Logging

### What to Log
- ✅ Authentication attempts
- ✅ Authorization failures
- ✅ API errors
- ✅ Suspicious activities

### What NOT to Log
- ⚠️ Passwords
- ⚠️ JWT tokens
- ⚠️ Credit card numbers
- ⚠️ Personal identifiable information (PII)
- ⚠️ Encryption keys

## Production Checklist

### Before Deployment
- [ ] Change all default passwords
- [ ] Use strong JWT secret
- [ ] Enable HTTPS/TLS
- [ ] Configure CORS properly
- [ ] Set appropriate rate limits
- [ ] Enable security headers
- [ ] Review environment variables
- [ ] Disable debug mode
- [ ] Disable Swagger in production
- [ ] Set up monitoring
- [ ] Configure backups
- [ ] Review error messages (no sensitive info)

### Regular Maintenance
- [ ] Update dependencies
- [ ] Rotate secrets
- [ ] Review access logs
- [ ] Audit user permissions
- [ ] Test backup restoration
- [ ] Security scanning
- [ ] Penetration testing

## Common Vulnerabilities

### SQL Injection
**Prevention**: Use parameterized queries
```go
// ✅ Good
db.QueryContext(ctx, "SELECT * FROM users WHERE id = $1", userID)

// ❌ Bad
db.QueryContext(ctx, fmt.Sprintf("SELECT * FROM users WHERE id = %d", userID))
```

### XSS (Cross-Site Scripting)
**Prevention**: Sanitize outputs, use Content-Security-Policy

### CSRF (Cross-Site Request Forgery)
**Prevention**: Use CSRF tokens, SameSite cookies

### Brute Force
**Prevention**: Rate limiting, account lockout

### Session Hijacking
**Prevention**: HTTPS, secure cookies, token rotation

## Incident Response

### If Compromised
1. Rotate all secrets immediately
2. Invalidate all active sessions
3. Review access logs
4. Notify affected users
5. Patch vulnerabilities
6. Document incident
7. Improve security measures

## Security Tools

### Recommended
- **gosec** - Go security checker
- **nancy** - Dependency vulnerability scanner
- **trivy** - Container security scanner
- **OWASP ZAP** - Web app security testing

### Run Security Scan
```bash
# Install gosec
go install github.com/securego/gosec/v2/cmd/gosec@latest

# Run scan
gosec ./...
```

## Resources

- [OWASP Top 10](https://owasp.org/www-project-top-ten/)
- [Go Security Best Practices](https://github.com/OWASP/Go-SCP)
- [CWE Top 25](https://cwe.mitre.org/top25/)
