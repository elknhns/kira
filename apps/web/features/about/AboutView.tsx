import type { ReactNode } from "react";
import Image from "next/image";
import { getLocale, getTranslations } from "next-intl/server";
import { Link } from "@/i18n/navigation";
import { ArrowRightIcon, WhatsAppIcon } from "@/components/icons";
import { LanguageToggle } from "@/components/nav/LanguageToggle";
import type { Locale } from "@/i18n/routing";

// Halaman pitch (portofolio): sama dengan desain landing page dan deck. Angka di bagian
// "Masalah" adalah kutipan statistik bersumber (bukan uang yang dihitung app); sumbernya di bawah.

const WHATSAPP = "6289636693644";
const GITHUB = "https://github.com/elknhns/kira";
const CASE_STUDY = `${GITHUB}/blob/main/docs/CASE_STUDY.md`;

const SOURCES = [
  "https://www.bps.go.id/id/news/2026/08/22/936",
  "https://ojk.go.id/id/berita-dan-kegiatan/siaran-pers/Pages/RDKB-November-2026.aspx",
  "https://katadata.co.id/digital/fintech/6afaa8e73315f/ojk-ungkap-51-kredit-macet-pinjol-berasal-dari-peminjam-usia-19-34-tahun",
  "https://nasional.kontan.co.id/news/bi-catat-porsi-konsumsi-rumah-tangga-naik-rasio-tabungan-turun",
  "https://www.bi.go.id/id/publikasi/ruang-media/news-release/Pages/sp_2824426.aspx",
  "https://www.bps.go.id/en/pressrelease/2026/08/31/2651/the-housing-backlog-declined--with-backlog-1-recorded-at-12-39-percent-and-backlog-2-at-24-03-percent-in-2026.html",
] as const;

type T = Awaited<ReturnType<typeof getTranslations<"About">>>;

const SECTION = "px-5 py-20 sm:px-8 md:py-28";
const INNER = "mx-auto flex w-full max-w-6xl flex-col gap-12";
const H2 = "max-w-4xl text-3xl font-extrabold leading-tight tracking-tight md:text-5xl";

/** Ganti kata "Kira" di copy dengan wordmark (alt "Kira", jadi pembaca layar tetap membaca katanya). */
function withLogo(text: string, dark = false, size = "1.05em"): ReactNode {
  const parts = text.split(/\bKira\b/);
  if (parts.length === 1) return text;
  return parts.flatMap((part, i) => i === 0 ? [part] : [
    <Image key={i} src={dark ? "/kira-wordmark-white.svg" : "/kira-wordmark.svg"} alt="Kira" width={39} height={20}
      className="inline-block w-auto align-baseline" style={{ height: size }} />,
    part,
  ]);
}

function Eyebrow({ children, dark = false }: { children: ReactNode; dark?: boolean }) {
  return (
    <p className={`text-xs font-bold uppercase tracking-[0.14em] md:text-sm ${dark ? "text-mint" : "text-primary"}`}>
      {children}
    </p>
  );
}

function SourceRef({ n, t, dark = false }: { n: number; t: T; dark?: boolean }) {
  return (
    <sup>
      <a href={`#src-${n}`} aria-label={t("sourceRef", { n })}
        className={`ml-0.5 font-bold no-underline ${dark ? "text-mint" : "text-primary"}`}>
        {n}
      </a>
    </sup>
  );
}

function Ctas({ t }: { t: T }) {
  const wa = `https://wa.me/${WHATSAPP}?text=${encodeURIComponent(t("whatsappMessage"))}`;
  return (
    <div className="flex flex-wrap gap-3">
      <Link href="/"
        className="inline-flex min-h-14 items-center gap-2.5 rounded-full bg-mint px-7 text-base font-extrabold text-hero hover:bg-[#99f6e4]">
        {t("openDemo")}
        <ArrowRightIcon width={18} height={18} strokeWidth={2.5} />
      </Link>
      <a href={wa} target="_blank" rel="noopener noreferrer" aria-label={t("contactLabel")}
        className="inline-flex min-h-14 items-center gap-2.5 rounded-full border-[1.5px] border-mint px-6 text-base font-bold text-white hover:bg-white/10">
        <WhatsAppIcon width={22} height={22} />
        {t("contact")}
      </a>
    </div>
  );
}

