// Ikon garis sederhana (24×24, stroke currentColor). Dekoratif: selalu aria-hidden,
// label teks ada di elemen induknya.
import type { SVGProps } from "react";

type IconProps = SVGProps<SVGSVGElement>;

function Base({ children, ...props }: IconProps) {
  return (
    <svg viewBox="0 0 24 24" width={24} height={24} fill="none" stroke="currentColor" strokeWidth={1.8}
      strokeLinecap="round" strokeLinejoin="round" aria-hidden focusable="false" {...props}>
      {children}
    </svg>
  );
}

export const HomeIcon = (p: IconProps) => (
  <Base {...p}><path d="M4 10.5 12 4l8 6.5V20a1 1 0 0 1-1 1h-4.5v-6h-5v6H5a1 1 0 0 1-1-1z" /></Base>
);
export const CardIcon = (p: IconProps) => (
  <Base {...p}><rect x="3" y="5.5" width="18" height="13" rx="2.5" /><path d="M3 10h18M7 14.5h4" /></Base>
);
export const ChartIcon = (p: IconProps) => (
  <Base {...p}><path d="M4 19h16" /><path d="m5 15 4.5-5 4 3L19 7" /></Base>
);
export const EnvelopeIcon = (p: IconProps) => (
  <Base {...p}><rect x="3" y="5.5" width="18" height="13" rx="2" /><path d="m3.5 6.5 8.5 7 8.5-7" /></Base>
);
export const ChevronLeftIcon = (p: IconProps) => (
  <Base {...p}><path d="m15 5-7 7 7 7" /></Base>
);
export const ChevronRightIcon = (p: IconProps) => (
  <Base {...p}><path d="m9 5 7 7-7 7" /></Base>
);

/** Bintang 4 sudut dari logo Kira (titik huruf i), diisi penuh. */
export const SparkleIcon = (p: IconProps) => (
  <svg viewBox="0 0 24 24" width={24} height={24} fill="currentColor" aria-hidden focusable="false" {...p}>
    <path d="M12 2C14.7 9.3 14.7 9.3 22 12C14.7 14.7 14.7 14.7 12 22C9.3 14.7 9.3 14.7 2 12C9.3 9.3 9.3 9.3 12 2Z" />
  </svg>
);

/** Logo WhatsApp (isi, bukan garis). Dekoratif: label ada di tautan induknya. */
export const WhatsAppIcon = (p: IconProps) => (
  <svg viewBox="0 0 24 24" width={24} height={24} fill="currentColor" aria-hidden focusable="false" {...p}>
    <path d="M12 2a10 10 0 0 0-8.6 15.1L2 22l5-1.3A10 10 0 1 0 12 2zm0 18.2a8.2 8.2 0 0 1-4.2-1.2l-.3-.2-3 .8.8-2.9-.2-.3A8.2 8.2 0 1 1 12 20.2z" />
    <path d="M16.5 14.2c-.2-.1-1.5-.7-1.7-.8-.2-.1-.4-.1-.6.1l-.8 1c-.1.2-.3.2-.5.1a6.7 6.7 0 0 1-3.3-2.9c-.1-.2 0-.4.1-.5l.4-.5.3-.4v-.5l-.8-1.8c-.2-.5-.4-.4-.6-.4h-.5a1 1 0 0 0-.7.3 2.9 2.9 0 0 0-.9 2.2c0 1.3.9 2.5 1 2.7.1.2 1.8 2.8 4.4 3.9 1.6.7 2.3.8 3.1.6.5-.1 1.5-.6 1.7-1.2.2-.6.2-1.1.1-1.2l-.4-.2z" />
  </svg>
);

export const ArrowRightIcon = (p: IconProps) => (
  <Base {...p}><path d="M5 12h14M13 6l6 6-6 6" /></Base>
);

export const SunIcon = (p: IconProps) => (
  <Base {...p}>
    <circle cx="12" cy="12" r="4" />
    <path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4" />
  </Base>
);

export const MoonIcon = (p: IconProps) => (
  <Base {...p}>
    <path d="M20 14.5A8 8 0 0 1 9.5 4a8 8 0 1 0 10.5 10.5Z" />
  </Base>
);

export const MonitorIcon = (p: IconProps) => (
  <Base {...p}>
    <rect x="3" y="4" width="18" height="12" rx="2" />
    <path d="M8 20h8M12 16v4" />
  </Base>
);
export const ChatIcon = (p: IconProps) => (
  <Base {...p}><path d="M5 18.5 3.5 21l.5-4A8 8 0 1 1 7.5 19.3z" /><path d="M8.5 11h7M8.5 14h4" /></Base>
);
export const ThumbUpIcon = (p: IconProps) => (
  <Base {...p}><path d="M7 10v10H4V10zM7 10l4-6.5c1.4 0 2.3 1.2 2 2.5l-.8 3.5H19a2 2 0 0 1 2 2.3l-1.2 6.5A2 2 0 0 1 17.8 20H7" /></Base>
);
export const ThumbDownIcon = (p: IconProps) => (
  <Base {...p}><path d="M17 14V4h3v10zM17 14l-4 6.5c-1.4 0-2.3-1.2-2-2.5l.8-3.5H5a2 2 0 0 1-2-2.3l1.2-6.5A2 2 0 0 1 6.2 4H17" /></Base>
);
