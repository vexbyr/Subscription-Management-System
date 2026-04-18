CREATE TABLE IF NOT EXISTS billings (
    id BIGSERIAL PRIMARY KEY,
    subscription_id BIGINT NOT NULL REFERENCES subscriptions(id),
    amount DECIMAL NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending',
    billed_at TIMESTAMPTZ NOT NULL,
    paid_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_billings_subscription_id ON billings(subscription_id);