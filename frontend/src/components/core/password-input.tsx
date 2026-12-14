import { useState, type KeyboardEvent } from "react";
import { AnimatePresence, motion } from "motion/react";
import { LuEye, LuEyeOff } from "react-icons/lu";
import { surface } from "./button";

type Props = {
  value: string;
  onChange: (v: string) => void;
  placeholder?: string;
  className?: string;
  onKeyDown?: (e: KeyboardEvent<HTMLInputElement>) => void;
};

export default function PasswordInput({ value, onChange, placeholder, className = "", onKeyDown }: Props) {
  const [shown, setShown] = useState(false);
  return (
    <div className="relative flex min-w-0">
      <input
        type={shown ? "text" : "password"}
        value={value}
        placeholder={placeholder}
        spellCheck={false}
        autoComplete="off"
        onChange={(e) => onChange(e.target.value)}
        onKeyDown={onKeyDown}
        className={`${surface} h-8 min-w-0 flex-1 border-white/10 bg-white/[0.07] pl-2 pr-8 text-base text-white outline-none transition-colors placeholder:text-white/30 focus:border-sky-400/50 ${className}`}
      />
      <motion.button
        type="button"
        tabIndex={-1}
        aria-label={shown ? "Hide password" : "Show password"}
        whileTap={{ scale: 0.85 }}
        onClick={() => setShown((s) => !s)}
        className="absolute inset-y-0 right-0 grid w-8 cursor-pointer place-items-center text-white/40 transition-colors hover:text-white/80"
      >
        <AnimatePresence mode="wait" initial={false}>
          <motion.span
            key={shown ? "hide" : "show"}
            className="grid place-items-center"
            initial={{ opacity: 0, scale: 0.6, rotate: -20 }}
            animate={{ opacity: 1, scale: 1, rotate: 0 }}
            exit={{ opacity: 0, scale: 0.6, rotate: 20 }}
            transition={{ duration: 0.12 }}
          >
            {shown ? <LuEyeOff /> : <LuEye />}
          </motion.span>
        </AnimatePresence>
      </motion.button>
    </div>
  );
}
