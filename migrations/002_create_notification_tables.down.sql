-- Drop triggers
DROP TRIGGER IF EXISTS update_recipients_updated_at ON recipients;
DROP TRIGGER IF EXISTS update_templates_updated_at ON templates;
DROP TRIGGER IF EXISTS update_messages_updated_at ON messages;

-- Drop function
DROP FUNCTION IF EXISTS update_updated_at_column();

-- Drop tables (partitioned tables will automatically drop their partitions)
DROP TABLE IF EXISTS delivery_attempts;
DROP TABLE IF EXISTS messages;
DROP TABLE IF EXISTS templates;
DROP TABLE IF EXISTS recipients;

-- Drop custom types
DROP TYPE IF EXISTS delivery_status;
DROP TYPE IF EXISTS message_priority;
DROP TYPE IF EXISTS notification_channel;