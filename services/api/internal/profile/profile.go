// Package profile memegang pengaturan user (schema profile) dan onboarding user beta.
//
// Kartu modul
//
//   - Settings(user): bahasa, tanggal & nominal gaji, dan apakah onboarding selesai.
//     User tanpa baris = belum onboarding (Onboarded false), bukan error.
//   - Onboard(user, Onboarding): wizard 4 langkah dalam satu panggilan. Semua input divalidasi
//     dulu (ErrInvalid); baru setelah itu menulis lewat ledger & budget: akun pertama + jurnal
//     pembuka, akun "Gaji", amplop + budget 12 bulan, aturan "Gajian", lalu user_settings.
//     Setiap langkah get-or-create (kunci alami: nama akun/amplop/aturan, idempotency key jurnal),
//     jadi panggilan ulang setelah gagal di tengah tidak membuat duplikat.
//   - Tidak menulis schema ledger/budget sendiri; selalu lewat modulnya.
package profile

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"

	"kira/services/api/internal/budget"
	"kira/services/api/internal/ledger"
	"kira/services/api/internal/profile/store"
)

var ErrInvalid = errors.New("profile: onboarding tidak valid")

// Jenis akun pertama: penerima gaji, jadi hanya aset. Kartu kredit & paylater ditambah dari halaman Akun.
var firstAccountSubtypes = map[string]bool{"bank": true, "ewallet": true}

const (
	maxEnvelopes = 20
	budgetMonths = 12 // budget bulanan dipasang untuk bulan ini + 11 bulan ke depan
	salaryIncome = "Gaji"
	payrollRule  = "Gajian"
)

type Profile struct {
	q      *store.Queries
	ledger *ledger.Ledger
	budget *budget.Budget
	now    func() time.Time
}

func New(db store.DBTX, l *ledger.Ledger, b *budget.Budget) *Profile {
	return &Profile{q: store.New(db), ledger: l, budget: b, now: time.Now}
}

type Settings struct {
	Locale         string
	PaydayDay      *int16
	ExpectedIncome *decimal.Decimal
	Onboarded      bool
}

func (p *Profile) Settings(ctx context.Context, user uuid.UUID) (Settings, error) {
	row, err := p.q.GetSettings(ctx, user)
	if errors.Is(err, pgx.ErrNoRows) {
		return Settings{Locale: "id"}, nil
	}
	if err != nil {
		return Settings{}, err
	}
	out := Settings{Locale: row.Locale, PaydayDay: row.PaydayDay, Onboarded: row.OnboardedAt != nil}
	if row.ExpectedIncome.Valid {
		out.ExpectedIncome = &row.ExpectedIncome.Decimal
	}
	return out, nil
}

// NextPayday: tanggal gajian berikutnya (hari ini termasuk). Tanggal 31 di bulan pendek
// jatuh di hari terakhir bulan itu.
func NextPayday(day int16, today time.Time) time.Time {
	at := func(y int, m time.Month) time.Time {
		last := time.Date(y, m+1, 0, 0, 0, 0, 0, time.UTC).Day()
		return time.Date(y, m, min(int(day), last), 0, 0, 0, 0, time.UTC)
	}
	d := at(today.Year(), today.Month())
	if d.Before(today) {
		d = at(today.Year(), today.Month()+1)
	}
	return d
}

type FirstAccount struct {
	Name     string
	Subtype  string          // bank | ewallet
	Balance  decimal.Decimal // saldo saat ini, ≥ 0
	OnBudget bool
}

// EnvelopePlan: tepat satu dari Monthly (budget per bulan) atau Pct (persen gaji) terisi.
type EnvelopePlan struct {
	Name    string
	Kind    ledger.EnvelopeKind // spending | goal
	Monthly *decimal.Decimal
	Pct     *decimal.Decimal
}

type Onboarding struct {
	Locale    string
	Account   FirstAccount
	PaydayDay int16
	Income    decimal.Decimal // gaji bersih per bulan, > 0
	Envelopes []EnvelopePlan
}

func invalid(format string, a ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalid, fmt.Sprintf(format, a...))
}

