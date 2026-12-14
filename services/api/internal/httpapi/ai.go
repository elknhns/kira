package httpapi

import (
	"fmt"
	"io"
	"net/http"

	"github.com/shopspring/decimal"

	"kira/packages/engine"
	"kira/services/api/internal/aiquota"
)

// runSimulation menjalankan engine native atas input lengkap dari web (tool AI). JSON masuk dan
// keluar lewat engine.ProjectJSON, encoder yang sama dengan WASM, jadi hasilnya byte-identik.
func (s *server) runSimulation(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<16))
	if err != nil {
		writeError(w, r, fmt.Errorf("%w: body terlalu besar", errBadParam))
		return
	}
	out, err := engine.ProjectJSON(body)
	if err != nil {
		writeError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(out)
}

// runMonteCarlo: seperti runSimulation, untuk engine.MonteCarloJSON.
func (s *server) runMonteCarlo(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<16))
	if err != nil {
		writeError(w, r, fmt.Errorf("%w: body terlalu besar", errBadParam))
		return
	}
	out, err := engine.MonteCarloJSON(body)
	if err != nil {
		writeError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(out)
}

func validClient(c string) error {
	if len(c) > 64 {
		return fmt.Errorf("%w: client maksimal 64 karakter", errBadParam)
	}
	return nil
}

func (s *server) takeAiQuota(w http.ResponseWriter, r *http.Request) {
	var in AiClient
	if err := decodeBody(r, &in); err != nil {
		writeError(w, r, err)
		return
	}
	if err := validClient(in.Client); err != nil {
		writeError(w, r, err)
		return
	}
	left, err := s.Quota.Take(r.Context(), userFrom(r), in.Client, s.today())
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, AiQuota{RemainingToday: left})
}

func (s *server) recordAiUsage(w http.ResponseWriter, r *http.Request) {
	var in AiUsage
	if err := decodeBody(r, &in); err != nil {
		writeError(w, r, err)
		return
	}
	if err := validClient(in.Client); err != nil {
		writeError(w, r, err)
		return
	}
	cost, err := decimal.NewFromString(in.CostUsd)
	if err != nil {
		writeError(w, r, fmt.Errorf("%w: cost_usd bukan desimal", errBadParam))
		return
	}
	u := aiquota.Usage{TokensIn: in.TokensIn, TokensOut: in.TokensOut, CostUSD: cost, Flagged: in.Flagged, LatencyMS: in.LatencyMs}
	if err := s.Quota.Record(r.Context(), userFrom(r), in.Client, s.today(), u); err != nil {
		writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
