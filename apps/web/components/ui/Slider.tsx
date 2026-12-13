"use client";

import { useId } from "react";

/**
 * Slider native (input range): bisa digeser dengan jari, panah keyboard, dan dibaca screen
 * reader (aria-valuetext memakai teks yang sama dengan yang terlihat).
 */
export function Slider({ label, valueText, hint, value, min, max, step, onChange }: {
  label: string;
  valueText: string;
  hint?: string;
  value: number;
  min: number;
  max: number;
  step: number;
  onChange: (value: number) => void;
}) {
  const id = useId();
  return (
    <div className="flex flex-col gap-1">
      <div className="flex items-baseline justify-between gap-3">
        <label htmlFor={id} className="text-sm font-semibold">{label}</label>
        <output htmlFor={id} className="tabular text-sm font-bold text-primary">{valueText}</output>
      </div>
      <input
        id={id}
        type="range"
        min={min}
        max={max}
        step={step}
        value={value}
        aria-valuetext={valueText}
        aria-describedby={hint ? `${id}-hint` : undefined}
        onChange={(e) => onChange(Number(e.currentTarget.value))}
        className="h-11 w-full cursor-pointer touch-pan-y accent-primary"
      />
      {hint && <p id={`${id}-hint`} className="text-xs leading-relaxed text-muted">{hint}</p>}
    </div>
  );
}