func validName(s string) bool {
	n := utf8.RuneCountInString(strings.TrimSpace(s))
	return n >= 1 && n <= 60
}

func validate(o Onboarding) error {
	if o.Locale != "id" && o.Locale != "en" {
		return invalid("bahasa harus id atau en")
	}
	a := o.Account
	if !validName(a.Name) {
		return invalid("nama akun 1–60 karakter")
	}
	if !firstAccountSubtypes[a.Subtype] {
		return invalid("akun pertama harus bank atau e-wallet")
	}
	if a.Balance.IsNegative() {
		return invalid("saldo tidak boleh negatif")
	}
	if o.PaydayDay < 1 || o.PaydayDay > 31 {
		return invalid("tanggal gajian 1–31")
	}
	if !o.Income.IsPositive() {
		return invalid("gaji harus lebih dari 0")
	}
	if len(o.Envelopes) > maxEnvelopes {
		return invalid("maksimal %d amplop", maxEnvelopes)
	}
	if len(o.Envelopes) > 0 && !a.OnBudget {
		return invalid("amplop butuh akun on-budget")
	}
	seen := map[string]bool{}
	pct := decimal.Zero
	for i, e := range o.Envelopes {
		if !validName(e.Name) {
			return invalid("amplop %d: nama 1–60 karakter", i+1)
		}
		key := strings.ToLower(strings.TrimSpace(e.Name))
		if seen[key] {
			return invalid("amplop %q dobel", e.Name)
		}
		seen[key] = true
		if e.Kind != ledger.EnvelopeSpending && e.Kind != ledger.EnvelopeGoal {
			return invalid("amplop %d: jenis harus spending atau goal", i+1)
		}
		switch {
		case (e.Monthly == nil) == (e.Pct == nil):
			return invalid("amplop %d: isi budget bulanan atau persen gaji, salah satu", i+1)
		case e.Monthly != nil && !e.Monthly.IsPositive():
			return invalid("amplop %d: budget harus lebih dari 0", i+1)
		case e.Pct != nil && (!e.Pct.IsPositive() || e.Pct.GreaterThan(decimal.NewFromInt(100))):
			return invalid("amplop %d: persen di antara 0 dan 100", i+1)
		case e.Pct != nil:
			pct = pct.Add(*e.Pct)
		}
	}
	if pct.GreaterThan(decimal.NewFromInt(100)) {
		return invalid("total persen melebihi 100")
	}
	return nil
}

type categoryDef struct {
	name    string
	kind    ledger.AccountType
	subtype string
}

// Kategori bawaan supaya form catat transaksi langsung terpakai; nama mengikuti bahasa wizard
// (data milik user, bukan teks UI). CreateCategory get-or-create per nama, jadi aman diulang.
var defaultCategories = map[string][]categoryDef{
	"id": {
		{"Makan", ledger.Expense, "food"}, {"Transport", ledger.Expense, "transport"}, {"Belanja", ledger.Expense, "shopping"},
		{"Tagihan & utilitas", ledger.Expense, "utilities"}, {"Kesehatan", ledger.Expense, "health"},
		{"Hiburan", ledger.Expense, "entertainment"}, {"Lainnya", ledger.Expense, "other"},
		{"Bonus & THR", ledger.Income, "thr"}, {"Pemasukan lain", ledger.Income, "other_income"},
	},
	"en": {
		{"Food", ledger.Expense, "food"}, {"Transport", ledger.Expense, "transport"}, {"Shopping", ledger.Expense, "shopping"},
		{"Bills & utilities", ledger.Expense, "utilities"}, {"Health", ledger.Expense, "health"},
		{"Entertainment", ledger.Expense, "entertainment"}, {"Other", ledger.Expense, "other"},
		{"Bonus & THR", ledger.Income, "thr"}, {"Other income", ledger.Income, "other_income"},
	},
}

