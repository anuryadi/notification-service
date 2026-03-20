# Notification Service Design Document

## Overview

The Notification Service is a high-throughput, multi-channel messaging platform designed for enterprise-scale reliability and operational excellence. The system processes notifications through email, SMS, push notifications, and WhatsApp channels with comprehensive delivery guarantees, provider failover, and real-time tracking.

### Key Design Principles

- **Reliability First**: Circuit breakers, retry mechanisms, and provider failover ensure message delivery
- **Performance at Scale**: Async processing, intelligent caching, and rate limiting support 10,000+ messages/minute
- **Operational Excellence**: Comprehensive monitoring, structured logging, and automated recovery mechanisms
- **Security by Design**: End-to-end encryption, PII protection, and role-based access control
- **Provider Agnostic**: Clean abstractions enable easy integration of new notification providers

### System Capabilities

- Multi-channel delivery with automatic provider failover
- Template management with localization and versioning
- Real-time delivery tracking and analytics
- Intelligent rate limiting and priority queuing
- Comprehensive security and compliance controls
- Production-ready monitoring and alerting

## Architecture

### High-Level Architecture

```mermaid
graph TB
    subgraph "Client Layer"
        API[REST API Gateway]
        WH[Webhook Handler]
    end
    
    subgraph "Application Layer"
        NS[Notification Service]
        TE[Template Engine]
        RL[Rate Limiter]
        CB[Circuit Breaker]
    end
    
    subgraph "Processing Layer"
        MQ[Message Queue]
        DLQ[Dead Letter Queue]
        PQ[Priority Queue]
    end
    
    subgraph "Integration Layer"
        PG[Provider Gateway]
        EP[Email Provider]
        SP[SMS Provider]
        PP[Push Provider]
        WP[WhatsApp Provider]
    end
    
    subgraph "Data Layer"
        PDB[(Primary DB)]
        RDB[(Redis Cache)]
        MDB[(Metrics DB)]
    end
    
    subgraph "Monitoring Layer"
        LOG[Structured Logging]
        MET[Metrics Collection]
        ALT[Alerting System]
    end
    
    API --> NS
    WH --> NS
    NS --> TE
    NS --> RL
    NS --> MQ
    MQ --> PG
    PG --> CB
    CB --> EP
    CB --> SP
    CB --> PP
    CB --> WP
    NS --> PDB
    NS --> RDB
    PG --> MDB
    NS --> LOG
    NS --> MET
    MET --> ALT
```

### Service Boundaries and Responsibilities

**Notification Service Core**
- Request validation and authentication
- Message routing and orchestration
- Delivery status coordination
- API endpoint management

**Template Engine**
- Template rendering and personalization
- Version management and rollback
- Localization and fallback handling
- Template validation and caching

**Provider Gateway**
- Provider abstraction and routing
- Failover logic and health monitoring
- Response handling and status mapping
- Provider-specific configuration management

**Message Queue System**
- Async message processing
- Priority-based routing
- Retry logic with exponential backoff
- Dead letter queue management

**Rate Limiter**
- Per-user and per-provider rate limiting
- Sliding window algorithm implementation
- Traffic shaping and burst handling
- Quota management and enforcement

## Components and Interfaces

### Core Service Interfaces

```typescript
interface NotificationService {
  sendNotification(request: NotificationRequest): Promise<NotificationResponse>
  getDeliveryStatus(messageId: string): Promise<DeliveryStatus>
  retryFailedMessage(messageId: string): Promise<RetryResponse>
  getDeliveryMetrics(timeRange: TimeRange): Promise<DeliveryMetrics>
}

interface NotificationRequest {
  messageId: string
  channel: Channel
  recipient: Recipient
  templateId: string
  variables: Record<string, any>
  priority: Priority
  scheduledAt?: Date
  expiresAt?: Date
}

interface NotificationResponse {
  messageId: string
  status: DeliveryStatus
  providerId: string
  estimatedDelivery?: Date
  trackingUrl?: string
}
```

