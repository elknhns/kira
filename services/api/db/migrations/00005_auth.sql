-- 00005_auth.sql: akun nyata untuk beta tertutup (PLAN §11, M9).
-- Tabel user/session/account/verification/jwks/passkey milik Better Auth di Next.js;
-- isinya hasil `getMigrations` Better Auth 1.7 (id uuid, schema "auth"). Saat Better Auth
-- di-upgrade, generate ulang dan bandingkan; perubahan masuk sebagai migrasi baru.
-- Go hanya membaca auth.v_jwks (kunci publik), tidak pernah tabel di bawahnya.

-- +goose Up
CREATE SCHEMA auth;

CREATE TABLE auth."user" ("id" uuid default pg_catalog.gen_random_uuid() not null primary key, "name" text not null, "email" text not null unique, "emailVerified" boolean not null, "image" text, "createdAt" timestamptz default CURRENT_TIMESTAMP not null, "updatedAt" timestamptz default CURRENT_TIMESTAMP not null);
CREATE TABLE auth."session" ("id" uuid default pg_catalog.gen_random_uuid() not null primary key, "expiresAt" timestamptz not null, "token" text not null unique, "createdAt" timestamptz default CURRENT_TIMESTAMP not null, "updatedAt" timestamptz not null, "ipAddress" text, "userAgent" text, "userId" uuid not null references auth."user" ("id") on delete cascade);
CREATE TABLE auth."account" ("id" uuid default pg_catalog.gen_random_uuid() not null primary key, "accountId" text not null, "providerId" text not null, "userId" uuid not null references auth."user" ("id") on delete cascade, "accessToken" text, "refreshToken" text, "idToken" text, "accessTokenExpiresAt" timestamptz, "refreshTokenExpiresAt" timestamptz, "scope" text, "password" text, "createdAt" timestamptz default CURRENT_TIMESTAMP not null, "updatedAt" timestamptz not null);
CREATE TABLE auth."verification" ("id" uuid default pg_catalog.gen_random_uuid() not null primary key, "identifier" text not null, "value" text not null, "expiresAt" timestamptz not null, "createdAt" timestamptz default CURRENT_TIMESTAMP not null, "updatedAt" timestamptz default CURRENT_TIMESTAMP not null);
CREATE TABLE auth."jwks" ("id" uuid default pg_catalog.gen_random_uuid() not null primary key, "publicKey" text not null, "privateKey" text not null, "createdAt" timestamptz not null, "expiresAt" timestamptz, "alg" text, "crv" text);
CREATE TABLE auth."passkey" ("id" uuid default pg_catalog.gen_random_uuid() not null primary key, "name" text, "publicKey" text not null, "userId" uuid not null references auth."user" ("id") on delete cascade, "credentialID" text not null, "counter" integer not null, "deviceType" text not null, "backedUp" boolean not null, "transports" text, "createdAt" timestamptz, "aaguid" text);
CREATE INDEX "session_userId_idx" ON auth."session" ("userId");
CREATE INDEX "account_userId_idx" ON auth."account" ("userId");
CREATE INDEX "verification_identifier_idx" ON auth."verification" ("identifier");
CREATE INDEX "passkey_userId_idx" ON auth."passkey" ("userId");
CREATE INDEX "passkey_credentialID_idx" ON auth."passkey" ("credentialID");

-- Kode undangan sekali pakai (`task invite`). Dipakai atomik di hook create user Better Auth.
CREATE TABLE auth.invite (
  code       text PRIMARY KEY CHECK (code ~ '^[A-Z0-9-]{6,32}$'),
  note       text NOT NULL DEFAULT '' CHECK (length(note) <= 200),  -- untuk siapa, tanpa data pribadi
  created_at timestamptz NOT NULL DEFAULT now(),
  expires_at timestamptz,
  used_at    timestamptz,
  used_email text,
  used_by    uuid REFERENCES auth."user" ("id") ON DELETE SET NULL,
  CHECK ((used_at IS NULL) = (used_email IS NULL))
);

-- Kunci publik untuk verifikasi JWT di Go (kid = id). privateKey sengaja tidak ikut.
CREATE VIEW auth.v_jwks AS
SELECT id AS kid, "publicKey" AS public_jwk, coalesce(alg, 'EdDSA') AS alg, "expiresAt" AS expires_at
  FROM auth.jwks
 WHERE "expiresAt" IS NULL OR "expiresAt" > now();

-- +goose Down
DROP SCHEMA auth CASCADE;