// Onboard menjalankan wizard. Aman dipanggil ulang (lihat kartu modul).
func (p *Profile) Onboard(ctx context.Context, user uuid.UUID, o Onboarding) error {
	o.Account.Name = strings.TrimSpace(o.Account.Name)
	if err := validate(o); err != nil {
		return err
	}
	today := p.now()

	account, err := p.account(ctx, user, ledger.NewAccount{Name: o.Account.Name, Type: ledger.Asset, Subtype: o.Account.Subtype, Currency: "IDR", OnBudget: o.Account.OnBudget})
	if err != nil {
		return err
	}
	if o.Account.Balance.IsPositive() {
		if err := p.ledger.PostOpening(ctx, user, account, ledger.Asset, "IDR", o.Account.Balance, today); err != nil {
			return fmt.Errorf("profile: jurnal pembuka: %w", err)
		}
	}
	salary, err := p.account(ctx, user, ledger.NewAccount{Name: salaryIncome, Type: ledger.Income, Subtype: "salary", Currency: "IDR"})
	if err != nil {
		return err
	}

	for _, c := range defaultCategories[o.Locale] {
		if _, err := p.ledger.CreateCategory(ctx, user, c.name, c.kind, c.subtype); err != nil {
			return fmt.Errorf("profile: kategori bawaan: %w", err)
		}
	}
	if err := p.envelopesAndRule(ctx, user, salary, o, today); err != nil {
		return err
	}
	return p.q.CompleteOnboarding(ctx, store.CompleteOnboardingParams{
		UserID: user, Locale: o.Locale, PaydayDay: &o.PaydayDay, ExpectedIncome: decimal.NewNullDecimal(o.Income),
	})
}

func (p *Profile) envelopesAndRule(ctx context.Context, user, salary uuid.UUID, o Onboarding, today time.Time) error {
	if len(o.Envelopes) == 0 {
		return nil
	}
	existing, err := p.ledger.Envelopes(ctx, user)
	if err != nil {
		return err
	}
	byName := map[string]uuid.UUID{}
	for _, e := range existing {
		byName[strings.ToLower(e.Name)] = e.ID
	}
	var actions []budget.Action
	funded := false
	for i, e := range o.Envelopes {
		name := strings.TrimSpace(e.Name)
		id, ok := byName[strings.ToLower(name)]
		if !ok {
			if id, err = p.ledger.CreateEnvelope(ctx, user, name, e.Kind, int32(i+1)); err != nil {
				return fmt.Errorf("profile: amplop %q: %w", name, err)
			}
		}
		if e.Monthly != nil {
			for m := range budgetMonths {
				if err := p.budget.SetBudget(ctx, user, id, today.AddDate(0, m, 0), *e.Monthly); err != nil {
					return err
				}
			}
			funded = true
		} else {
			actions = append(actions, budget.Action{Type: budget.AllocatePct, Envelope: id, Pct: *e.Pct})
		}
	}
	if funded {
		// Gaji di paruh kedua bulan membiayai budget bulan depan (pola gajian tanggal 25).
		offset := 0
		if o.PaydayDay > 15 {
			offset = 1
		}
		actions = append([]budget.Action{{Type: budget.FundBudgets, MonthOffset: offset}}, actions...)
	}

	rules, err := p.budget.Rules(ctx, user)
	if err != nil {
		return err
	}
	for _, r := range rules {
		if r.Name == payrollRule {
			return nil // sudah dibuat di percobaan sebelumnya
		}
	}
	if _, err := p.budget.CreateRule(ctx, user, payrollRule, salary, actions); err != nil {
		return fmt.Errorf("profile: aturan gajian: %w", err)
	}
	return nil
}

// account mencari akun dengan jenis & nama yang sama, atau membuatnya.
func (p *Profile) account(ctx context.Context, user uuid.UUID, a ledger.NewAccount) (uuid.UUID, error) {
	accs, err := p.ledger.Accounts(ctx, user, a.Type)
	if err != nil {
		return uuid.Nil, err
	}
	for _, x := range accs {
		if strings.EqualFold(x.Name, a.Name) {
			return x.ID, nil
		}
	}
	id, err := p.ledger.CreateAccount(ctx, user, a)
	if err != nil {
		return uuid.Nil, fmt.Errorf("profile: akun %q: %w", a.Name, err)
	}
	return id, nil
}