### Template Engine Interface

```typescript
interface TemplateEngine {
  renderTemplate(templateId: string, variables: TemplateVariables, locale: string): Promise<RenderedTemplate>
  validateTemplate(template: Template): ValidationResult
  createTemplate(template: Template): Promise<string>
  updateTemplate(templateId: string, template: Template): Promise<void>
  rollbackTemplate(templateId: string, version: number): Promise<void>
}

interface Template {
  id: string
  name: string
  channel: Channel
  subject?: string
  body: string
  variables: VariableDefinition[]
  locales: LocaleMapping[]
  version: number
}
```

### Provider Gateway Interface

```typescript
interface ProviderGateway {
  sendMessage(message: ProviderMessage): Promise<ProviderResponse>
  getDeliveryStatus(providerMessageId: string): Promise<ProviderDeliveryStatus>
  validateConfiguration(): Promise<boolean>
  getHealthStatus(): HealthStatus
}

interface ProviderMessage {
  recipient: string
  content: MessageContent
  metadata: MessageMetadata
  priority: Priority
}

interface CircuitBreaker {
  execute<T>(operation: () => Promise<T>): Promise<T>
  getState(): CircuitState
  forceOpen(): void
  forceClose(): void
}
```

### Message Queue Interface

```typescript
interface MessageQueue {
  enqueue(message: QueueMessage, priority: Priority): Promise<void>
  dequeue(queueName: string): Promise<QueueMessage | null>
  requeueWithDelay(message: QueueMessage, delaySeconds: number): Promise<void>
  moveToDeadLetter(message: QueueMessage, reason: string): Promise<void>
  getQueueMetrics(queueName: string): Promise<QueueMetrics>
}

interface QueueMessage {
  id: string
  payload: NotificationRequest
  attempts: number
  maxAttempts: number
  createdAt: Date
  scheduledAt: Date
  lastAttemptAt?: Date
}
```

## Data Models

### Core Domain Models

```sql
-- Messages table for tracking all notifications
CREATE TABLE messages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    external_id VARCHAR(255) UNIQUE NOT NULL,
    channel notification_channel NOT NULL,
    recipient_id UUID NOT NULL,
    template_id UUID NOT NULL,
    priority message_priority NOT NULL DEFAULT 'normal',
    status delivery_status NOT NULL DEFAULT 'pending',
    provider_id VARCHAR(100),
    provider_message_id VARCHAR(255),
    scheduled_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    expires_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    
    INDEX idx_messages_status (status),
    INDEX idx_messages_scheduled (scheduled_at),
    INDEX idx_messages_recipient (recipient_id),
    INDEX idx_messages_external_id (external_id)
);

-- Templates for message content management
CREATE TABLE templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    channel notification_channel NOT NULL,
    version INTEGER NOT NULL DEFAULT 1,
    is_active BOOLEAN NOT NULL DEFAULT true,
    subject_template TEXT,
    body_template TEXT NOT NULL,
    variables JSONB NOT NULL DEFAULT '[]',
    locales JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    
    UNIQUE(name, version),
    INDEX idx_templates_active (name, is_active),
    INDEX idx_templates_channel (channel)
);

-- Delivery attempts and tracking
CREATE TABLE delivery_attempts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    message_id UUID NOT NULL REFERENCES messages(id),
    provider_id VARCHAR(100) NOT NULL,
    attempt_number INTEGER NOT NULL,
    status delivery_status NOT NULL,
    provider_response JSONB,
    error_message TEXT,
    attempted_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    delivered_at TIMESTAMP WITH TIME ZONE,
    
    INDEX idx_delivery_attempts_message (message_id),
    INDEX idx_delivery_attempts_status (status),
    INDEX idx_delivery_attempts_attempted (attempted_at)
);

-- Recipients and preferences
CREATE TABLE recipients (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    external_id VARCHAR(255) UNIQUE NOT NULL,
    email VARCHAR(255),
    phone VARCHAR(50),
    push_token VARCHAR(500),
    whatsapp_number VARCHAR(50),
    locale VARCHAR(10) DEFAULT 'en',
    timezone VARCHAR(50) DEFAULT 'UTC',
    preferences JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    
    INDEX idx_recipients_external_id (external_id),
    INDEX idx_recipients_email (email),
    INDEX idx_recipients_phone (phone)
);
```

