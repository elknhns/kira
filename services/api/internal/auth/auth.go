// Package auth memverifikasi JWT yang diterbitkan Better Auth di Next.js.
//
// Kartu modul
//
//   - Verifier.Verify(ctx, token): token EdDSA (Ed25519) → user id (klaim sub). Issuer,
//     audience, exp, dan algoritma dipatok; selain itu ErrInvalidToken.
//   - Kunci publik dibaca dari view auth.v_jwks (kid = id baris), di-cache di memori.
//     kid yang belum dikenal memicu baca ulang (Better Auth merotasi kunci), paling sering
//     sekali per MinRefetch supaya token sampah dengan kid acak tidak membanjiri database.
//   - Tidak pernah membaca kunci privat; tabel auth.* lain milik Next.js.
package auth

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"kira/services/api/internal/auth/store"
)

// Dipatok sama dengan apps/web/lib/auth/auth.ts.
const (
	Issuer   = "kira-web"
	Audience = "kira-api"
)

var ErrInvalidToken = errors.New("auth: token tidak valid")

type Verifier struct {
	q          *store.Queries
	now        func() time.Time
	MinRefetch time.Duration

	mu        sync.Mutex
	keys      map[string]ed25519.PublicKey
	lastFetch time.Time
}

func New(db store.DBTX) *Verifier {
	return &Verifier{q: store.New(db), now: time.Now, MinRefetch: 30 * time.Second}
}

func (v *Verifier) Verify(ctx context.Context, raw string) (uuid.UUID, error) {
	tok, err := jwt.Parse(raw, func(t *jwt.Token) (any, error) {
		kid, _ := t.Header["kid"].(string)
		return v.key(ctx, kid)
	},
		jwt.WithValidMethods([]string{"EdDSA"}),
		jwt.WithIssuer(Issuer),
		jwt.WithAudience(Audience),
		jwt.WithExpirationRequired(),
		jwt.WithLeeway(30*time.Second),
		jwt.WithTimeFunc(v.now),
	)
	if err != nil {
		return uuid.Nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}
	sub, err := tok.Claims.GetSubject()
	if err != nil {
		return uuid.Nil, ErrInvalidToken
	}
	id, err := uuid.Parse(sub)
	if err != nil {
		return uuid.Nil, ErrInvalidToken
	}
	return id, nil
}

// key mencari kunci publik untuk kid; baca ulang view bila kid belum dikenal (dibatasi MinRefetch).
func (v *Verifier) key(ctx context.Context, kid string) (ed25519.PublicKey, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if k, ok := v.keys[kid]; ok {
		return k, nil
	}
	if !v.lastFetch.IsZero() && v.now().Sub(v.lastFetch) < v.MinRefetch {
		return nil, fmt.Errorf("kid %q tidak dikenal", kid)
	}
	keys, err := v.load(ctx)
	if err != nil {
		return nil, err
	}
	v.keys, v.lastFetch = keys, v.now()
	if k, ok := v.keys[kid]; ok {
		return k, nil
	}
	return nil, fmt.Errorf("kid %q tidak dikenal", kid)
}

func (v *Verifier) load(ctx context.Context) (map[string]ed25519.PublicKey, error) {
	rows, err := v.q.PublicKeys(ctx)
	if err != nil {
		return nil, fmt.Errorf("auth: baca jwks: %w", err)
	}
	keys := make(map[string]ed25519.PublicKey, len(rows))
	for _, r := range rows {
		if r.Alg != "EdDSA" {
			continue
		}
		var jwk struct{ Kty, Crv, X string }
		if err := json.Unmarshal([]byte(r.PublicJwk), &jwk); err != nil || jwk.Kty != "OKP" || jwk.Crv != "Ed25519" {
			continue
		}
		x, err := base64.RawURLEncoding.DecodeString(jwk.X)
		if err != nil || len(x) != ed25519.PublicKeySize {
			continue
		}
		keys[r.Kid.String()] = ed25519.PublicKey(x)
	}
	return keys, nil
}
