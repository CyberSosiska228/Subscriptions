-- name: CreateEntry :one
INSERT INTO subscriptions_entries 
    (service_name, price_in_rub, user_id, subscription_start_date, subscription_end_date) 
VALUES ($1, $2, $3, $4, $5) RETURNING *;

-- name: GetEntryByID :one
SELECT * FROM subscriptions_entries 
WHERE id = $1;

-- name: ReplaceEntry :one
UPDATE subscriptions_entries
SET 
    service_name = $2,
    price_in_rub = $3,
    user_id = $4,
    subscription_start_date = $5,
    subscription_end_date = $6,
    updated_at = now()
WHERE id = $1
    RETURNING *;

-- name: DeleteEntryByID :exec
DELETE FROM subscriptions_entries
WHERE id = $1;

-- name: ListEntries :many
SELECT * FROM subscriptions_entries
WHERE 
    (NOT $1::boolean OR user_id = $2) AND
    (NOT $3::boolean OR service_name = $4)
ORDER BY updated_at DESC
LIMIT $5 OFFSET $6;

-- name: AggreageteSum :one
WITH RECURSIVE months AS (
    SELECT 
        DATE_TRUNC('month', sqlc.arg(date_from)::DATE) AS month_start,
        DATE_TRUNC('month', sqlc.arg(date_to)::DATE) AS month_end
    UNION ALL
    SELECT 
        month_start + INTERVAL '1 month',
        month_end
    FROM months
    WHERE month_start + INTERVAL '1 month' <= month_end
),
monthly_data AS (
    SELECT 
        m.month_start,
        m.month_start + INTERVAL '1 month' - INTERVAL '1 day' AS month_end,
        s.service_name,
        s.price_in_rub,
        s.subscription_start_date,
        s.subscription_end_date,
        s.user_id,
        CASE 
            WHEN sqlc.arg(include_parital)::boolean = true THEN
                s.subscription_start_date <= (m.month_start + INTERVAL '1 month' - INTERVAL '1 day')
                AND (s.subscription_end_date IS NULL OR s.subscription_end_date >= m.month_start)
            ELSE
                s.subscription_start_date <= m.month_start
                AND (s.subscription_end_date IS NULL OR s.subscription_end_date >= (m.month_start + INTERVAL '1 month' - INTERVAL '1 day'))
        END AS is_active
    FROM months m
    CROSS JOIN subscriptions_entries s
    WHERE 
        (sqlc.arg(users_ids)::UUID[] IS NULL OR sqlc.arg(users_ids) = '{}' OR s.user_id = ANY(sqlc.arg(users_ids)))
        AND (sqlc.arg(services_names)::VARCHAR[] IS NULL OR sqlc.arg(services_names) = '{}' OR s.service_name = ANY(sqlc.arg(services_names)))
        AND s.subscription_start_date <= (m.month_start + INTERVAL '1 month' - INTERVAL '1 day')
        AND (s.subscription_end_date IS NULL OR s.subscription_end_date >= m.month_start)
)
SELECT 
    COALESCE(SUM(price_in_rub), 0) AS total_cost
FROM monthly_data
WHERE is_active = true;