function Phone({ src, alt, priority = false }: { src: string; alt: string; priority?: boolean }) {
  return (
    <div className="w-full max-w-[280px] overflow-hidden rounded-[32px] border-8 border-[#0a2b27] bg-[#0a2b27]">
      {/* unoptimized: /_next/image belum tersedia di Vercel Services (404); JPG-nya sudah kecil (≤ 90 KB). */}
      <Image src={src} alt={alt} width={750} height={1300} priority={priority} unoptimized
        className="aspect-[750/1300] w-full rounded-[24px] object-cover object-top" />
    </div>
  );
}

export async function AboutView() {
  const t = await getTranslations("About");
  const locale = (await getLocale()) as Locale;

  const stats = [
    { value: t("statGapValue"), text: t("statGapText"), src: 1 },
    { value: t("statPinjolValue"), text: t("statPinjolText"), src: 2 },
    { value: t("statYoungValue"), text: t("statYoungText"), src: 3 },
    { value: t("statSavingsValue"), text: t("statSavingsText"), src: 4, dark: true },
  ];
  const more = [
    { key: "morePaylater", src: 2 },
    { key: "moreKpr", src: 5 },
    { key: "moreBacklog", src: 6 },
  ] as const;
  const pillars = [
    { title: t("pillarRecord"), text: t("pillarRecordText") },
    { title: t("pillarSimulate"), text: t("pillarSimulateText") },
    { title: t("pillarPlan"), text: t("pillarPlanText") },
    { title: t("pillarAsk"), text: t("pillarAskText"), next: true },
  ];
  const shots = [
    { src: "/about/home.jpg", alt: t("shotHome"), title: t("productHome"), text: t("productHomeText") },
    { src: "/about/simulate.jpg", alt: t("productSimulateAlt"), title: t("productSimulate"), text: t("productSimulateText") },
    { src: "/about/debts.jpg", alt: t("productDebtsAlt"), title: t("productDebts"), text: t("productDebtsText") },
  ];
  const metrics = [
    [t("metricWasm"), t("metricWasmText")],
    [t("metricFloats"), t("metricFloatsText")],
    [t("metricOnce"), t("metricOnceText")],
    [t("metricChecks"), t("metricChecksText")],
  ];
  const decisions = [
    [t("decEngine"), t("decEngineText")],
    [t("decLedger"), t("decLedgerText")],
    [t("decPreview"), t("decPreviewText")],
    [t("decContract"), t("decContractText")],
  ];
  const weeks = [
    { label: t("w12Label"), title: t("w12Title"), text: t("w12Text"), done: true },
    { label: t("w34Label"), title: t("w34Title"), text: t("w34Text"), done: true },
    { label: t("w56Label"), title: t("w56Title"), text: t("w56Text"), next: true },
    { label: t("w78Label"), title: t("w78Title"), text: t("w78Text") },
  ];

  // Landing didesain terang; tetap terang walau dark mode aktif.
  return (
    <div data-theme="light" className="bg-bg text-text">
      {/* Hero */}
      <header className="bg-hero px-5 pb-20 pt-6 text-white sm:px-8 md:pb-24 md:pt-10">
        <div className="mx-auto flex w-full max-w-6xl flex-col gap-14 md:gap-20">
          <div className="flex items-center justify-between gap-4">
            <Link href="/" aria-label={t("openDemoShort")}>
              <Image src="/kira-wordmark-white.svg" alt="Kira" width={78} height={40} priority />
            </Link>
            <nav aria-label={t("navLabel")} className="hidden gap-7 text-sm font-semibold md:flex">
              <a href="#problem" className="text-[#cfe9e4] hover:text-white">{t("navProblem")}</a>
              <a href="#product" className="text-[#cfe9e4] hover:text-white">{t("navProduct")}</a>
              <a href="#engineering" className="text-[#cfe9e4] hover:text-white">{t("navEngineering")}</a>
              <a href="#contact" className="text-[#cfe9e4] hover:text-white">{t("navContact")}</a>
            </nav>
            <LanguageToggle locale={locale} href="/about" dark />
          </div>
          <div className="flex flex-col items-center gap-14 md:flex-row md:items-center">
            <div className="flex min-w-0 flex-1 flex-col gap-7">
              <Eyebrow dark>{t("heroEyebrow")}</Eyebrow>
              <h1 className="text-[2.75rem] font-extrabold leading-[1.02] tracking-tight md:text-7xl">{t("heroTitle")}</h1>
              <p className="max-w-2xl text-lg leading-relaxed text-[#cfe9e4] md:text-xl">{withLogo(t("heroLead"), true)}</p>
              <Ctas t={t} />
              <p className="text-sm text-[#9fd3ca]">{t("heroNote")}</p>
            </div>
            <Phone src="/about/home.jpg" alt={t("shotHome")} priority />
          </div>
        </div>
      </header>

      <main>
        {/* Masalah */}
        <section id="problem" aria-labelledby="problem-title" className={SECTION}>
          <div className={INNER}>
            <div className="flex max-w-4xl flex-col gap-4">
              <Eyebrow>{t("problemEyebrow")}</Eyebrow>
              <h2 id="problem-title" className={H2}>{t("problemTitle")}</h2>
            </div>
            <ul className="grid gap-5 sm:grid-cols-2 lg:grid-cols-4">
              {stats.map((s) => (
                <li key={s.src} className={`flex flex-col gap-3.5 rounded-[24px] p-8 ${s.dark ? "bg-hero text-white" : "border border-line bg-surface"}`}>
                  <p className={`whitespace-nowrap text-5xl font-extrabold tracking-tight ${s.dark ? "text-mint" : "text-hero"}`}>{s.value}</p>
                  <p className={`text-base leading-relaxed ${s.dark ? "text-[#cfe9e4]" : ""}`}>
                    {s.text}<SourceRef n={s.src} t={t} dark={s.dark} />
                  </p>
                </li>
              ))}
            </ul>
            <ul className="flex flex-wrap gap-x-10 gap-y-3 border-t border-line pt-6 text-base text-muted">
              {more.map((m) => (
                <li key={m.key}>
                  {t.rich(m.key, { b: (c) => <strong className="text-text">{c}</strong> })}
                  <SourceRef n={m.src} t={t} />
                </li>
              ))}
            </ul>
          </div>
        </section>

        {/* Celah */}
        <section aria-labelledby="gap-title" className={`${SECTION} bg-surface`}>
          <div className="mx-auto flex w-full max-w-6xl flex-col gap-14 lg:flex-row lg:items-center">
            <div className="flex min-w-0 flex-1 flex-col gap-5">
              <Eyebrow>{t("gapEyebrow")}</Eyebrow>
              <h2 id="gap-title" className={H2}>{t("gapTitle")}</h2>
              <figure className="mt-3 rounded-[20px] bg-bg p-7">
                <blockquote className="text-xl font-medium leading-relaxed">{t("gapQuote")}</blockquote>
                <figcaption className="mt-3.5 text-sm font-semibold text-muted">{withLogo(t("gapQuoteBy"))}</figcaption>
              </figure>
            </div>
            <dl className="flex min-w-0 flex-1 flex-col gap-3.5">
              {([["gapTrackers", "gapTrackersText"], ["gapInvest", "gapInvestText"]] as const).map(([k, v]) => (
                <div key={k} className="flex flex-col gap-1 rounded-[20px] border border-line p-6 sm:flex-row sm:gap-5">
                  <dt className="text-sm font-bold text-muted sm:w-40 sm:shrink-0">{t(k)}</dt>
                  <dd className="text-base leading-relaxed">{t(v)}</dd>
                </div>
              ))}
              <div className="flex flex-col gap-2 rounded-[20px] bg-hero p-6 text-white sm:flex-row sm:items-center sm:gap-5">
                <dt className="flex items-center sm:w-40 sm:shrink-0">
                  <Image src="/kira-wordmark-white.svg" alt={t("gapKira")} width={86} height={44} />
                </dt>
                <dd className="text-base leading-relaxed">{t("gapKiraText")}</dd>
              </div>
            </dl>
          </div>
        </section>

        {/* Pilar */}
        <section id="product" aria-labelledby="pillars-title" className={SECTION}>
          <div className={INNER}>
            <div className="flex max-w-4xl flex-col gap-4">
              <Eyebrow>{withLogo(t("pillarsEyebrow"), false, "1.5em")}</Eyebrow>
              <h2 id="pillars-title" className={H2}>{t("pillarsTitle")}</h2>
              <p className="text-lg leading-relaxed text-muted">{t("pillarsLead")}</p>
            </div>
            <ul className="grid gap-5 sm:grid-cols-2 lg:grid-cols-4">
              {pillars.map((p) => (
                <li key={p.title} className={`flex flex-col gap-3.5 rounded-[24px] p-7 ${p.next ? "bg-hero text-white" : "border border-line bg-surface"}`}>
                  <span className={`self-start rounded-full px-2.5 py-1 text-xs font-bold ${p.next ? "bg-warn-bg text-warn-fg" : "bg-ok-bg text-ok-fg"}`}>
                    {p.next ? t("statusNext") : t("statusLive")}
                  </span>
                  <h3 className="text-xl font-extrabold">{withLogo(p.title, p.next)}</h3>
                  <p className={`text-base leading-relaxed ${p.next ? "text-[#cfe9e4]" : "text-muted"}`}>{p.text}</p>
                </li>
              ))}
            </ul>
          </div>
        </section>

        {/* Produk */}
        <section aria-labelledby="product-title" className={`${SECTION} bg-hero text-white`}>
          <div className={INNER}>
            <div className="flex max-w-4xl flex-col gap-4">
              <Eyebrow dark>{t("productEyebrow")}</Eyebrow>
              <h2 id="product-title" className={H2}>{t("productTitle")}</h2>
            </div>
            <ul className="grid gap-12 sm:grid-cols-3 sm:gap-10">
              {shots.map((s) => (
                <li key={s.src} className="flex flex-col items-center gap-5">
                  <Phone src={s.src} alt={s.alt} />
                  <div className="max-w-[280px] text-center">
                    <h3 className="text-lg font-extrabold">{s.title}</h3>
                    <p className="text-base leading-relaxed text-[#cfe9e4]">{s.text}</p>
                  </div>
                </li>
              ))}
            </ul>
          </div>
        </section>

        {/* Engineering */}
        <section id="engineering" aria-labelledby="eng-title" className={SECTION}>
          <div className={INNER}>
            <div className="flex max-w-4xl flex-col gap-4">
              <Eyebrow>{t("engEyebrow")}</Eyebrow>
              <h2 id="eng-title" className={H2}>{t("engTitle")}</h2>
            </div>
            <ul className="grid grid-cols-2 gap-4 lg:grid-cols-4">
              {metrics.map(([v, d]) => (
                <li key={v} className="rounded-[20px] border border-line bg-surface p-6">
                  <p className="text-3xl font-extrabold text-hero md:text-4xl">{v}</p>
                  <p className="mt-1.5 text-sm leading-snug text-muted">{d}</p>
                </li>
              ))}
            </ul>
            <ul className="grid gap-8 sm:grid-cols-2 lg:grid-cols-4">
              {decisions.map(([h, d]) => (
                <li key={h} className="flex flex-col gap-2.5">
                  <h3 className="text-lg font-extrabold">{h}</h3>
                  <p className="text-base leading-relaxed text-muted">{d}</p>
                </li>
              ))}
            </ul>
          </div>
        </section>

        {/* Arsitektur */}
        <section aria-labelledby="arch-title" className={`${SECTION} bg-surface`}>
          <div className={INNER}>
            <div className="flex max-w-4xl flex-col gap-4">
              <Eyebrow>{t("archEyebrow")}</Eyebrow>
              <h2 id="arch-title" className={H2}>{t("archTitle")}</h2>
              <p className="text-lg leading-relaxed text-muted">{t("archLead")}</p>
            </div>
            <div className="flex flex-col items-stretch gap-4 lg:flex-row">
              <ArchGroup label={t("archBrowser")} items={[[t("archUi"), t("archUiNote")], [t("archWorker"), t("archWorkerNote")]]} />
              <Arrow />
              <ArchGroup label={t("archVercel")} accent items={[[t("archWeb"), t("archWebNote")], [t("archApi"), t("archApiNote")]]} />
              <Arrow />
              <ArchGroup label={t("archData")} items={[[t("archDb"), t("archDbNote")], [t("archFeeds"), t("archFeedsNote")]]} />
            </div>
            <p className="text-sm leading-relaxed text-muted">
              Next.js 16 · React 19 · TypeScript · Tailwind 4 · visx · next-intl · Go · chi · pgx · sqlc · goose · OpenAPI · WebAssembly · Neon · Vercel Services · Playwright · axe
            </p>
          </div>
        </section>

        {/* Roadmap */}
        <section aria-labelledby="roadmap-title" className={SECTION}>
          <div className={INNER}>
            <div className="flex max-w-4xl flex-col gap-4">
              <Eyebrow>{t("roadmapEyebrow")}</Eyebrow>
              <h2 id="roadmap-title" className={H2}>{t("roadmapTitle")}</h2>
            </div>
            <ol className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
              {weeks.map((w) => (
                <li key={w.label} className={`flex flex-col gap-2 rounded-[20px] p-6 ${w.done ? "bg-hero text-white" : "border border-line bg-surface"}`}>
                  <p className={`text-sm font-bold ${w.done ? "text-mint" : w.next ? "text-warn-fg" : "text-muted"}`}>{w.label}</p>
                  <h3 className="text-lg font-extrabold">{withLogo(w.title, w.done)}</h3>
                  <p className={`text-base leading-relaxed ${w.done ? "text-[#cfe9e4]" : "text-muted"}`}>{w.text}</p>
                </li>
              ))}
            </ol>
          </div>
        </section>
      </main>

      {/* CTA + sumber */}
      <footer id="contact" className="bg-hero px-5 pb-14 pt-24 text-white sm:px-8 md:pt-28">
        <div className="mx-auto flex w-full max-w-6xl flex-col gap-16">
          <div className="flex max-w-4xl flex-col items-start gap-6">
            <Eyebrow dark>{t("ctaEyebrow")}</Eyebrow>
            <h2 className="text-4xl font-extrabold leading-[1.05] tracking-tight md:text-6xl">{t("ctaTitle")}</h2>
            <p className="text-lg leading-relaxed text-[#cfe9e4] md:text-xl">{withLogo(t("ctaLead"), true)}</p>
            <Ctas t={t} />
          </div>
          <div className="flex flex-col gap-3 border-t border-[#1f5a53] pt-8 text-sm leading-relaxed text-[#9fd3ca]">
            <h2 className="text-base font-bold text-white">{t("sourcesTitle")}</h2>
            <ol className="flex list-decimal flex-col gap-1.5 pl-5">
              {SOURCES.map((url, i) => (
                <li key={url} id={`src-${i + 1}`} className="scroll-mt-6">
                  {t(`src${i + 1}` as "src1")}{" "}
                  <a href={url} target="_blank" rel="noopener noreferrer" className="break-all text-mint underline">
                    {new URL(url).hostname.replace(/^www\./, "")}
                  </a>
                </li>
              ))}
            </ol>
            <div className="flex flex-wrap justify-between gap-4 pt-4">
              <p>{withLogo(t("disclaimer"), true, "1.2em")}</p>
              <p>© 2026 Elkana Hans Widersen · <a href={GITHUB} className="text-mint underline">{t("sourceCode")}</a> · <a href={CASE_STUDY} className="text-mint underline">{t("caseStudy")}</a></p>
            </div>
          </div>
        </div>
      </footer>
    </div>
  );
}

function ArchGroup({ label, items, accent = false }: { label: string; items: [string, string][]; accent?: boolean }) {
  return (
    <div className={`flex flex-1 flex-col gap-3 rounded-[20px] p-6 ${accent ? "border-[1.5px] border-primary bg-surface" : "border-[1.5px] border-line bg-bg"}`}>
      <p className={`text-xs font-bold uppercase tracking-[0.12em] ${accent ? "text-primary" : "text-muted"}`}>{label}</p>
      {items.map(([name, note], i) => {
        const strong = accent && i === 1;
        return (
          <div key={name} className={`rounded-[14px] p-4 ${strong ? "bg-hero text-white" : accent ? "bg-bg" : "border border-line bg-surface"}`}>
            <p className="font-bold">{name}</p>
            <p className={`text-sm ${strong ? "text-[#cfe9e4]" : "text-muted"}`}>{note}</p>
          </div>
        );
      })}
    </div>
  );
}

function Arrow() {
  return (
    <div className="flex items-center justify-center text-primary" aria-hidden>
      <ArrowRightIcon width={36} height={36} strokeWidth={2.2} className="rotate-90 lg:rotate-0" />
    </div>
  );
}
