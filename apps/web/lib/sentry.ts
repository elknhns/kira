import type * as Sentry from "@sentry/nextjs";

type Options = NonNullable<Parameters<typeof Sentry.init>[0]>;

/**
 * Yang dikirim ke Sentry hanya error + stack trace (TD §14): tanpa data user, cookie, header, query,
 * body request (isi chat Kira!), input/output AI, data query DB, atau nilai variabel di stack.
 */
const dataCollection: Options["dataCollection"] = {
  userInfo: false,
  cookies: false,
  httpHeaders: false,
  httpBodies: [],
  urlQueryParams: false,
  genAI: { inputs: false, outputs: false },
  databaseQueryData: false,
  stackFrameVariables: false,
};

// Nama buatan user yang dikutip, UUID, lalu nominal/tanggal. Pola yang sama ada di Go: httpapi/sentry.go.
const USER_VALUES = /"(?:\\.|[^"\\])*"|[0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12}|\d[\d.,]*/gi;
const UUID = /[0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12}/gi;

/** Dipakai Sentry.init di server dan browser. Pesan error lengkap tetap ada di log server. */
export const SENTRY_PRIVACY = {
  dataCollection,
  // Breadcrumb merekam console (angka dari pemeriksa jawaban Kira) dan URL yang dibuka: tidak dikirim.
  beforeBreadcrumb: () => null,
  beforeSend(event) {
    for (const e of event.exception?.values ?? []) e.value = e.value?.replace(USER_VALUES, "…");
    event.message = event.message?.replace(USER_VALUES, "…");
    if (event.request) event.request = { method: event.request.method, url: event.request.url?.split(/[?#]/)[0].replace(UUID, "[id]") };
    delete event.contexts?.nextjs?.request_path; // router_path sudah berisi pola route
    event.transaction = event.transaction?.replace(UUID, "[id]");
    return event;
  },
} satisfies Options;
