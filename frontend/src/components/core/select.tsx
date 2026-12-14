import { useEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";
import { AnimatePresence, motion } from "motion/react";
import { LuCheck, LuChevronDown } from "react-icons/lu";
import { surface } from "./button";

type Props = {
  value: string;
  options: string[];
  onChange: (v: string) => void;
  labels?: Record<string, string>;
  icons?: Record<string, string>;
  className?: string;
};

export default function Select({ value, options, onChange, labels = {}, icons = {}, className = "" }: Props) {
  const box = useRef<HTMLButtonElement>(null);
  const [rect, setRect] = useState<DOMRect | null>(null);

  useEffect(() => {
    if (!rect) return;
    const close = (e: KeyboardEvent) => e.key === "Escape" && setRect(null);
    window.addEventListener("keydown", close);
    return () => window.removeEventListener("keydown", close);
  }, [rect]);

  const last = useRef(value);
  const dir = options.indexOf(value) >= options.indexOf(last.current) ? 1 : -1;
  last.current = value;

  const menuHeight = Math.min(options.length, 6) * 32 + 8;
  const up = !!rect && rect.bottom + 4 + menuHeight > window.innerHeight - 6;

  return (
    <>
      <button
        ref={box}
        onClick={() => setRect(rect ? null : box.current!.getBoundingClientRect())}
        className={`${surface} flex h-8 cursor-pointer flex-row items-center gap-2 border-white/10 bg-white/[0.07] px-2 transition-colors hover:bg-white/[0.12] ${className}`}
      >
        <span className="relative h-full flex-1 overflow-hidden">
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
              className="absolute inset-0 flex flex-row items-center gap-1.5 truncate text-left"
            >
              <span className="truncate">{labels[value] ?? value}</span>
              {icons[value] && <img src={icons[value]} alt="" className="size-5 shrink-0" draggable={false} />}
            </motion.span>
          </AnimatePresence>
        </span>
        <motion.span animate={{ rotate: rect ? 180 : 0 }} transition={{ duration: 0.2 }} className="text-white/50">
          <LuChevronDown />
        </motion.span>
      </button>

      {createPortal(
        <AnimatePresence>
          {rect && (
            <>
              <div className="fixed inset-0 z-[90]" onPointerDown={() => setRect(null)} />
              <motion.div
                initial={{ opacity: 0, y: up ? 6 : -6, scale: 0.98 }}
                animate={{ opacity: 1, y: 0, scale: 1 }}
                exit={{ opacity: 0, y: up ? 6 : -6, scale: 0.98 }}
                transition={{ duration: 0.15, ease: "easeOut" }}
                className={`${surface} fixed z-[95] flex flex-col overflow-y-auto border-white/10 bg-zinc-700 p-1 text-white`}
                style={{
                  left: Math.min(rect.left, window.innerWidth - Math.max(rect.width, 200) - 6),
                  minWidth: rect.width,
                  maxWidth: Math.max(rect.width, 260),
                  maxHeight: menuHeight,
                  ...(up ? { bottom: window.innerHeight - rect.top + 4 } : { top: rect.bottom + 4 }),
                  transformOrigin: up ? "bottom" : "top",
                }}
              >
                {options.map((o) => (
                  <button
                    key={o}
                    onClick={() => {
                      onChange(o);
                      setRect(null);
                    }}
                    className={`flex h-7 shrink-0 cursor-pointer flex-row items-center gap-2 rounded px-2 text-left transition-colors ${
                      o === value ? "bg-sky-600" : "hover:bg-white/10"
                    }`}
                  >
                    <span className="flex-1 truncate whitespace-nowrap">{labels[o] ?? o}</span>
                    {icons[o] && <img src={icons[o]} alt="" className="size-5 shrink-0" draggable={false} />}
                    {o === value && <LuCheck />}
                  </button>
                ))}
              </motion.div>
            </>
          )}
        </AnimatePresence>,
        document.body,
      )}
    </>
  );
}
