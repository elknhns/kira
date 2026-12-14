-- name: UpsertRate :exec
INSERT INTO market.fx_rates (base, quote, rate_date, rate, source)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (base, quote, rate_date) DO UPDATE SET rate = EXCLUDED.rate, source = EXCLUDED.source;

-- name: RateOnOrBefore :one
SELECT rate, rate_date FROM market.fx_rates
 WHERE base = $1 AND quote = $2 AND rate_date <= $3
 ORDER BY rate_date DESC LIMIT 1;

-- name: LatestRate :one
SELECT rate, rate_date, source FROM market.fx_rates
 WHERE base = $1 AND quote = $2
 ORDER BY rate_date DESC LIMIT 1;

-- name: UpsertPolicyRate :exec
INSERT INTO market.policy_rates (key, effective_date, rate_pct, source_url)
VALUES ($1, $2, $3, $4)
ON CONFLICT (key, effective_date) DO UPDATE SET rate_pct = EXCLUDED.rate_pct, source_url = EXCLUDED.source_url;

-- name: LatestPolicyRate :one
SELECT effective_date, rate_pct, source_url FROM market.policy_rates
 WHERE key = $1 AND effective_date <= $2
 ORDER BY effective_date DESC LIMIT 1;
