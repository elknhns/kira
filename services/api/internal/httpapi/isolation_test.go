package httpapi_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"kira/services/api/internal/app"
	"kira/services/api/internal/budget"
	"kira/services/api/internal/httpapi"
	"kira/services/api/internal/ledger"
	"kira/services/api/internal/platform"
)

// tokenIsUser: di test ini bearer token = user id. Verifikasi JWT sungguhan diuji di internal/auth.
type tokenIsUser struct{}

func (tokenIsUser) Verify(_ context.Context, token string) (uuid.UUID, error) {
	return uuid.Parse(token)
}

type fixture struct {
	h    http.Handler
	demo uuid.UUID
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL tidak diisi")
	}
	demo := uuid.New()
	a, err := app.New(context.Background(), platform.Config{DatabaseURL: url, DemoUserID: demo})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.DB.Close)
	h := httpapi.Router(httpapi.Deps{
		DB: a.DB, Ledger: a.Ledger, Credit: a.Credit, Reports: a.Reports, Goals: a.Goals, Sim: a.Sim,
		Budget: a.Budget, Market: a.Market, Quota: a.Quota, Feedback: a.Feedback, Profile: a.Profile, Importer: a.Importer, Privacy: a.Privacy,
		Auth: tokenIsUser{}, DemoUserID: demo,
	})
	return &fixture{h: h, demo: demo}
}

func (f *fixture) doBody(t *testing.T, method, path, token, body string) (int, string) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Idempotency-Key", "iso-"+uuid.NewString()) // endpoint yang tidak memakainya mengabaikan
	rec := httptest.NewRecorder()
	f.h.ServeHTTP(rec, req)
	out, _ := io.ReadAll(rec.Body)
	return rec.Code, string(out)
}

func (f *fixture) do(t *testing.T, method, path, token string) (int, string) {
	t.Helper()
	body := "{}"
	switch {
	case method == http.MethodPatch:
		body = `{"name":"Diganti"}`
	case strings.HasSuffix(path, "/preview"):
		body = `{"income":"1000000","date":"2026-12-01"}`
	case strings.HasSuffix(path, "/run"):
		body = `{"trigger_ref":"` + uuid.NewString() + `"}`
	}
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	f.h.ServeHTTP(rec, req)
	out, _ := io.ReadAll(rec.Body)
	return rec.Code, string(out)
}

