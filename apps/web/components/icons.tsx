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