### Enums and Types

```sql
CREATE TYPE notification_channel AS ENUM ('email', 'sms', 'push', 'whatsapp');
CREATE TYPE message_priority AS ENUM ('low', 'normal', 'high', 'urgent');
CREATE TYPE delivery_status AS ENUM (
    'pending', 'queued', 'processing', 'sent', 
    'delivered', 'failed', 'expired', 'cancelled'
);
```

### Caching Strategy

**Redis Data Structures:**

```typescript
// Template caching (TTL: 1 hour)
template:{templateId}:{version} -> RenderedTemplate

// Rate limiting (TTL: 1 hour sliding window)
rate_limit:user:{userId}:{window} -> counter
rate_limit:provider:{providerId}:{window} -> counter

// Circuit breaker state (TTL: 5 minutes)
circuit_breaker:{providerId} -> CircuitState

// Delivery status cache (TTL: 24 hours)
delivery_status:{messageId} -> DeliveryStatus

// Provider health cache (TTL: 30 seconds)
provider_health:{providerId} -> HealthStatus
```

### Database Partitioning Strategy

```sql
-- Partition messages table by created_at for performance
CREATE TABLE messages_2024_01 PARTITION OF messages
FOR VALUES FROM ('2024-01-01') TO ('2024-02-01');

-- Partition delivery_attempts by attempted_at
CREATE TABLE delivery_attempts_2024_01 PARTITION OF delivery_attempts
FOR VALUES FROM ('2024-01-01') TO ('2024-02-01');
```
## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system-essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

After analyzing the acceptance criteria, I identified several properties that can be combined for more comprehensive testing:

**Property Reflection:**
- Properties 1.1 (routing) and 2.3 (template selection) both test routing logic and can be combined into a comprehensive routing property
- Properties 1.5 (DLQ after 3 attempts) and 3.2 (exponential backoff) both test retry behavior and can be combined
- Properties 4.1 and 5.4 both test rate limiting and can be combined into a comprehensive rate limiting property
- Properties 3.1 (delivery tracking) and 3.4 (status updates) both test tracking behavior and can be combined

### Property 1: Message Routing and Template Selection

*For any* notification request with a valid channel type and user locale, the system should route the message to the correct provider gateway and select the appropriate template based on channel and locale preferences.

**Validates: Requirements 1.1, 2.3**

### Property 2: Provider Failover Within Time Limits

*For any* provider failure scenario, the system should automatically failover to a secondary provider within 5 seconds and successfully deliver the message.

**Validates: Requirements 1.2**

### Property 3: Retry Logic with Dead Letter Queue

*For any* message that fails delivery, the system should retry with exponential backoff intervals (1s, 2s, 4s, 8s, 16s) and move to dead letter queue after exactly 3 failed attempts.

**Validates: Requirements 1.5, 3.2**

### Property 4: Template Rendering and Fallback

*For any* valid template and variable combination, the template engine should render correctly, and for any invalid template, it should use the fallback template and log the error.

**Validates: Requirements 2.1, 2.4**

### Property 5: Template Version Management

*For any* template update operation, the system should maintain version history and support rollback to any previous version while preserving template functionality.

**Validates: Requirements 2.2**

### Property 6: Template Validation

*For any* template syntax input, the validation system should correctly identify valid and invalid templates before activation to prevent runtime errors.

**Validates: Requirements 2.5**

### Property 7: Comprehensive Delivery Tracking

*For any* message sent through the system, all delivery events should be recorded with timestamps and provider responses, and status should be updated when delivery confirmations are received.

**Validates: Requirements 3.1, 3.4**

### Property 8: Real-time Status Reporting

