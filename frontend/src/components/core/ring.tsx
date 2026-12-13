import { motion } from "motion/react";

type Props = {
  value: number | "spin";
  size?: number;
  active?: boolean;
};

export default function Ring({ value, size = 32, active = false }: Props) {
  const stroke = 4;
  const r = (size - stroke) / 2;
  const circumference = 2 * Math.PI * r;
  const spin = value === "spin";
  const filled = spin ? 0.25 : Math.min(Math.max(value, 0), 1);

  return (
    <motion.svg
      width={size}
      height={size}
      className="shrink-0"
      animate={spin ? { rotate: [-90, 270] } : { rotate: -90 }}
      transition={spin ? { repeat: Infinity, duration: 1.2, ease: "linear" } : { duration: 0 }}
    >
      <circle cx={size / 2} cy={size / 2} r={r} fill="none" strokeWidth={stroke} className="stroke-white/10" />
      <motion.circle
        cx={size / 2}
        cy={size / 2}
        r={r}
        fill="none"
        strokeWidth={stroke}
        strokeLinecap="round"
        className={active ? "stroke-sky-500" : "stroke-white/30"}
        strokeDasharray={circumference}
        initial={false}
        animate={{ strokeDashoffset: circumference * (1 - filled) }}
        transition={{ duration: 0.4, ease: "easeOut" }}
      />
    </motion.svg>
  );
}
