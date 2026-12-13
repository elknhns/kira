-- name: UpsertRate :exec
INSERT INTO market.fx_rates (base, quote, rate_date, rate, source)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (base, quote, rate_date) DO UPDATE SET rate = EXCLUDED.rate, source = EXCLUDED.source;

-- name: RateOnOrBefore :one
SELECT rate, rate_date FROM market.fx_rates
 WHERE base = $1 AND quote = $2 AND rate_date <= $3
 ORDER BY rate_date DESC LIMIT 1;
