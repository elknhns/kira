import type * as Sentry from "@sentry/nextjs";

type Options = NonNullable<Parameters<typeof Sentry.init>[0]>;

/**
 * Yang dikirim ke Sentry hanya error + stack trace (TD §14): tanpa data user, cookie, header, query,
 * body request (isi chat Kira!), input/output AI, data query DB, atau nilai variabel di stack.
 */
export const SENTRY_DATA_COLLECTION: Options["dataCollection"] = {
  userInfo: false,
  cookies: false,
  httpHeaders: false,
  httpBodies: [],
  urlQueryParams: false,
  genAI: { inputs: false, outputs: false },
  databaseQueryData: false,
  stackFrameVariables: false,
};
