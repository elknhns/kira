package httpapi

import (
	"net/http"

	"kira/services/api/internal/feedback"
)

// submitFeedback dipanggil server web (yang membuat hash client), bukan browser langsung.
func (s *server) submitFeedback(w http.ResponseWriter, r *http.Request) {
	var in FeedbackIn
	if err := decodeBody(r, &in); err != nil {
		writeError(w, r, err)
		return
	}
	e := feedback.Entry{Client: in.Client, Page: in.Page, Locale: string(in.Locale), Sentiment: in.Sentiment, Message: in.Message}
	if err := s.Feedback.Submit(r.Context(), s.today(), e); err != nil {
		writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
