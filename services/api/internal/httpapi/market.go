package httpapi

import (
	"crypto/subtle"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"kira/services/api/internal/market"
)

func (s *server) getMarket(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var out MarketSnapshot
	q, err := s.Market.Latest(ctx, "USD", "IDR")
	switch {
	case err == nil:
		out.UsdIdr = &FxQuote{Rate: q.Rate.String(), RateDate: openapi_types.Date{Time: q.Date}, Source: q.Source}
	case !errors.Is(err, market.ErrRateUnavailable):
		writeError(w, r, err)
		return
	}
	p, err := s.Market.PolicyRate(ctx, market.BIRate, s.today())
	switch {
	case err == nil:
		out.BiRate = &PolicyRate{RatePct: p.Pct.StringFixed(2), EffectiveDate: openapi_types.Date{Time: p.EffectiveDate}, SourceUrl: p.SourceURL}
	case !errors.Is(err, market.ErrPolicyRateUnavailable):
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *server) listNews(w http.ResponseWriter, r *http.Request) {
	limit, err := intParam(r, "limit", 6, 1, 30)
	if err != nil {
		writeError(w, r, err)
		return
	}
	items, err := s.Market.News(r.Context(), limit)
	if err != nil {
		writeError(w, r, err)
		return
	}
	out := NewsList{Items: make([]NewsItem, 0, len(items))}
	for _, it := range items {
		n := NewsItem{Id: it.ID, Source: it.Source, Url: it.URL, Title: it.Title, PublishedAt: it.PublishedAt, Tags: it.Tags}
		if n.Tags == nil {
			n.Tags = []string{}
		}
		if it.Snippet != "" {
			snippet := it.Snippet
			n.Snippet = &snippet
		}
		out.Items = append(out.Items, n)
	}
	writeJSON(w, http.StatusOK, out)
}

// runJob dipanggil penjadwal lewat web service (Vercel Schedules → /api/jobs/* di Next.js →
// binding privat). Dilindungi JOBS_SECRET; tanpa secret, endpoint ini tidak ada.
func (s *server) runJob(w http.ResponseWriter, r *http.Request) {
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if s.JobsSecret == "" || subtle.ConstantTimeCompare([]byte(token), []byte(s.JobsSecret)) != 1 {
		writeProblem(w, http.StatusNotFound, "NOT_FOUND", "Endpoint tidak ditemukan", "")
		return
	}
	ctx := r.Context()
	switch job := chi.URLParam(r, "job"); job {
	case "fx":
		q, err := s.Market.RefreshFX(ctx)
		if err != nil {
			slog.ErrorContext(ctx, "job fx gagal", "err", err)
			writeProblem(w, http.StatusBadGateway, "JOB_FAILED", "Gagal mengambil kurs ECB", err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"job": job, "rate": q.Rate.String(), "rate_date": q.Date.Format("2006-01-02")})
	case "news":
		res := s.Market.RefreshNews(ctx, market.Feeds)
		status := http.StatusOK
		if len(res.Saved) == 0 {
			status = http.StatusBadGateway
		}
		if len(res.Errors) > 0 {
			slog.WarnContext(ctx, "job news sebagian gagal", "errors", res.Errors)
		}
		writeJSON(w, status, map[string]any{"job": job, "saved": res.Saved, "errors": res.Errors})
	default:
		writeProblem(w, http.StatusNotFound, "NOT_FOUND", "Job tidak dikenal", "")
	}
}
