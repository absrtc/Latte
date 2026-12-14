import { useId, type ReactNode } from "react";
import { motion } from "motion/react";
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
  const id = useId();
  return (
    <div className={`flex flex-row gap-1 ${stretch ? "flex-1" : ""} ${disabled ? "pointer-events-none opacity-40" : ""}`}>
      {values.map((v) => (
        <button
          key={v}
          onClick={() => onChange(v)}
          className={`${surface} relative flex h-8 min-w-7 ${stretch ? "flex-1" : ""} cursor-pointer flex-row items-center justify-center gap-1.5 border-white/10 bg-white/[0.07] px-2 transition-colors ${
            v === value ? "" : "hover:bg-white/[0.12]"
          }`}
        >
          {v === value && (
            <motion.span
              layoutId={`choice-${id}`}
              className={`${surface} absolute -inset-px border-sky-300/30 bg-sky-600`}
              transition={{ type: "spring", stiffness: 500, damping: 38 }}
            />
          )}
          <span className="relative flex flex-row items-center gap-1.5">{labels?.[String(v)] ?? v}</span>
        </button>
      ))}
    </div>
  );
}
