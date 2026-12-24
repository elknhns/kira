/**
 * Klien Better Auth + passkey (~17 KB) dimuat saat dibutuhkan. Dipakai komponen di AppShell: impor
 * langsung dari ./client membuat setiap halaman, termasuk mode demo, ikut memuatnya (budget JS di perf/).
 */
export const loadAuthClient = () => import("./client").then((m) => m.authClient);
