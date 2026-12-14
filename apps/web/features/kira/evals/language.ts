// Deteksi bahasa jawaban untuk eval (id vs en) dari kata fungsi yang sering muncul.
// Sengaja sederhana: jawaban Kira pendek dan hanya dua bahasa.

const ID = new Set(["yang", "dan", "di", "ke", "dari", "untuk", "kamu", "ini", "itu", "dengan", "tidak", "bisa", "akan", "sudah", "kalau", "juga", "ada", "atau", "per", "bulan", "tahun", "tujuan", "dana", "masih", "jadi", "sekitar", "aku", "saya", "belum"]);
const EN = new Set(["the", "and", "to", "of", "your", "you", "is", "in", "with", "for", "it", "this", "that", "can", "will", "would", "if", "are", "month", "year", "goal", "funds", "still", "about", "by", "not", "be", "my", "i"]);

export function detectLanguage(text: string): "id" | "en" | "unknown" {
  let id = 0;
  let en = 0;
  for (const w of text.toLowerCase().match(/[a-z]+/g) ?? []) {
    if (ID.has(w)) id++;
    if (EN.has(w)) en++;
  }
  if (id + en < 3) return "unknown";
  return id > en ? "id" : en > id ? "en" : "unknown";
}
