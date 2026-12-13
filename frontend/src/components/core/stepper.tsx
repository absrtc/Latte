import type { ReactNode } from "react";
import { motion } from "motion/react";
import RollingNumber from "./rolling-number";
import { LuChevronDown, LuChevronUp } from "react-icons/lu";
import { surface } from "./button";

type Props = {
  value: number;
  min: number;
  max: number;
  step?: number;
  onChange: (v: number) => void;
  format?: (v: number) => ReactNode;
  disabled?: boolean;
  editable?: boolean;
};

export default function Stepper({ value, min, max, step = 1, onChange, format, disabled = false, editable = false }: Props) {

  const set = (v: number) => onChange(Math.min(max, Math.max(min, Math.round(v * 100) / 100)));
  const arrow =
    "grid h-full w-5 cursor-pointer place-items-center text-white/60 transition-colors hover:text-white disabled:cursor-default disabled:opacity-30";

  return (
    <div
      className={`${surface} flex h-8 flex-row items-center border-white/10 bg-white/[0.07] pl-2 ${disabled ? "opacity-40" : ""}`}
      onWheel={(e) => !disabled && set(value + (e.deltaY < 0 ? step : -step))}
    >
      <RollingNumber
        value={value}
        format={format}
        editable={editable}
        min={min}
        max={max}
        onChange={onChange}
        disabled={disabled}
      />
      <motion.button whileTap={{ y: -2, scale: 0.85 }} className={arrow} disabled={disabled || value >= max} onClick={() => set(value + step)}>
        <LuChevronUp />
      </motion.button>
      <motion.button
        whileTap={{ y: 2, scale: 0.85 }}
        className={`${arrow} mr-1`}
        disabled={disabled || value <= min}
        onClick={() => set(value - step)}
      >
        <LuChevronDown />
      </motion.button>
    </div>
  );
}
