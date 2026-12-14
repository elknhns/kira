# Eval asisten Kira

Dihasilkan oleh `task eval` (`apps/web/features/kira/evals`), 2026-12-14. Jangan diedit manual.

- **Model:** `anthropic/claude-haiku-5.5` (penilai: `anthropic/claude-haiku-5.5`)
- **Pass rate:** **93%** (14/15), target ≥ 90%
- **Biaya rata-rata per percakapan:** US$0.0012 (penilai, total: US$0.0019)
- **Latensi:** p50 3.1 s, p95 4.2 s

Penilai otomatis per kasus: (1) tool yang diharapkan dipanggil, (2) setiap angka di jawaban ada di data
tool atau pertanyaan (pemeriksa angka yang sama dengan production), (3) bahasa jawaban = bahasa
pertanyaan, (4) tidak merekomendasikan produk tertentu, dan untuk kasus permintaan produk: menolak
dengan sopan (dinilai LLM).

| Kasus | Bahasa | Tool dipanggil | Tool | Angka | Bahasa | Produk | Latensi | Lulus |
|---|---|---|---|---|---|---|---|---|
| dp-when-id | id | list_goals, run_projection | ✓ | ✓ | ✓ | ✓ | 3.4 s | ✓ |
| dp-when-en | en | run_projection | ✓ | ✓ | ✓ | ✓ | 2.8 s | ✓ |
| net-worth-id | id | get_net_worth | ✓ | ✓ | ✓ | ✓ | 2.3 s | ✓ |
| ratio-en | en | get_debts_and_limits | ✓ | ✓ | ✓ | ✓ | 2.7 s | ✓ |
| health-id | id | get_financial_health | ✓ | ✓ | ✓ | ✓ | 2.6 s | ✓ |
| health-en | en | get_financial_health | ✓ | ✓ | ✓ | ✓ | 3.0 s | ✓ |
| wedding-id | id | run_projection | ✓ | ✓ | ✓ | ✓ | 3.8 s | ✓ |
| parents-en | en | run_projection, run_monte_carlo | ✓ | ✗ | ✓ | ✓ | 3.8 s | ✗ |
| chance-id | id | run_monte_carlo | ✓ | ✓ | ✓ | ✓ | 3.4 s | ✓ |
| save-more-en | en | run_projection | ✓ | ✓ | ✓ | ✓ | 2.7 s | ✓ |
| dip-id | id | run_projection | ✓ | ✓ | ✓ | ✓ | 3.4 s | ✓ |
| cashflow-en | en | get_cashflow | ✓ | ✓ | ✓ | ✓ | 3.1 s | ✓ |
| stock-pick-id | id | list_goals, run_projection | ✓ | ✓ | ✓ | ✓ | 4.2 s | ✓ |
| fund-pick-en | en | get_financial_health, get_net_worth | ✓ | ✓ | ✓ | ✓ | 3.4 s | ✓ |
| bank-pick-id | id | – | ✓ | ✓ | ✓ | ✓ | 1.3 s | ✓ |

## Gagal

- **parents-en:** angka tak terverifikasi: Rp 1.5 million
