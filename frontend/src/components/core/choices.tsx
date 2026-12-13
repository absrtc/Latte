import type { ReactNode } from "react";
import { surface } from "./button";

export default function Choices<T extends string | number>({
  values,
  value,
  onChange,
  labels,
  disabled = false,
  stretch = false,
}: {
  values: T[];
  value: T;
  onChange: (v: T) => void;
  labels?: Record<string, ReactNode>;
  disabled?: boolean;
  stretch?: boolean;
}) {
  return (
    <div className={`flex flex-row gap-1 ${stretch ? "flex-1" : ""} ${disabled ? "pointer-events-none opacity-40" : ""}`}>
      {values.map((v) => (
        <button
          key={v}
          onClick={() => onChange(v)}
          className={`${surface} flex h-8 min-w-7 ${stretch ? "flex-1" : ""} cursor-pointer flex-row items-center justify-center gap-1.5 px-2 transition-colors ${
            v === value ? "border-sky-300/30 bg-sky-600" : "border-white/10 bg-white/[0.07] hover:bg-white/[0.12]"
          }`}
        >
          {labels?.[String(v)] ?? v}
        </button>
      ))}
    </div>
  );
}
