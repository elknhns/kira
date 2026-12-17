package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestExportThenDeleteMe(t *testing.T) {
	f := newFixture(t)
	user := uuid.NewString()
	req := `{"locale":"id","account":{"name":"BCA Hapus","subtype":"bank","balance":"5000000","on_budget":true},
		"payday_day":25,"income":"10000000","envelopes":[{"name":"Makan","kind":"spending","monthly_budget":"3000000"}]}`
	if code, body := f.doBody(t, http.MethodPost, "/v1/onboarding", user, req); code != http.StatusNoContent {
		t.Fatalf("onboarding = %d: %s", code, body)
	}

	r := httptest.NewRequest(http.MethodGet, "/v1/me/export", nil)
	r.Header.Set("Authorization", "Bearer "+user)
	rec := httptest.NewRecorder()
	f.h.ServeHTTP(rec, r)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "BCA Hapus") {
		t.Fatalf("ekspor = %d: %s", rec.Code, rec.Body.String())
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.HasPrefix(cd, `attachment; filename="kira-export-`) {
		t.Errorf("Content-Disposition = %q", cd)
	}

	if code, body := f.do(t, http.MethodDelete, "/v1/me", user); code != http.StatusNoContent {
		t.Fatalf("hapus akun = %d: %s", code, body)
	}
	if _, body := f.do(t, http.MethodGet, "/v1/accounts", user); strings.Contains(body, "BCA Hapus") {
		t.Errorf("akun masih terlihat setelah dihapus: %s", body)
	}
	if _, body := f.do(t, http.MethodGet, "/v1/me", user); !strings.Contains(body, `"onboarded":false`) {
		t.Errorf("/v1/me setelah hapus harus kembali ke belum onboarding: %s", body)
	}
}
