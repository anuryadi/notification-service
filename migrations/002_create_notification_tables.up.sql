-- Create custom types for notification service
CREATE TYPE notification_channel AS ENUM ('email', 'sms', 'push', 'whatsapp');
CREATE TYPE message_priority AS ENUM ('low', 'normal', 'high', 'urgent');
CREATE TYPE delivery_status AS ENUM (
    'pending', 'queued', 'processing', 'sent', 
    'delivered', 'failed', 'expired', 'cancelled'
);

-- Recipients table for notification targets
CREATE TABLE IF NOT EXISTS recipients (
    id SERIAL PRIMARY KEY,
    external_id VARCHAR(255) UNIQUE NOT NULL,
    email VARCHAR(255),
    phone VARCHAR(50),
    push_token VARCHAR(500),
    whatsapp_number VARCHAR(50),
    locale VARCHAR(10) DEFAULT 'en',
    timezone VARCHAR(50) DEFAULT 'UTC',
    preferences JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Templates table for message templates
CREATE TABLE IF NOT EXISTS templates (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    channel notification_channel NOT NULL,
    version INTEGER NOT NULL DEFAULT 1,
    is_active BOOLEAN NOT NULL DEFAULT true,
    subject_template TEXT,
    body_template TEXT NOT NULL,
    variables JSONB NOT NULL DEFAULT '[]',
    locales JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    UNIQUE(name, version)
);

-- Messages table (partitioned by created_at for performance)
CREATE TABLE IF NOT EXISTS messages (
    id SERIAL PRIMARY KEY,
    external_id VARCHAR(255) UNIQUE NOT NULL,
    channel notification_channel NOT NULL,
    recipient_id INTEGER NOT NULL REFERENCES recipients(id),
    template_id INTEGER NOT NULL REFERENCES templates(id),
    priority message_priority NOT NULL DEFAULT 'normal',
    status delivery_status NOT NULL DEFAULT 'pending',
    provider_id VARCHAR(100),
    provider_message_id VARCHAR(255),
    variables JSONB NOT NULL DEFAULT '{}',
    scheduled_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
) PARTITION BY RANGE (created_at);

-- Delivery attempts table (partitioned by attempted_at for performance)
CREATE TABLE IF NOT EXISTS delivery_attempts (
    id SERIAL PRIMARY KEY,
    message_id INTEGER NOT NULL,
    provider_id VARCHAR(100) NOT NULL,
    attempt_number INTEGER NOT NULL,
    status delivery_status NOT NULL,
    provider_response JSONB,
    error_message TEXT,
    attempted_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    delivered_at TIMESTAMP
) PARTITION BY RANGE (attempted_at);

-- Create partitions for current and next month (messages)
CREATE TABLE messages_default PARTITION OF messages DEFAULT;

-- Create partitions for current and next month (delivery_attempts)  
CREATE TABLE delivery_attempts_default PARTITION OF delivery_attempts DEFAULT;

-- Indexes for recipients
CREATE INDEX idx_recipients_external_id ON recipients(external_id);
CREATE INDEX idx_recipients_email ON recipients(email) WHERE email IS NOT NULL;
CREATE INDEX idx_recipients_phone ON recipients(phone) WHERE phone IS NOT NULL;

-- Indexes for templates
CREATE INDEX idx_templates_active ON templates(name, is_active) WHERE is_active = true;
CREATE INDEX idx_templates_channel ON templates(channel);
CREATE INDEX idx_templates_name_channel ON templates(name, channel);

-- Indexes for messages
CREATE INDEX idx_messages_status ON messages(status);
CREATE INDEX idx_messages_scheduled ON messages(scheduled_at) WHERE status IN ('pending', 'queued');
CREATE INDEX idx_messages_recipient ON messages(recipient_id);
CREATE INDEX idx_messages_external_id ON messages(external_id);
CREATE INDEX idx_messages_channel_status ON messages(channel, status);
CREATE INDEX idx_messages_priority_created ON messages(priority, created_at) WHERE status IN ('pending', 'queued');

-- Indexes for delivery_attempts
CREATE INDEX idx_delivery_attempts_message ON delivery_attempts(message_id);
CREATE INDEX idx_delivery_attempts_status ON delivery_attempts(status);
CREATE INDEX idx_delivery_attempts_attempted ON delivery_attempts(attempted_at);
CREATE INDEX idx_delivery_attempts_provider ON delivery_attempts(provider_id, attempted_at);

-- Add foreign key constraint for delivery_attempts (cannot be added in partition definition)
-- Note: This will be added after partition creation in a separate statement

-- Function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Triggers for updated_at
CREATE TRIGGER update_recipients_updated_at 
    BEFORE UPDATE ON recipients 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_templates_updated_at 
    BEFORE UPDATE ON templates 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_messages_updated_at 
    BEFORE UPDATE ON messages 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Add constraints
ALTER TABLE messages ADD CONSTRAINT chk_messages_expires_after_scheduled 
    CHECK (expires_at IS NULL OR expires_at > scheduled_at);

ALTER TABLE delivery_attempts ADD CONSTRAINT chk_delivery_attempts_positive_attempt 
    CHECK (attempt_number > 0);

ALTER TABLE delivery_attempts ADD CONSTRAINT chk_delivery_attempts_delivered_when_success 
    CHECK (
        (status = 'delivered' AND delivered_at IS NOT NULL) OR 
        (status != 'delivered')
    );