*For any* message in the system, delivery status should be available in real-time through both webhook callbacks and API endpoints.

**Validates: Requirements 3.3**

### Property 9: Delivery Metrics and Reporting

*For any* set of delivery data, the system should generate accurate daily reports with success rates per channel and provider.

**Validates: Requirements 3.5**

### Property 10: Comprehensive Rate Limiting

*For any* user or API key, the system should enforce both per-user message limits (100/hour), per-provider API limits, and API request limits (1000/hour) using sliding window algorithms.

**Validates: Requirements 4.1, 4.5, 5.4**

### Property 11: Priority-Based Message Processing

*For any* system load condition exceeding 80% capacity, messages should be processed in priority order (urgent > high > normal > low).

**Validates: Requirements 4.2**

### Property 12: Caching Behavior

*For any* frequently accessed template or user preference, the system should cache the data and reduce database queries for subsequent access.

**Validates: Requirements 4.4**

### Property 13: Authentication and Authorization

*For any* API request, the system should properly authenticate JWT tokens and enforce role-based access control.

**Validates: Requirements 5.1**

### Property 14: Data Encryption

*For any* PII data stored in the system, it should be encrypted at rest using AES-256 encryption.

**Validates: Requirements 5.2**

### Property 15: PII Masking in Logs

*For any* message containing PII, sensitive data should be masked in all logs and audit trails.

**Validates: Requirements 5.3**

### Property 16: Data Retention and Purging

*For any* message log older than 90 days, it should be automatically purged from the system for compliance.

**Validates: Requirements 5.5**

### Property 17: Structured Logging with Correlation

*For any* system operation, structured logs should be emitted with correlation IDs for distributed tracing.

**Validates: Requirements 6.2**

### Property 18: Error Rate Alerting

*For any* 5-minute window where error rates exceed 5%, alerts should be triggered to the on-call team.

**Validates: Requirements 6.3**

### Property 19: Metrics Collection

*For any* system operation, Prometheus metrics should be collected for queue depth, processing latency, and delivery rates.

**Validates: Requirements 6.4**

### Property 20: Circuit Breaker Behavior

*For any* provider experiencing failures, the circuit breaker should automatically disable the provider and re-enable it after successful health checks.

**Validates: Requirements 6.5**

## Error Handling

### Error Classification and Response Strategy

**Transient Errors (Retry with Exponential Backoff)**
- Network timeouts and connection failures
- Provider rate limiting (429 responses)
- Temporary service unavailability (503 responses)
- Database connection timeouts

**Permanent Errors (Immediate Failure)**
- Invalid recipient addresses (400 responses)
- Authentication failures (401/403 responses)
- Malformed message content (400 responses)
- Expired or cancelled messages

**Provider-Specific Error Handling**

```typescript
interface ErrorHandler {
  classifyError(error: ProviderError): ErrorClassification
  shouldRetry(error: ProviderError, attemptCount: number): boolean
  calculateBackoffDelay(attemptCount: number): number
  handlePermanentFailure(message: QueueMessage, error: ProviderError): void
}

class ExponentialBackoffStrategy {
  calculateDelay(attempt: number): number {
    // 1s, 2s, 4s, 8s, 16s
    return Math.min(Math.pow(2, attempt - 1) * 1000, 16000)
  }
}
```

### Circuit Breaker Implementation

```typescript
class CircuitBreaker {
  private state: CircuitState = CircuitState.CLOSED
  private failureCount = 0
  private lastFailureTime?: Date
  private successCount = 0
  
  async execute<T>(operation: () => Promise<T>): Promise<T> {
    if (this.state === CircuitState.OPEN) {
      if (this.shouldAttemptReset()) {
        this.state = CircuitState.HALF_OPEN
      } else {
        throw new CircuitOpenError()
      }
    }
    
    try {
      const result = await operation()
      this.onSuccess()
      return result
    } catch (error) {
      this.onFailure()
      throw error
    }
  }
  
  private shouldAttemptReset(): boolean {
    return this.lastFailureTime && 
           Date.now() - this.lastFailureTime.getTime() > this.resetTimeout
  }
}
```

