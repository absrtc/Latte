import { useLayoutEffect, useRef, useState, type ReactNode } from "react";
import { createPortal } from "react-dom";
import { AnimatePresence, motion } from "motion/react";

type Props = {
  text: string;
  enabled?: boolean;
  className?: string;
  align?: "left" | "center" | "right";
  children: ReactNode;
};

const margin = 6;
const gap = 9;

const glide = { type: "spring", stiffness: 500, damping: 40 } as const;

type Side = "above" | "below" | "right" | "left";

export default function Tooltip({ text, enabled = true, className = "inline-flex", align = "center", children }: Props) {
  const anchor = useRef<HTMLSpanElement>(null);
  const bubble = useRef<HTMLDivElement>(null);
  const [rect, setRect] = useState<DOMRect | null>(null);
  const [size, setSize] = useState({ w: 0, h: 0 });

  useLayoutEffect(() => {
    if (rect && bubble.current) setSize({ w: bubble.current.offsetWidth, h: bubble.current.offsetHeight });
  }, [rect, text]);

  const place = rect ? position(rect, size, align) : null;

  const lastText = useRef(text);
  const glideUntil = useRef(0);
  if (lastText.current !== text) {
    lastText.current = text;
    glideUntil.current = Date.now() + 400;
  }
  const move = Date.now() < glideUntil.current ? glide : { duration: 0 };

  return (
    <span
      ref={anchor}
      className={`relative ${className}`}
      onMouseEnter={() => setRect(anchor.current!.getBoundingClientRect())}
      onMouseLeave={() => setRect(null)}
    >
      {children}
      {createPortal(
        <AnimatePresence>
          {enabled && place && (
            <motion.div
              initial={{ opacity: 0, ...place.from }}
              animate={{ opacity: 1, x: 0, y: 0 }}
              exit={{ opacity: 0, ...place.from }}
              transition={{ duration: 0.15, ease: "easeOut" }}
              className="pointer-events-none fixed inset-0 z-[100]"
            >
              <motion.div
                ref={bubble}
                className="absolute w-max max-w-56 overflow-hidden rounded-md border border-white/10 bg-zinc-700 px-3 py-1.5 text-sm text-white shadow-[inset_0_1px_0_rgba(255,255,255,0.07)]"
                initial={false}
                animate={{ left: place.left, top: place.top }}
                transition={move}
                layout="size"
              >
                <motion.span
                  key={text}
                  className="block"
                  initial={{ opacity: 0, y: 4 }}
                  animate={{ opacity: 1, y: 0 }}
                  transition={{ duration: 0.18, ease: "easeOut" }}
                >
                  {text}
                </motion.span>
              </motion.div>
              <motion.div
                className={`absolute size-2.5 border-white/10 bg-zinc-700 ${arrowBorders[place.side]}`}
                initial={false}
                animate={{ left: place.arrowX, top: place.arrowY }}
                transition={move}
                style={{ x: "-50%", y: "-50%", rotate: 45 }}
              />
            </motion.div>
          )}
        </AnimatePresence>,
        document.body,
      )}
    </span>
  );
}

const arrowBorders: Record<Side, string> = {
  above: "border-r border-b",
  below: "border-t border-l",
  right: "border-b border-l",
  left: "border-t border-r",
};

function position(r: DOMRect, { w, h }: { w: number; h: number }, align: "left" | "center" | "right") {
  const W = window.innerWidth;
  const H = window.innerHeight;
  const clamp = (v: number, lo: number, hi: number) => Math.min(Math.max(v, lo), Math.max(lo, hi));
  const fits: Record<Side, boolean> = {
    above: r.top - gap - h >= margin,
    below: r.bottom + gap + h <= H - margin,
    right: r.right + gap + w <= W - margin,
    left: r.left - gap - w >= margin,
  };
  const side = (["above", "below", "right", "left"] as Side[]).find((s) => fits[s]) ?? "above";
  const cx = r.left + r.width / 2;
  const cy = r.top + r.height / 2;

  if (side === "above" || side === "below") {
    const wanted = { left: r.left, center: cx - w / 2, right: r.right - w }[align];
    const top = side === "above" ? r.top - gap - h : r.bottom + gap;
    return {
      side,
      left: clamp(wanted, margin, W - w - margin),
      top,
      arrowX: cx,
      arrowY: side === "above" ? r.top - gap : r.bottom + gap,
      from: { x: 0, y: side === "above" ? 6 : -6 },
    };
  }
  return {
    side,
    left: side === "right" ? r.right + gap : r.left - gap - w,
    top: clamp(cy - h / 2, margin, H - h - margin),
    arrowX: side === "right" ? r.right + gap : r.left - gap,
    arrowY: cy,
    from: { x: side === "right" ? -6 : 6, y: 0 },
  };
}
