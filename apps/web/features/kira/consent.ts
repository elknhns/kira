/** Persetujuan AI disimpan per perangkat di localStorage. */
export const CONSENT_KEY = "kira.ai.consent.v1";

/** Dijalankan inline sebelum kartu persetujuan dipaint (lihat assistant/page.tsx dan globals.css). */
export const CONSENT_SCRIPT = `try{if(localStorage.getItem("${CONSENT_KEY}")==="yes")document.documentElement.dataset.aiConsent="yes"}catch(e){}`;