### Dead Letter Queue Processing

```typescript
interface DeadLetterProcessor {
  processFailedMessage(message: QueueMessage): Promise<void>
  scheduleManualReview(message: QueueMessage, reason: string): Promise<void>
  generateFailureReport(timeRange: TimeRange): Promise<FailureReport>
}

// Messages moved to DLQ after 3 failed attempts
// Manual review process for investigating failures
// Automated alerts for DLQ threshold breaches
```

## Testing Strategy

### Dual Testing Approach

The notification service requires both unit testing and property-based testing for comprehensive coverage:

**Unit Tests** focus on:
- Specific provider integration examples
- Edge cases like empty templates or invalid recipients
- Error conditions and boundary cases
- Integration points between components
- Configuration validation scenarios

**Property-Based Tests** focus on:
- Universal properties that hold across all inputs
- Comprehensive input coverage through randomization
- System behavior under various load conditions
- End-to-end message delivery workflows

### Property-Based Testing Configuration

**Testing Library**: We'll use **fast-check** for TypeScript/Node.js property-based testing

**Test Configuration**:
- Minimum 100 iterations per property test
- Each test tagged with design document property reference
- Comprehensive input generators for realistic test scenarios

**Example Property Test Structure**:

```typescript
import fc from 'fast-check'

describe('Notification Service Properties', () => {
  test('Property 1: Message Routing and Template Selection', async () => {
    // Feature: notification-service, Property 1: Message routing and template selection
    await fc.assert(fc.asyncProperty(
      fc.record({
        channel: fc.constantFrom('email', 'sms', 'push', 'whatsapp'),
        locale: fc.constantFrom('en', 'es', 'fr', 'de'),
        recipientId: fc.uuid(),
        templateId: fc.uuid()
      }),
      async (request) => {
        const result = await notificationService.routeMessage(request)
        
        // Verify correct provider gateway selection
        expect(result.providerGateway).toBe(getExpectedProvider(request.channel))
        
        // Verify correct template selection
        expect(result.template.locale).toBe(request.locale)
        expect(result.template.channel).toBe(request.channel)
      }
    ), { numRuns: 100 })
  })
  
  test('Property 3: Retry Logic with Dead Letter Queue', async () => {
    // Feature: notification-service, Property 3: Retry logic with dead letter queue
    await fc.assert(fc.asyncProperty(
      fc.record({
        messageId: fc.uuid(),
        failureType: fc.constantFrom('network_timeout', 'provider_error')
      }),
      async (testCase) => {
        // Simulate message failure
        const message = createTestMessage(testCase.messageId)
        
        // Track retry attempts
        const attempts = await simulateFailureAndRetries(message, testCase.failureType)
        
        // Verify exponential backoff intervals
        expect(attempts.intervals).toEqual([1000, 2000, 4000])
        
        // Verify message moved to DLQ after 3 attempts
        const dlqMessage = await deadLetterQueue.getMessage(testCase.messageId)
        expect(dlqMessage).toBeDefined()
        expect(dlqMessage.attemptCount).toBe(3)
      }
    ), { numRuns: 100 })
  })
})
```

### Integration Testing Strategy

**Provider Integration Tests**:
- Mock external provider APIs for consistent testing
- Test failover scenarios with provider simulators
- Validate webhook handling and status updates

**Performance Testing**:
- Load testing with 10,000+ messages per minute
- Stress testing under various failure conditions
- Latency testing for real-time status updates

**Security Testing**:
- Authentication and authorization validation
- PII masking verification in logs
- Encryption validation for data at rest

### Monitoring and Observability Testing

**Health Check Validation**:
- Verify health endpoints return correct status
- Test health check behavior under various system states

**Metrics Validation**:
- Verify Prometheus metrics are collected correctly
- Test alerting thresholds and notification delivery

**Log Structure Validation**:
- Verify structured logging format consistency
- Test correlation ID propagation across services