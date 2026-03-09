# Deployment Guide

## Docker Deployment

### Build and Run with Docker Compose

```bash
# Build and start all services
make docker-up

# View logs
make docker-logs

# Stop services
make docker-down
```

### Manual Docker Build

```bash
# Build image
docker build -t go-boilerplate:latest .

# Run container
docker run -p 8080:8080 --env-file .env go-boilerplate:latest
```

## Production Checklist

- [ ] Set `APP_ENV=production` in environment
- [ ] Use strong database passwords
- [ ] Configure proper CORS origins
- [ ] Enable HTTPS/TLS
- [ ] Set up monitoring and alerting
- [ ] Configure log aggregation
- [ ] Set appropriate rate limits
- [ ] Review security headers
- [ ] Set up database backups
- [ ] Configure health checks in load balancer
