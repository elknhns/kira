package httpapi

import (
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"

	"kira/services/api/internal/ledger"
)

func envelopeName(v string) (string, error) {
	v = strings.TrimSpace(v)
	if n := utf8.RuneCountInString(v); n < 1 || n > 40 {
		return "", fmt.Errorf("%w: nama amplop 1–40 karakter", errBadParam)
	}
	return v, nil
}

func (s *server) createEnvelope(w http.ResponseWriter, r *http.Request) {
	user, ok := s.writable(w, r)
	if !ok {
		return
	}
	var req NewEnvelope
	if err := decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	name, err := envelopeName(req.Name)
	if err != nil {
		writeError(w, r, err)
		return
	}
	id, err := s.Budget.CreateEnvelope(r.Context(), user, name, ledger.EnvelopeKind(req.Kind))
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, EnvelopeRef{Id: id})
}

func (s *server) renameEnvelope(w http.ResponseWriter, r *http.Request) {
	user, ok := s.writable(w, r)
	if !ok {
		return
	}
	id, err := uuidParam(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, r, err)
		return
	}
	var req EnvelopePatch
	if err := decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	name, err := envelopeName(req.Name)
	if err != nil {
		writeError(w, r, err)
		return
	}
	if err := s.Ledger.RenameEnvelope(r.Context(), user, id, name); err != nil {
		writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) archiveEnvelope(w http.ResponseWriter, r *http.Request) {
	user, ok := s.writable(w, r)
	if !ok {
		return
	}
	id, err := uuidParam(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, r, err)
		return
	}
	if err := s.Budget.ArchiveEnvelope(r.Context(), user, id); err != nil {
		writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) reorderEnvelopes(w http.ResponseWriter, r *http.Request) {
	user, ok := s.writable(w, r)
	if !ok {
		return
	}
	var req EnvelopeOrder
	if err := decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	if n := len(req.Ids); n < 1 || n > 100 {
		writeError(w, r, fmt.Errorf("%w: ids 1–100 amplop", errBadParam))
		return
	}
	if err := s.Ledger.ReorderEnvelopes(r.Context(), user, req.Ids); err != nil {
		writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) setEnvelopeBudget(w http.ResponseWriter, r *http.Request) {
	user, ok := s.writable(w, r)
	if !ok {
		return
	}
	id, err := uuidParam(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, r, err)
		return
	}
	var req EnvelopeBudget
	if err := decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	month, err := time.Parse("2006-01", req.Month)
	if err != nil {
		writeError(w, r, fmt.Errorf("%w: month harus YYYY-MM", errBadParam))
		return
	}
	amount, err := parseMoney("amount", req.Amount)
	if err != nil {
		writeError(w, r, err)
		return
	}
	if err := s.Budget.SetBudget(r.Context(), user, id, month, amount); err != nil {
		writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) moveEnvelopeFunds(w http.ResponseWriter, r *http.Request) {
	user, ok := s.writable(w, r)
	if !ok {
		return
	}
	key := r.Header.Get("Idempotency-Key")
	if n := len(key); n < 8 || n > 100 {
		writeError(w, r, fmt.Errorf("%w: header Idempotency-Key wajib (8–100 karakter)", errBadParam))
		return
	}
	var req EnvelopeMove
	if err := decodeBody(r, &req); err != nil {
		writeError(w, r, err)
		return
	}
	amount, err := parseMoney("amount", req.Amount)
	if err != nil {
		writeError(w, r, err)
		return
	}
	if err := s.Ledger.Move(r.Context(), user, req.FromEnvelopeId, req.ToEnvelopeId, amount, s.today(), "move:"+key); err != nil {
		writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
