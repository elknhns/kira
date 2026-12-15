package httpapi_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func (f *fixture) post(t *testing.T, path, token, key, body string) (int, string) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	rec := httptest.NewRecorder()
	f.h.ServeHTTP(rec, req)
	out, _ := io.ReadAll(rec.Body)
	return rec.Code, string(out)
}

func idOf(body string) string { return body[strings.Index(body, `"id":"`)+6:][:36] }

func TestRecordTransactionsOverHTTP(t *testing.T) {
	f := newFixture(t)
	a, b := uuid.NewString(), uuid.NewString()
	_, body := f.doBody(t, http.MethodPost, "/v1/accounts", a, `{"name":"BCA","type":"asset","subtype":"bank","currency":"IDR","opening_balance":"1000000","on_budget":true}`)
	bank := idOf(body)
	_, body = f.doBody(t, http.MethodPost, "/v1/categories", a, `{"name":"Makan","kind":"expense"}`)
	food := idOf(body)

	spend := `{"type":"expense","date":"2026-12-14","amount":"45000","account_id":"` + bank + `","category_id":"` + food + `","note":"Nasi padang"}`
	code, first := f.post(t, "/v1/entries", a, "", spend)
	if code != http.StatusBadRequest {
		t.Errorf("tanpa Idempotency-Key = %d, mau 400", code)
	}
	key := uuid.NewString()
	code, first = f.post(t, "/v1/entries", a, key, spend)
	if code != http.StatusCreated {
		t.Fatalf("catat pengeluaran = %d: %s", code, first)
	}
	if _, again := f.post(t, "/v1/entries", a, key, spend); idOf(again) != idOf(first) {
		t.Errorf("key sama harus mengembalikan jurnal yang sama: %s vs %s", first, again)
	}
	if _, body := f.do(t, http.MethodGet, "/v1/accounts/"+bank, a); !strings.Contains(body, `"balance":"955000.0000"`) {
		t.Errorf("saldo setelah satu pengeluaran (bukan dua): %s", body)
	}
	if _, body := f.do(t, http.MethodGet, "/v1/entries?account_id="+food+"&from=2026-12-14&to=2026-12-14", a); !strings.Contains(body, "Nasi padang") {
		t.Errorf("filter kategori + tanggal: %s", body)
	}
	if code, body := f.do(t, http.MethodGet, "/v1/entries?from=14-12-2026", a); code != http.StatusBadRequest {
		t.Errorf("tanggal salah format = %d, mau 400: %s", code, body)
	}

	// B tidak bisa memakai akun A atau mengoreksi jurnal A.
	if code, body := f.post(t, "/v1/entries", b, uuid.NewString(), spend); code != http.StatusNotFound {
		t.Errorf("B mencatat ke akun A = %d, mau 404: %s", code, body)
	}
	if code, body := f.post(t, "/v1/entries/"+idOf(first)+"/reverse", b, "", `{}`); code != http.StatusNotFound {
		t.Errorf("B mengoreksi jurnal A = %d, mau 404: %s", code, body)
	}

	// Koreksi mengembalikan saldo; diulang tetap satu jurnal balik.
	code, rev := f.post(t, "/v1/entries/"+idOf(first)+"/reverse", a, "", `{}`)
	if code != http.StatusCreated {
		t.Fatalf("koreksi = %d: %s", code, rev)
	}
	if _, again := f.post(t, "/v1/entries/"+idOf(first)+"/reverse", a, "", `{}`); idOf(again) != idOf(rev) {
		t.Errorf("koreksi ulang membuat jurnal baru: %s vs %s", rev, again)
	}
	if _, body := f.do(t, http.MethodGet, "/v1/accounts/"+bank, a); !strings.Contains(body, `"balance":"1000000.0000"`) {
		t.Errorf("saldo setelah koreksi: %s", body)
	}
	if code, body := f.post(t, "/v1/entries/"+idOf(rev)+"/reverse", a, "", `{}`); code != http.StatusBadRequest {
		t.Errorf("membalik jurnal balik = %d, mau 400: %s", code, body)
	}

	if _, body := f.do(t, http.MethodGet, "/v1/categories", a); !strings.Contains(body, `"name":"Makan"`) || !strings.Contains(body, `"kind":"expense"`) {
		t.Errorf("daftar kategori: %s", body)
	}
}
