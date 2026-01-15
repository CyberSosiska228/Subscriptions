-- +goose Up
-- +goose StatementBegin

CREATE TABLE IF NOT EXISTS subscriptions_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    service_name VARCHAR(255) NOT NULL,
    price_in_rub INTEGER NOT NULL CHECK(price_in_rub >= 0),
    user_id UUID NOT NULL,
    subscription_start_date DATE NOT NULL,
    subscription_end_date DATE,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS subscription_end_date;

-- +goose StatementEnd
