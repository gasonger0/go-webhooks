-- +goose Up
-- Enum fo statuses
CREATE TYPE webhook_status AS ENUM (
    'pending',
    'processing',
    'sent',
    'failed',
    'retrying'
);

-- Create update trigger
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN  
    NEW.updated_at = NOW();
    return NEW;
END;
$$ LANGUAGE plpgsql;

-- Creating table
CREATE TABLE IF NOT EXISTS webhook_events (
    id UUID PRIMARY KEY,
    url TEXT NOT NULL,
    headers JSONB NOT NULL DEFAULT '{}',     -- Store map as JSON
    payload BYTEA NOT NULL,                  -- Store raw JSON as binary data
    max_attempts INT NOT NULL DEFAULT 3,
    timeout BIGINT NOT NULL DEFAULT 5000, -- Store time in miliseconds (int)
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Creating trigger for update updated_at 
CREATE TRIGGER set_updated_at
BEFORE UPDATE ON webhook_events
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

-- Creating index for fast search (useful for Outbox Poller)
CREATE INDEX idx_webhook_events_status ON webhook_events (status);

-- +goose Down
DROP TABLE webhook_events;
