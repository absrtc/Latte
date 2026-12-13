import { useRef, useState, type ReactNode } from "react";
import { AnimatePresence, motion } from "motion/react";

type Props = {
  value: number;
  format?: (v: number) => ReactNode;
  editable?: boolean;
  min?: number;
  max?: number;
  onChange?: (v: number) => void;
  disabled?: boolean;
  align?: "center" | "left";
};

export default function RollingNumber({
  value,
  format,
  editable = false,
  min = -Infinity,
  max = Infinity,
  onChange,
  disabled = false,
  align = "center",
}: Props) {
  const [text, setText] = useState<string | null>(null);
  const cancel = useRef(false);
  const last = useRef(value);
  const dir = value >= last.current ? 1 : -1;
  last.current = value;
  const justify = align === "center" ? "justify-center text-center" : "justify-start text-left";

  if (text !== null) {
    return (
      <input
        autoFocus
        type="number"
        value={text}
        onFocus={(e) => e.currentTarget.select()}
        onChange={(e) => setText(e.target.value)}
        onBlur={() => {
          const n = Number(text);
          if (!cancel.current && text !== "" && !Number.isNaN(n) && n !== value) onChange?.(Math.min(max, Math.max(min, n)));
          cancel.current = false;
          setText(null);
        }}
        onKeyDown={(e) => {
          cancel.current = e.key === "Escape";
          if (e.key === "Enter" || e.key === "Escape") e.currentTarget.blur();
        }}
        className={`h-full w-full min-w-8 flex-1 bg-transparent tabular-nums outline-none ${justify}`}
      />
    );
  }

  return (
    <span
      className={`relative h-full min-w-8 flex-1 overflow-hidden ${editable && !disabled ? "cursor-text" : ""}`}
      onClick={() => editable && !disabled && setText(String(value))}
    >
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
          className={`absolute inset-0 flex items-center tabular-nums ${justify}`}
        >
          {format ? format(value) : value}
        </motion.span>
      </AnimatePresence>
    </span>
  );
}
