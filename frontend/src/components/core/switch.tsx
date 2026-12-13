import { motion } from "motion/react";

export default function Switch({ on, onChange, locked = false }: { on: boolean; onChange: (on: boolean) => void; locked?: boolean }) {
  return (
    <button
      role="switch"
      aria-checked={on}
      aria-disabled={locked}
      onClick={() => !locked && onChange(!on)}
      className={`relative h-6 w-11 shrink-0 rounded-full border transition-[background-color,border-color,opacity] duration-200 ${
        on ? "border-sky-300/30 bg-sky-600" : "border-white/10 bg-white/[0.1]"
      } ${locked ? "cursor-not-allowed opacity-50" : "cursor-pointer"}`}
    >
      <motion.span
        className="absolute top-0.5 left-0.5 size-[18px] rounded-full bg-white shadow"
        initial={false}
        animate={{ x: on ? 20 : 0 }}
        transition={{ type: "spring", stiffness: 600, damping: 35 }}
      />
    </button>
  );
}
