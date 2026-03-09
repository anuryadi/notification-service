# Monitoring & Observability

## Prometheus Metrics

Aplikasi sudah include Prometheus metrics untuk monitoring.

### Available Metrics

1. **HTTP Request Total**
   - Metric: `http_requests_total`
   - Type: Counter
   - Labels: method, path, status
   - Description: Total number of HTTP requests

2. **HTTP Request Duration**
   - Metric: `http_request_duration_seconds`
   - Type: Histogram
   - Labels: method, path, status
   - Description: HTTP request duration in seconds

### Access Metrics

```bash
curl http://localhost:8080/metrics
```

### Prometheus Configuration

Create `prometheus.yml`:

```yaml
global:
  scrape_interval: 15s

scrape_configs:
  - job_name: 'go-boilerplate'
    static_configs:
      - targets: ['localhost:8080']
```

Run Prometheus:

```bash
docker run -d \
  -p 9090:9090 \
  -v $(pwd)/prometheus.yml:/etc/prometheus/prometheus.yml \
  prom/prometheus
```

Access Prometheus UI: http://localhost:9090

## Grafana Dashboard

### Setup Grafana

```bash
docker run -d \
  -p 3000:3000 \
  grafana/grafana
```

Access Grafana: http://localhost:3000 (admin/admin)

### Add Prometheus Data Source

1. Go to Configuration → Data Sources
2. Add Prometheus
3. URL: http://localhost:9090
4. Save & Test

### Example Queries

**Request Rate:**
```promql
rate(http_requests_total[5m])
```

**Error Rate:**
```promql
rate(http_requests_total{status=~"5.."}[5m])
```

**Average Response Time:**
```promql
rate(http_request_duration_seconds_sum[5m]) / rate(http_request_duration_seconds_count[5m])
```

**95th Percentile Response Time:**
```promql
histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))
```

## Health Checks

### Endpoint

```bash
GET /health
```

### Response

```json
{
  "meta": {
    "success": true,
    "message": "Health check",
    "code": 200
  },
  "data": {
    "postgres": "ok",
    "redis": "ok"
  }
}
```

### Kubernetes Liveness/Readiness

```yaml
livenessProbe:
  httpGet:
    path: /health
    port: 8080
  initialDelaySeconds: 30
  periodSeconds: 10

readinessProbe:
  httpGet:
    path: /health
    port: 8080
  initialDelaySeconds: 5
  periodSeconds: 5
```

## Logging

### Structured Logs

All logs are in JSON format with:
- timestamp
- level (debug, info, warn, error)
- message
- request_id
- additional fields

### Example Log

```json
{
  "timestamp": "2024-01-01T10:00:00Z",
  "level": "info",
  "message": "Request completed",
  "request_id": "abc-123",
  "method": "GET",
  "uri": "/api/v1/users",
  "status": 200,
  "latency": 0.05
}
```

### Log Aggregation

For production, use:
- **ELK Stack** (Elasticsearch, Logstash, Kibana)
- **Loki** (Grafana Loki)
- **CloudWatch** (AWS)
- **Stackdriver** (GCP)

## Alerting

### Prometheus Alerting Rules

Create `alerts.yml`:

```yaml
groups:
  - name: api_alerts
    rules:
      - alert: HighErrorRate
        expr: rate(http_requests_total{status=~"5.."}[5m]) > 0.05
        for: 5m
        labels:
          severity: critical
        annotations:
          summary: "High error rate detected"
          
      - alert: HighResponseTime
        expr: histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m])) > 1
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "High response time detected"
```

### Alert Channels

- **Slack**
- **PagerDuty**
- **Email**
- **Webhook**

## Tracing (Optional)

For distributed tracing, consider:

### OpenTelemetry

```go
import "go.opentelemetry.io/otel"

// Add tracing middleware
// Instrument database calls
// Instrument HTTP clients
```

### Jaeger

```bash
docker run -d \
  -p 16686:16686 \
  -p 14268:14268 \
  jaegertracing/all-in-one
```

## Best Practices

1. **Monitor key metrics**: Request rate, error rate, response time
2. **Set up alerts**: For critical issues
3. **Use dashboards**: Visualize metrics in Grafana
4. **Aggregate logs**: Centralized logging
5. **Trace requests**: Distributed tracing for debugging
6. **Health checks**: For load balancers and orchestrators
7. **SLOs/SLIs**: Define service level objectives
