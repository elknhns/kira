package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"kira/services/api/internal/importer"
)

// Batas body: isi CSV 1 MB + JSON escaping; commit 200 baris.
const (
	maxPreviewBody = importer.MaxContent*2 + 1<<14
	maxCommitBody  = 1 << 18
)

func toMapping(c CsvMapping) importer.Mapping {
	m := importer.Mapping{
		DateCol: c.DateCol, AmountCol: c.AmountCol, SignCol: c.SignCol, DebitCol: c.DebitCol, CreditCol: c.CreditCol,
	}
	if c.Delimiter != nil {
		m.Delimiter = string(*c.Delimiter)
	}
	if c.SkipRows != nil {
		m.SkipRows = *c.SkipRows
	}
	if c.DateFormat != nil {
		m.DateFormat = importer.DateFormat(*c.DateFormat)
	}
	if c.DescCols != nil {
		m.DescCols = *c.DescCols
	}
	if c.DecimalSep != nil {
		m.DecimalSep = string(*c.DecimalSep)
	}
	if c.Invert != nil {
		m.Invert = *c.Invert
	}
	return m
}

func fromMapping(m importer.Mapping) CsvMapping {
	c := CsvMapping{
		DateCol: m.DateCol, AmountCol: m.AmountCol, SignCol: m.SignCol, DebitCol: m.DebitCol, CreditCol: m.CreditCol,
		SkipRows: &m.SkipRows, Invert: &m.Invert,
	}
	if m.Delimiter != "" {
		d := CsvMappingDelimiter(m.Delimiter)
		c.Delimiter = &d
	}
	if m.DateFormat != "" {
		f := CsvMappingDateFormat(m.DateFormat)
		c.DateFormat = &f
	}
	if len(m.DescCols) > 0 {
		c.DescCols = &m.DescCols
	}
	if m.DecimalSep != "" {
		s := CsvMappingDecimalSep(m.DecimalSep)
		c.DecimalSep = &s
	}
	return c
}

// Preview tidak menulis, jadi user demo boleh mencoba membaca file (tapi tidak bisa commit).
func (s *server) previewImport(w http.ResponseWriter, r *http.Request) {
	var req ImportPreviewRequest
	if err := decodeBodyMax(r, &req, maxPreviewBody); err != nil {
		writeError(w, r, err)
		return
	}
	p, err := s.Importer.Preview(r.Context(), userFrom(r), req.AccountId, req.Content, toMapping(req.Mapping))
	if err != nil {
		writeError(w, r, err)
		return
	}
	out := ImportPreview{
		Delimiter: ImportPreviewDelimiter(p.Delimiter), Sample: p.Sample, Lines: p.Lines, Skipped: p.Skipped,
		MappingComplete: toMapping(req.Mapping).Complete(), Rows: make([]ImportRow, 0, len(p.Rows)),
	}
	if out.Sample == nil {
		out.Sample = [][]string{}
	}
	for _, row := range p.Rows {
		ir := ImportRow{
			Line: row.Line, Key: row.Key, Date: openapi_types.Date{Time: row.Date}, Description: row.Description,
			Amount: Money(row.Amount.StringFixed(4)), Status: ImportRowStatus(row.Status),
		}
		if row.Err != "" {
			e := ImportRowError(row.Err)
			ir.Error = &e
		}
		if row.SuggestedCategory != uuid.Nil {
			id := row.SuggestedCategory
			ir.SuggestedCategoryId = &id
		}
		out.Rows = append(out.Rows, ir)
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *server) commitImport(w http.ResponseWriter, r *http.Request) {
	user, ok := s.writable(w, r)
	if !ok {
		return
	}
	var req ImportCommitRequest
	if err := decodeBodyMax(r, &req, maxCommitBody); err != nil {
		writeError(w, r, err)
		return
	}
	ds := make([]importer.Decision, len(req.Rows))
	for i, row := range req.Rows {
		amount, err := parseMoney("amount", row.Amount)
		if err != nil {
			writeError(w, r, err)
			return
		}
		ds[i] = importer.Decision{
			Key: row.Key, Date: row.Date.Time, Description: row.Description, Amount: amount,
			Category: optUUID(row.CategoryId), TransferAccount: optUUID(row.TransferAccountId), Envelope: optUUID(row.EnvelopeId),
		}
	}
	res, err := s.Importer.Commit(r.Context(), user, req.AccountId, toMapping(req.Mapping), ds)
	if err != nil {
		writeError(w, r, err)
		return
	}
	out := ImportResult{Created: res.Created, Existing: res.Existing, Failed: make([]struct {
		Detail string `json:"detail"`
		Key    string `json:"key"`
	}, len(res.Failed))}
	for i, f := range res.Failed {
		out.Failed[i].Key, out.Failed[i].Detail = f.Key, f.Err.Error()
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *server) getImportProfile(w http.ResponseWriter, r *http.Request) {
	account, err := uuidParam(chi.URLParam(r, "account_id"))
	if err != nil {
		writeError(w, r, err)
		return
	}
	m, ok, err := s.Importer.Profile(r.Context(), userFrom(r), account)
	if err != nil {
		writeError(w, r, err)
		return
	}
	out := ImportProfile{}
	if ok {
		c := fromMapping(m)
		out.Mapping = &c
	}
	writeJSON(w, http.StatusOK, out)
}
