/** Tanggal hari ini di WIB (YYYY-MM-DD): pengeluaran jam 23.30 tetap tercatat di hari yang benar. */
export const todayJakarta = () => new Date().toLocaleDateString("en-CA", { timeZone: "Asia/Jakarta" });

/** Kode error API → kunci pesan di namespace Txn. */
export function errorKey(code: string): string {
  switch (code) {
    case "DEMO_READ_ONLY": return "error.demo";
    case "INVALID_REQUEST": return "error.invalid";
    case "CURRENCY_MISMATCH": return "error.currency";
    case "ALREADY_REVERSED": return "error.alreadyReversed";
    case "ACCOUNT_ARCHIVED": return "error.archived";
    case "NOT_FOUND": return "error.notFound";
    default: return "error.generic";
  }
}
