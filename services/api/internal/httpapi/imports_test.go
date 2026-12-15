package httpapi_test

import (
	"context"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"

	"kira/services/api/internal/app"
	"kira/services/api/internal/ledger"
	"kira/services/api/internal/platform"
)

func TestImportOverHTTP(t *testing.T) {
	f := newFixture(t)
	user := uuid.New()
	tok := user.String()
	ctx := context.Background()
	a, err := app.New(ctx, platform.Config{DatabaseURL: os.Getenv("TEST_DATABASE_URL"), DemoUserID: f.demo})
	if err != nil {
		t.Fatal(err)
	}
	defer a.DB.Close()
	bank, err := a.Ledger.CreateAccount(ctx, user, ledger.NewAccount{Name: "BCA", Type: ledger.Asset, Subtype: "bank", Currency: "IDR", OnBudget: true})
	if err != nil {
		t.Fatal(err)
	}
	other, err := a.Ledger.CreateCategory(ctx, user, "Lainnya", ledger.Expense, "other")
	if err != nil {
		t.Fatal(err)
	}

	csv := `Tanggal;Keterangan;Nominal\n01/11/2026;Kopi;-25.000\nSaldo akhir;;1.000\n`
	mapping := `{"skip_rows":1,"date_col":0,"desc_cols":[1],"amount_col":2,"decimal_sep":","}`
	code, body := f.doBody(t, http.MethodPost, "/v1/imports/preview", tok,
		`{"account_id":"`+bank.String()+`","content":"`+csv+`","mapping":{}}`)
	if code != http.StatusOK || !strings.Contains(body, `"delimiter":"semicolon"`) || !strings.Contains(body, `"mapping_complete":false`) || !strings.Contains(body, `"rows":[]`) {
		t.Fatalf("preview tanpa pemetaan = %d: %s", code, body)
	}
	code, body = f.doBody(t, http.MethodPost, "/v1/imports/preview", tok,
		`{"account_id":"`+bank.String()+`","content":"`+csv+`","mapping":`+mapping+`}`)
	if code != http.StatusOK || !strings.Contains(body, `"amount":"-25000.0000"`) || !strings.Contains(body, `"skipped":1`) ||
		!strings.Contains(body, `"suggested_category_id":"`+other.String()+`"`) || !strings.Contains(body, `"status":"new"`) {
		t.Fatalf("preview = %d: %s", code, body)
	}
	key := body[strings.Index(body, `"key":"`)+7:][:24]

	commit := `{"account_id":"` + bank.String() + `","mapping":` + mapping + `,"rows":[{"key":"` + key +
		`","date":"2026-11-01","description":"Kopi","amount":"-25000","category_id":"` + other.String() + `"}]}`
	if code, body = f.doBody(t, http.MethodPost, "/v1/imports/commit", tok, commit); code != http.StatusOK || body != `{"created":1,"existing":0,"failed":[]}`+"\n" {
		t.Fatalf("commit = %d: %q", code, body)
	}
	if code, body = f.doBody(t, http.MethodPost, "/v1/imports/commit", tok, commit); code != http.StatusOK || !strings.Contains(body, `"existing":1`) {
		t.Fatalf("commit ulang = %d: %s", code, body)
	}
	if code, body = f.do(t, http.MethodGet, "/v1/imports/profiles/"+bank.String(), tok); code != http.StatusOK || !strings.Contains(body, `"decimal_sep":","`) {
		t.Fatalf("profil = %d: %s", code, body)
	}
	if code, body = f.doBody(t, http.MethodPost, "/v1/imports/commit", tok, strings.Replace(commit, key, "bukan-key", 1)); code != http.StatusBadRequest {
		t.Errorf("key rusak = %d, mau 400: %s", code, body)
	}
}
