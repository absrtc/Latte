import { motion } from "motion/react";

export default function Switch({ on, onChange }: { on: boolean; onChange: (on: boolean) => void }) {
  return (
    <button
      role="switch"
      aria-checked={on}
      onClick={() => onChange(!on)}
      className={`relative h-6 w-11 shrink-0 cursor-pointer rounded-full border transition-colors duration-200 ${
        on ? "border-sky-300/30 bg-sky-600" : "border-white/10 bg-white/[0.1]"
      }`}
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
