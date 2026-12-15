-- name: PublicKeys :many
-- Kunci publik JWT yang masih berlaku (view tanpa privateKey).
SELECT kid, public_jwk, alg FROM auth.v_jwks;
