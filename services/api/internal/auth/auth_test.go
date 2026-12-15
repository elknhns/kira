package auth_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"kira/services/api/internal/auth"
	"kira/services/api/internal/platform"
)

func testDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL tidak diisi")
	}
	db, err := platform.Connect(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	return db
}

// addKey menyimpan kunci publik seperti Better Auth (JWK OKP/Ed25519) dan mengembalikan kid + kunci privat.
func addKey(t *testing.T, db *pgxpool.Pool) (string, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	kid := uuid.New()
	jwk := fmt.Sprintf(`{"kty":"OKP","crv":"Ed25519","x":%q}`, base64.RawURLEncoding.EncodeToString(pub))
	if _, err := db.Exec(context.Background(),
		`INSERT INTO auth.jwks (id, "publicKey", "privateKey", "createdAt", alg, crv) VALUES ($1, $2, 'dirahasiakan', now(), 'EdDSA', 'Ed25519')`,
		kid, jwk); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = db.Exec(context.Background(), `DELETE FROM auth.jwks WHERE id = $1`, kid) })
	return kid.String(), priv
}

func sign(t *testing.T, kid string, priv ed25519.PrivateKey, claims jwt.MapClaims) string {
	t.Helper()
	tok := jwt.NewWithClaims(jwt.SigningMethodEdDSA, claims)
	tok.Header["kid"] = kid
	s, err := tok.SignedString(priv)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func claims(sub string) jwt.MapClaims {
	return jwt.MapClaims{"sub": sub, "iss": auth.Issuer, "aud": auth.Audience, "exp": time.Now().Add(5 * time.Minute).Unix()}
}

func TestVerify(t *testing.T) {
	db := testDB(t)
	kid, priv := addKey(t, db)
	user := uuid.New()
	v := auth.New(db)
	ctx := context.Background()

	got, err := v.Verify(ctx, sign(t, kid, priv, claims(user.String())))
	if err != nil || got != user {
		t.Fatalf("token sah: got %v, %v", got, err)
	}

	_, otherPriv, _ := ed25519.GenerateKey(rand.Reader)
	bad := map[string]string{
		"issuer lain":        sign(t, kid, priv, with(claims(user.String()), "iss", "orang-lain")),
		"audience lain":      sign(t, kid, priv, with(claims(user.String()), "aud", "api-lain")),
		"kedaluwarsa":        sign(t, kid, priv, with(claims(user.String()), "exp", time.Now().Add(-time.Hour).Unix())),
		"tanpa exp":          sign(t, kid, priv, without(claims(user.String()), "exp")),
		"sub bukan uuid":     sign(t, kid, priv, claims("raka")),
		"kunci lain":         sign(t, kid, otherPriv, claims(user.String())),
		"alg none":           none(t, kid, claims(user.String())),
		"HS256 kunci publik": hs256(t, kid, claims(user.String())),
		"sampah":             "bukan.jwt.sama-sekali",
	}
	for name, tok := range bad {
		if _, err := v.Verify(ctx, tok); !errors.Is(err, auth.ErrInvalidToken) {
			t.Errorf("%s: mau ErrInvalidToken, dapat %v", name, err)
		}
	}
}

// Better Auth merotasi kunci: kid baru harus dikenali tanpa restart, tapi kid acak tidak boleh
// memicu baca database berulang-ulang.
func TestKeyRotationAndRefetchLimit(t *testing.T) {
	db := testDB(t)
	kid1, priv1 := addKey(t, db)
	v := auth.New(db)
	ctx := context.Background()
	if _, err := v.Verify(ctx, sign(t, kid1, priv1, claims(uuid.NewString()))); err != nil {
		t.Fatal(err)
	}

	kid2, priv2 := addKey(t, db)
	if _, err := v.Verify(ctx, sign(t, kid2, priv2, claims(uuid.NewString()))); err == nil {
		t.Fatal("kid baru diterima sebelum MinRefetch lewat; batas baca ulang tidak bekerja")
	}
	v.MinRefetch = 0
	if _, err := v.Verify(ctx, sign(t, kid2, priv2, claims(uuid.NewString()))); err != nil {
		t.Fatalf("kid hasil rotasi ditolak: %v", err)
	}
}

func with(c jwt.MapClaims, k string, v any) jwt.MapClaims { c[k] = v; return c }
func without(c jwt.MapClaims, k string) jwt.MapClaims     { delete(c, k); return c }

func none(t *testing.T, kid string, c jwt.MapClaims) string {
	tok := jwt.NewWithClaims(jwt.SigningMethodNone, c)
	tok.Header["kid"] = kid
	s, err := tok.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// Serangan klasik: tanda tangani HMAC dengan kunci publik sebagai rahasia.
func hs256(t *testing.T, kid string, c jwt.MapClaims) string {
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, c)
	tok.Header["kid"] = kid
	s, err := tok.SignedString([]byte("kunci-publik-sebagai-rahasia"))
	if err != nil {
		t.Fatal(err)
	}
	return s
}
