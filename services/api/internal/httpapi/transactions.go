package httpapi

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"kira/services/api/internal/ledger"
)

func optUUID(v *uuid.UUID) uuid.UUID {
	if v == nil {
		return uuid.Nil
	}
	return *v
}

func (s *server) recordTransaction(w http.ResponseWriter, r *http.Request) {
	user, ok := s.writable(w, r)
	if !ok {
		return
	}
	key := r.Header.Get("Idempotency-Key")
	if n := len(key); n < 8 || n > 100 {
		writeError(w, r, fmt.Errorf("%w: header Idempotency-Key wajib (8–100 karakter)", errBadParam))
		return
	}
	var req NewTransaction
	if err := decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	amount, err := parseMoney("amount", req.Amount)
	if err != nil {
		writeError(w, r, err)
		return
	}
	var toAmount decimal.Decimal
	if req.ToAmount != nil {
		if toAmount, err = parseMoney("to_amount", *req.ToAmount); err != nil {
			writeError(w, r, err)
			return
		}
	}
	note := ""
	if req.Note != nil {
		note = *req.Note
	}
	id, err := s.Ledger.Record(r.Context(), user, ledger.Txn{
		Kind: ledger.TxnKind(req.Type), Date: req.Date.Time, Amount: amount,
		Account: req.AccountId, Category: optUUID(req.CategoryId), ToAccount: optUUID(req.ToAccountId), ToAmount: toAmount,
		Envelope: optUUID(req.EnvelopeId), Note: note,
		// Key per user di database; awalan memisahkannya dari key internal (onboarding, aturan, dll.).
		IdempotencyKey: "txn:" + key,
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, EntryRef{Id: id})
}

func (s *server) reverseEntry(w http.ResponseWriter, r *http.Request) {
	user, ok := s.writable(w, r)
	if !ok {
		return
	}
	id, err := uuidParam(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, r, err)
		return
	}
	rev, err := s.Ledger.Reverse(r.Context(), user, id, s.today(), "reverse:"+id.String())
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, EntryRef{Id: rev})
}

func (s *server) listCategories(w http.ResponseWriter, r *http.Request) {
	cats, err := s.Ledger.Categories(r.Context(), userFrom(r))
	if err != nil {
		writeError(w, r, err)
		return
	}
	out := CategoryList{Categories: make([]Category, 0, len(cats))}
	for _, c := range cats {
		cat := Category{Id: c.ID, Name: c.Name, Kind: CategoryKind(c.Kind), Subtype: c.Subtype}
		if c.LastEnvelope != uuid.Nil {
			cat.LastEnvelopeId = &c.LastEnvelope
		}
		out.Categories = append(out.Categories, cat)
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *server) createCategory(w http.ResponseWriter, r *http.Request) {
	user, ok := s.writable(w, r)
	if !ok {
		return
	}
	var req NewCategory
	if err := decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	id, err := s.Ledger.CreateCategory(r.Context(), user, req.Name, ledger.AccountType(req.Kind), "")
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, EntryRef{Id: id})
}
