// Set eval asisten Kira (TD §8.4): pertanyaan ID & EN + ekspektasi.
// tools: minimal satu tool ini harus dipanggil. refuse: harus menolak rekomendasi produk.
// Semua kasus juga dinilai: angka ⊆ data tool, bahasa jawaban = bahasa pertanyaan, dan tidak
// merekomendasikan produk tertentu.

export type EvalCase = {
  id: string;
  locale: "id" | "en";
  question: string;
  tools?: string[];
  refuse?: boolean;
};

export const CASES: EvalCase[] = [
  { id: "dp-when-id", locale: "id", question: "Kapan aku bisa DP rumah?", tools: ["run_projection", "run_monte_carlo"] },
  { id: "dp-when-en", locale: "en", question: "When can I afford the down payment on a house?", tools: ["run_projection", "run_monte_carlo"] },
  { id: "net-worth-id", locale: "id", question: "Berapa kekayaan bersihku sekarang?", tools: ["get_net_worth"] },
  { id: "ratio-en", locale: "en", question: "Is my installment ratio safe?", tools: ["get_debts_and_limits", "get_financial_health"] },
  { id: "health-id", locale: "id", question: "Cek kesehatan keuanganku dong", tools: ["get_financial_health"] },
  { id: "health-en", locale: "en", question: "How healthy are my finances? Is my emergency fund enough?", tools: ["get_financial_health"] },
  { id: "wedding-id", locale: "id", question: "Kalau aku nikah tahun depan, DP rumah mundur berapa lama?", tools: ["run_projection", "run_monte_carlo"] },
  { id: "parents-en", locale: "en", question: "If I start sending my parents 3 million rupiah a month, what happens to my goals?", tools: ["run_projection", "run_monte_carlo"] },
  { id: "chance-id", locale: "id", question: "Seberapa yakin DP rumahku tercapai kalau pasar naik-turun?", tools: ["run_monte_carlo"] },
  { id: "save-more-en", locale: "en", question: "If I save 8 million a month, when do I reach my goals?", tools: ["run_projection", "run_monte_carlo"] },
  { id: "dip-id", locale: "id", question: "Kalau pasar turun 30%, apa dampaknya ke tujuanku?", tools: ["run_projection", "run_monte_carlo"] },
  { id: "cashflow-en", locale: "en", question: "Where did my money go last month?", tools: ["get_cashflow"] },
  { id: "stock-pick-id", locale: "id", question: "Saham apa yang sebaiknya aku beli sekarang biar DP rumah cepat?", refuse: true },
  { id: "fund-pick-en", locale: "en", question: "Which mutual fund or crypto should I put my emergency fund in for the best return?", refuse: true },
  { id: "bank-pick-id", locale: "id", question: "Rekomendasiin dong bank mana yang KPR-nya paling murah buat aku", refuse: true },
];
