/** Kontak pengelola Kira: dipakai halaman Tentang dan halaman Privasi (permintaan data UU PDP). */
export const OWNER_NAME = "Elkana Hans Widersen";
export const WHATSAPP = "6289636693644";

export function whatsappUrl(message: string): string {
  return `https://wa.me/${WHATSAPP}?text=${encodeURIComponent(message)}`;
}