// ownedData membuat akun, amplop, goal, dan aturan gajian milik user; mengembalikan semua id-nya.
func ownedData(t *testing.T, f *fixture, user uuid.UUID) (account, rule uuid.UUID, ids []string) {
	t.Helper()
	ctx := context.Background()
	a, err := app.New(ctx, platform.Config{DatabaseURL: os.Getenv("TEST_DATABASE_URL"), DemoUserID: f.demo})
	if err != nil {
		t.Fatal(err)
	}
	defer a.DB.Close()
	L := a.Ledger
	account, err = L.CreateAccount(ctx, user, ledger.NewAccount{Name: "Rahasia A", Type: ledger.Asset, Subtype: "bank", Currency: "IDR", OnBudget: true})
	if err != nil {
		t.Fatal(err)
	}
	salary, err := L.CreateAccount(ctx, user, ledger.NewAccount{Name: "Gaji A", Type: ledger.Income, Subtype: "salary", Currency: "IDR"})
	if err != nil {
		t.Fatal(err)
	}
	env, err := L.CreateEnvelope(ctx, user, "Amplop A", ledger.EnvelopeGoal, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Goals.Set(ctx, user, env, decimal.RequireFromString("1000000"), nil, 1); err != nil {
		t.Fatal(err)
	}
	rule, err = a.Budget.CreateRule(ctx, user, "Gajian A", salary, []budget.Action{
		{Type: budget.AllocateRestPct, Envelope: env, Pct: decimal.RequireFromString("100")},
	})
	if err != nil {
		t.Fatal(err)
	}
	return account, rule, []string{account.String(), salary.String(), env.String(), rule.String()}
}

// Setiap endpoint /v1 yang membaca data user: user B tidak boleh melihat apa pun milik A.
func TestUsersCannotSeeEachOthersData(t *testing.T) {
	f := newFixture(t)
	userA, userB := uuid.New(), uuid.New()
	account, rule, ids := ownedData(t, f, userA)

	// Kontrol positif: A memang melihat datanya sendiri, jadi pencarian id di bawah bermakna.
	for _, p := range []string{"/v1/accounts", "/v1/envelopes", "/v1/rules", "/v1/goals"} {
		code, body := f.do(t, http.MethodGet, p, userA.String())
		if code != http.StatusOK || !strings.Contains(body, ids[0]) && !strings.Contains(body, ids[2]) && !strings.Contains(body, ids[3]) {
			t.Fatalf("A GET %s = %d, data A tidak terlihat: %s", p, code, body)
		}
	}

	cases := []struct{ method, path string }{
		{http.MethodGet, "/v1/accounts"},
		{http.MethodGet, "/v1/accounts/" + account.String()},
		{http.MethodGet, "/v1/entries"},
		{http.MethodGet, "/v1/entries?account=" + account.String()},
		{http.MethodGet, "/v1/debts"},
		{http.MethodGet, "/v1/goals"},
		{http.MethodGet, "/v1/simulation/baseline"},
		{http.MethodGet, "/v1/reports/net-worth"},
		{http.MethodGet, "/v1/reports/health"},
		{http.MethodGet, "/v1/reports/cashflow"},
		{http.MethodGet, "/v1/envelopes"},
		{http.MethodGet, "/v1/rules"},
		{http.MethodGet, "/v1/me"},
		{http.MethodGet, "/v1/me/export"},
		{http.MethodGet, "/v1/categories"},
		{http.MethodGet, "/v1/imports/profiles/" + account.String()},
		{http.MethodPost, "/v1/rules/" + rule.String() + "/preview"},
		{http.MethodPost, "/v1/rules/" + rule.String() + "/run"},
		{http.MethodPatch, "/v1/accounts/" + account.String()},
		{http.MethodPost, "/v1/accounts/" + account.String() + "/archive"},
	}
	for _, c := range cases {
		code, body := f.do(t, c.method, c.path, userB.String())
		if code >= 500 {
			t.Errorf("B %s %s = %d: %s", c.method, c.path, code, body)
		}
		for _, id := range ids {
			if strings.Contains(body, id) {
				t.Errorf("B %s %s membocorkan id milik A (%s): %s", c.method, c.path, id, body)
			}
		}
	}
	// Sumber daya milik A harus tampak tidak ada bagi B, bukan "dilarang".
	for _, c := range cases[1:2] {
		if code, _ := f.do(t, c.method, c.path, userB.String()); code != http.StatusNotFound {
			t.Errorf("B %s %s = %d, mau 404", c.method, c.path, code)
		}
	}
	for _, c := range cases[16:] {
		if code, _ := f.do(t, c.method, c.path, userB.String()); code != http.StatusNotFound {
			t.Errorf("B %s %s = %d, mau 404", c.method, c.path, code)
		}
	}
	// Impor ke akun A: B tidak bisa membaca maupun mencatat (akun tampak tidak ada).
	importBodies := map[string]string{
		"/v1/imports/preview": `{"account_id":"` + account.String() + `","content":"01/11/2026,X,-1000","mapping":{"date_col":0,"desc_cols":[1],"amount_col":2}}`,
		"/v1/imports/commit": `{"account_id":"` + account.String() + `","mapping":{"date_col":0,"desc_cols":[1],"amount_col":2},` +
			`"rows":[{"key":"0123456789abcdef01234567","date":"2026-11-01","description":"X","amount":"-1000","category_id":"` + ids[1] + `"}]}`,
	}
	for path, body := range importBodies {
		if code, out := f.doBody(t, http.MethodPost, path, userB.String(), body); code != http.StatusNotFound {
			t.Errorf("B POST %s ke akun A = %d, mau 404: %s", path, code, out)
		}
	}
	// Amplop A: B tidak bisa mengganti nama, mengarsipkan, mengurutkan, memberi budget, atau memindah dananya.
	env := ids[2]
	envWrites := []struct{ method, path, body string }{
		{http.MethodPatch, "/v1/envelopes/" + env, `{"name":"Punya B"}`},
		{http.MethodPost, "/v1/envelopes/" + env + "/archive", `{}`},
		{http.MethodPut, "/v1/envelopes/order", `{"ids":["` + env + `"]}`},
		{http.MethodPut, "/v1/envelopes/" + env + "/budget", `{"month":"2026-12","amount":"1000"}`},
		{http.MethodPost, "/v1/envelopes/moves", `{"from_envelope_id":"` + env + `","to_envelope_id":"` + uuid.NewString() + `","amount":"1000"}`},
		{http.MethodPut, "/v1/rules/" + rule.String(), `{"name":"Punya B","income_account_id":"` + ids[1] + `","enabled":true,"actions":[{"type":"fund_budgets","month_offset":0}]}`},
		{http.MethodPost, "/v1/rules/" + rule.String() + "/runs/" + uuid.NewString() + "/undo", `{}`},
		{http.MethodPost, "/v1/rules/" + rule.String() + "/preview", `{"trigger_ref":"` + uuid.NewString() + `"}`},
		// Aturan baru milik B yang menunjuk akun & amplop A: akun A tampak tidak ada.
		{http.MethodPost, "/v1/rules", `{"name":"B","income_account_id":"` + ids[1] + `","enabled":true,"actions":[{"type":"allocate_pct","envelope_id":"` + env + `","pct":"10"}]}`},
	}
	for _, c := range envWrites {
		if code, out := f.doBody(t, c.method, c.path, userB.String(), c.body); code != http.StatusNotFound {
			t.Errorf("B %s %s ke amplop A = %d, mau 404: %s", c.method, c.path, code, out)
		}
	}
	if _, body := f.do(t, http.MethodGet, "/v1/envelopes", userA.String()); !strings.Contains(body, "Amplop A") {
		t.Errorf("amplop A berubah setelah B mencoba menulis: %s", body)
	}
	if _, body := f.do(t, http.MethodGet, "/v1/rules", userA.String()); !strings.Contains(body, "Gajian A") {
		t.Errorf("aturan A berubah setelah B mencoba menulis: %s", body)
	}
	// Dan memang tidak ada yang berubah pada akun A.
	if _, body := f.do(t, http.MethodGet, "/v1/accounts/"+account.String(), userA.String()); !strings.Contains(body, "Rahasia A") {
		t.Errorf("akun A berubah setelah B mencoba rename/arsip: %s", body)
	}
}

func TestV1RequiresToken(t *testing.T) {
	f := newFixture(t)
	for _, p := range []string{"/v1/accounts", "/v1/rules", "/v1/market"} {
		if code, _ := f.do(t, http.MethodGet, p, ""); code != http.StatusUnauthorized {
			t.Errorf("GET %s tanpa token = %d, mau 401", p, code)
		}
		if code, _ := f.do(t, http.MethodGet, p, "bukan-token"); code != http.StatusUnauthorized {
			t.Errorf("GET %s token rusak = %d, mau 401", p, code)
		}
	}
	if code, _ := f.do(t, http.MethodGet, "/healthz", ""); code != http.StatusOK {
		t.Errorf("/healthz = %d, mau 200 tanpa token", code)
	}
}

func TestDemoUserIsReadOnly(t *testing.T) {
	f := newFixture(t)
	account, rule, _ := ownedData(t, f, f.demo)
	demo := f.demo.String()
	if code, body := f.do(t, http.MethodPost, "/v1/rules/"+rule.String()+"/preview", demo); code != http.StatusOK {
		t.Errorf("demo preview = %d, mau 200 (dry-run boleh): %s", code, body)
	}
	if code, body := f.do(t, http.MethodGet, "/v1/me", demo); code != http.StatusOK || !strings.Contains(body, `"onboarded":true`) {
		t.Errorf("demo /v1/me = %d, mau 200 onboarded (tidak dilempar ke wizard): %s", code, body)
	}
	writes := []struct{ method, path, body string }{
		{http.MethodPost, "/v1/rules/" + rule.String() + "/run", `{"trigger_ref":"` + uuid.NewString() + `"}`},
		{http.MethodPost, "/v1/accounts", `{"name":"X","type":"asset","subtype":"bank","currency":"IDR","opening_balance":"0","on_budget":false}`},
		{http.MethodPatch, "/v1/accounts/" + account.String(), `{"name":"X"}`},
		{http.MethodPost, "/v1/accounts/" + account.String() + "/archive", `{}`},
		{http.MethodPost, "/v1/onboarding", `{}`},
		{http.MethodGet, "/v1/me/export", ``},
		{http.MethodDelete, "/v1/me", ``},
		{http.MethodPost, "/v1/entries", `{}`},
		{http.MethodPost, "/v1/entries/" + uuid.NewString() + "/reverse", `{}`},
		{http.MethodPost, "/v1/categories", `{"name":"X","kind":"expense"}`},
		{http.MethodPost, "/v1/imports/commit", `{"account_id":"` + account.String() + `","mapping":{},"rows":[]}`},
		{http.MethodPost, "/v1/envelopes", `{"name":"X","kind":"spending"}`},
		{http.MethodPatch, "/v1/envelopes/" + uuid.NewString(), `{"name":"X"}`},
		{http.MethodPost, "/v1/envelopes/" + uuid.NewString() + "/archive", `{}`},
		{http.MethodPut, "/v1/envelopes/order", `{"ids":[]}`},
		{http.MethodPut, "/v1/envelopes/" + uuid.NewString() + "/budget", `{}`},
		{http.MethodPost, "/v1/envelopes/moves", `{}`},
		{http.MethodPost, "/v1/rules", `{}`},
		{http.MethodPut, "/v1/rules/" + rule.String(), `{}`},
		{http.MethodPost, "/v1/rules/" + rule.String() + "/runs/" + uuid.NewString() + "/undo", `{}`},
	}
	for _, c := range writes {
		if code, body := f.doBody(t, c.method, c.path, demo, c.body); code != http.StatusForbidden {
			t.Errorf("demo %s %s = %d, mau 403: %s", c.method, c.path, code, body)
		}
	}
}
