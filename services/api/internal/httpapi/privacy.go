package httpapi

import (
	"net/http"
)

// exportMe: unduhan, bukan respons API biasa; nama file memuat tanggal supaya ekspor berulang
// tidak saling menimpa di folder Unduhan.
func (s *server) exportMe(w http.ResponseWriter, r *http.Request) {
	user, ok := s.writable(w, r)
	if !ok {
		return
	}
	doc, err := s.Privacy.Export(r.Context(), user)
	if err != nil {
		writeError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", `attachment; filename="kira-export-`+s.today().Format("2006-01-02")+`.json"`)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(doc)
}

func (s *server) deleteMe(w http.ResponseWriter, r *http.Request) {
	user, ok := s.writable(w, r)
	if !ok {
		return
	}
	if err := s.Privacy.Delete(r.Context(), user); err != nil {
		writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
