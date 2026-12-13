import { useEffect, useState } from "react";
import { surface } from "./button";

type Props = {
  value: string;
  onChange: (v: string) => void;
  placeholder?: string;
  className?: string;
  disabled?: boolean;
};

export default function TextInput({ value, onChange, placeholder, className = "", disabled = false }: Props) {
  const [text, setText] = useState(value);
  useEffect(() => setText(value), [value]);
  const commit = () => text.trim() !== value && onChange(text.trim());

  return (
    <input
      value={text}
      disabled={disabled}
      placeholder={placeholder}
      spellCheck={false}
      onChange={(e) => setText(e.target.value)}
      onBlur={commit}
      onKeyDown={(e) => e.key === "Enter" && e.currentTarget.blur()}
      className={`${surface} h-8 min-w-0 border-white/10 bg-white/[0.07] px-2 outline-none transition-colors placeholder:text-white/30 focus:border-sky-400/50 disabled:opacity-40 ${className}`}
    />
  );
}
