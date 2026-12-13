import { useRef, useState, type ReactNode } from "react";
import { AnimatePresence, motion } from "motion/react";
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
  const [text, setText] = useState<string | null>(null);
  const last = useRef(value);
  const dir = value >= last.current ? 1 : -1;
  last.current = value;

  const set = (v: number) => onChange(Math.min(max, Math.max(min, Math.round(v * 100) / 100)));
  const arrow =
    "grid h-full w-5 cursor-pointer place-items-center text-white/60 transition-colors hover:text-white disabled:cursor-default disabled:opacity-30";

  return (
    <div
      className={`${surface} flex h-8 flex-row items-center border-white/10 bg-white/[0.07] pl-2 ${disabled ? "opacity-40" : ""}`}
      onWheel={(e) => !disabled && set(value + (e.deltaY < 0 ? step : -step))}
    >
      {editable ? (
        <input
          type="number"
          value={text ?? value}
          disabled={disabled}
          onFocus={(e) => {
            setText(String(value));
            e.currentTarget.select();
          }}
          onChange={(e) => {
            setText(e.target.value);
            const n = Number(e.target.value);
            if (e.target.value !== "" && n >= min && n <= max) onChange(n);
          }}
          onBlur={() => setText(null)}
          onKeyDown={(e) => e.key === "Enter" && e.currentTarget.blur()}
          className="h-full w-full min-w-8 flex-1 bg-transparent text-center tabular-nums outline-none"
        />
      ) : (
      <span className="relative h-full min-w-8 flex-1 overflow-hidden">
        <AnimatePresence initial={false} custom={dir}>
          <motion.span
            key={value}
            custom={dir}
            variants={{
              enter: (d: number) => ({ y: d > 0 ? "100%" : "-100%", opacity: 0 }),
              show: { y: 0, opacity: 1 },
              leave: (d: number) => ({ y: d > 0 ? "-100%" : "100%", opacity: 0 }),
            }}
            initial="enter"
            animate="show"
            exit="leave"
            transition={{ type: "spring", stiffness: 500, damping: 35 }}
            className="absolute inset-0 flex items-center justify-center tabular-nums"
          >
            {format ? format(value) : value}
          </motion.span>
        </AnimatePresence>
      </span>
      )}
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
