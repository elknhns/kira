package httpapi_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestOnboardingThenManageAccounts(t *testing.T) {
	f := newFixture(t)
	user := uuid.NewString()

	if code, body := f.do(t, http.MethodGet, "/v1/me", user); code != http.StatusOK || !strings.Contains(body, `"onboarded":false`) {
		t.Fatalf("user baru /v1/me = %d %s, mau onboarded false", code, body)
	}
	req := `{"locale":"id","account":{"name":"BCA","subtype":"bank","balance":"5000000","on_budget":true},
		"payday_day":25,"income":"10000000",
		"envelopes":[{"name":"Makan","kind":"spending","monthly_budget":"3000000"},{"name":"Dana darurat","kind":"goal","pct":"20"}]}`
	for i := range 2 { // kedua kalinya harus tetap 204 tanpa menggandakan
		if code, body := f.doBody(t, http.MethodPost, "/v1/onboarding", user, req); code != http.StatusNoContent {
			t.Fatalf("onboarding #%d = %d: %s", i+1, code, body)
		}
	}
	if _, body := f.do(t, http.MethodGet, "/v1/me", user); !strings.Contains(body, `"onboarded":true`) || !strings.Contains(body, `"payday_day":25`) {
		t.Errorf("/v1/me setelah onboarding: %s", body)
	}
	if _, body := f.do(t, http.MethodGet, "/v1/accounts", user); strings.Count(body, `"name":"BCA"`) != 1 || !strings.Contains(body, `"balance":"5000000.0000"`) {
		t.Errorf("akun pertama tidak tepat satu dengan saldo awal: %s", body)
	}

	// Belum ada jurnal gaji: dry-run memakai gaji & tanggal gajian dari wizard.
	_, rules := f.do(t, http.MethodGet, "/v1/rules", user)
	rule := rules[strings.Index(rules, `"id":"`)+6:][:36]
	if code, body := f.doBody(t, http.MethodPost, "/v1/rules/"+rule+"/preview", user, `{}`); code != http.StatusOK || !strings.Contains(body, `"income":"10000000.0000"`) {
		t.Errorf("dry-run user baru = %d, mau 200 dari gaji onboarding: %s", code, body)
	}

	bad := []string{
		`{"locale":"fr","account":{"name":"BCA","subtype":"bank","balance":"1","on_budget":true},"payday_day":25,"income":"1","envelopes":[]}`,
		`{"locale":"id","account":{"name":"BCA","subtype":"bank","balance":"1e9","on_budget":true},"payday_day":25,"income":"1","envelopes":[]}`,
		`{"locale":"id","account":{"name":"BCA","subtype":"bank","balance":"1","on_budget":true},"payday_day":65537,"income":"1","envelopes":[]}`,
	}
	for _, b := range bad {
		if code, body := f.doBody(t, http.MethodPost, "/v1/onboarding", uuid.NewString(), b); code != http.StatusBadRequest {
			t.Errorf("onboarding tidak valid = %d, mau 400: %s", code, body)
		}
	}

	// Kartu kredit dengan tagihan berjalan: saldo utang positif, tidak bisa diarsipkan.
	code, body := f.doBody(t, http.MethodPost, "/v1/accounts", user,
		`{"name":"Kartu BCA","type":"liability","subtype":"credit_card","currency":"IDR","opening_balance":"1250000","on_budget":false}`)
	if code != http.StatusCreated || !strings.Contains(body, `"balance":"1250000.0000"`) {
		t.Fatalf("buat kartu kredit = %d: %s", code, body)
	}
	id := body[strings.Index(body, `"id":"`)+6:][:36]
	if code, body := f.do(t, http.MethodPost, "/v1/accounts/"+id+"/archive", user); code != http.StatusConflict || !strings.Contains(body, "ACCOUNT_NOT_EMPTY") {
		t.Errorf("arsip akun bersaldo = %d, mau 409: %s", code, body)
	}
	if code, body := f.doBody(t, http.MethodPost, "/v1/accounts", user,
		`{"name":"Salah","type":"asset","subtype":"credit_card","currency":"IDR","opening_balance":"0","on_budget":false}`); code != http.StatusBadRequest {
		t.Errorf("subtype tidak cocok = %d, mau 400: %s", code, body)
	}
	if code, _ := f.do(t, http.MethodPatch, "/v1/accounts/"+id, user); code != http.StatusNoContent {
		t.Errorf("rename = %d, mau 204", code)
	}
	if _, body := f.do(t, http.MethodGet, "/v1/accounts/"+id, user); !strings.Contains(body, `"name":"Diganti"`) {
		t.Errorf("nama belum berubah: %s", body)
	}
	// Akun kosong bisa diarsipkan dan hilang dari daftar.
	_, body = f.doBody(t, http.MethodPost, "/v1/accounts", user,
		`{"name":"Dompet","type":"asset","subtype":"cash","currency":"IDR","opening_balance":"0","on_budget":false}`)
	empty := body[strings.Index(body, `"id":"`)+6:][:36]
	if code, body := f.do(t, http.MethodPost, "/v1/accounts/"+empty+"/archive", user); code != http.StatusNoContent {
		t.Errorf("arsip akun kosong = %d: %s", code, body)
	}
	if _, body := f.do(t, http.MethodGet, "/v1/accounts", user); strings.Contains(body, empty) {
		t.Errorf("akun arsip masih terdaftar: %s", body)
	}
}
