package httpapi

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"kira/services/api/internal/ledger"
)

// Subtype yang boleh dibuat dari UI, per tipe akun (kategori income/expense dibuat modul lain).
var accountSubtypes = map[ledger.AccountType]map[string]bool{
	ledger.Asset:     {"bank": true, "ewallet": true, "cash": true, "money_market_fund": true, "gold": true},
	ledger.Liability: {"credit_card": true, "paylater": true, "kta": true},
}

var moneyRe = regexp.MustCompile(`^-?\d+(\.\d{1,4})?$`)

// parseMoney mengikuti pola Money di OpenAPI (tanpa eksponen, maks 4 desimal).
func parseMoney(field, v string) (decimal.Decimal, error) {
	if !moneyRe.MatchString(v) {
		return decimal.Decimal{}, fmt.Errorf("%w: %s bukan nominal desimal", errBadParam, field)
	}
	return decimal.RequireFromString(v), nil
}

func accountName(v string) (string, error) {
	v = strings.TrimSpace(v)
	if n := utf8.RuneCountInString(v); n < 1 || n > 60 {
		return "", fmt.Errorf("%w: nama akun 1–60 karakter", errBadParam)
	}
	return v, nil
}

// writable menolak user demo untuk endpoint yang menulis. true = boleh lanjut.
func (s *server) writable(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	user := userFrom(r)
	if user == s.DemoUserID {
		writeError(w, r, errDemoReadOnly)
		return uuid.Nil, false
	}
	return user, true
}

func (s *server) createAccount(w http.ResponseWriter, r *http.Request) {
	user, ok := s.writable(w, r)
	if !ok {
		return
	}
	var req NewAccount
	if err := decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	name, err := accountName(req.Name)
	if err != nil {
		writeError(w, r, err)
		return
	}
	typ := ledger.AccountType(req.Type)
	if !accountSubtypes[typ][string(req.Subtype)] {
		writeError(w, r, fmt.Errorf("%w: subtype %q tidak cocok untuk akun %s", errBadParam, req.Subtype, req.Type))
		return
	}
	if req.Currency != IDR && req.Currency != USD {
		writeError(w, r, fmt.Errorf("%w: mata uang harus IDR atau USD", errBadParam))
		return
	}
	balance, err := parseMoney("opening_balance", req.OpeningBalance)
	if err != nil {
		writeError(w, r, err)
		return
	}
	id, err := s.Ledger.OpenAccount(r.Context(), user, ledger.NewAccount{
		Name: name, Type: typ, Subtype: string(req.Subtype), Currency: string(req.Currency), OnBudget: req.OnBudget,
	}, balance, s.today())
	if err != nil {
		writeError(w, r, err)
		return
	}
	accs, err := s.Ledger.Accounts(r.Context(), user, typ)
	if err != nil {
		writeError(w, r, err)
		return
	}
	for _, a := range accs {
		if a.ID == id {
			writeJSON(w, http.StatusCreated, toAccount(a, nil))
			return
		}
	}
	writeError(w, r, errNotFound)
}

func (s *server) renameAccount(w http.ResponseWriter, r *http.Request) {
	user, ok := s.writable(w, r)
	if !ok {
		return
	}
	id, err := uuidParam(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, r, err)
		return
	}
	var req AccountPatch
	if err := decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	name, err := accountName(req.Name)
	if err != nil {
		writeError(w, r, err)
		return
	}
	if err := s.Ledger.RenameAccount(r.Context(), user, id, name); err != nil {
		writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) archiveAccount(w http.ResponseWriter, r *http.Request) {
	user, ok := s.writable(w, r)
	if !ok {
		return
	}
	id, err := uuidParam(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, r, err)
		return
	}
	if err := s.Ledger.ArchiveAccount(r.Context(), user, id); err != nil {
		writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
