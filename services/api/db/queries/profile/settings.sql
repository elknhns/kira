-- name: GetSettings :one
SELECT user_id, locale, base_currency, payday_day, expected_income, onboarded_at
  FROM profile.user_settings WHERE user_id = @user_id;

-- name: CompleteOnboarding :exec
-- Langkah terakhir onboarding. Ulang-aman: menimpa pilihan, onboarded_at pertama dipertahankan.
INSERT INTO profile.user_settings (user_id, locale, payday_day, expected_income, onboarded_at)
VALUES (@user_id, @locale, @payday_day, @expected_income, now())
ON CONFLICT (user_id) DO UPDATE SET
  locale = EXCLUDED.locale, payday_day = EXCLUDED.payday_day, expected_income = EXCLUDED.expected_income,
  onboarded_at = coalesce(profile.user_settings.onboarded_at, EXCLUDED.onboarded_at);
