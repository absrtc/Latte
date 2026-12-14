import { useEffect, useRef, useState, type ReactNode } from "react";
import { AnimatePresence, motion } from "motion/react";

function useWidth() {
  const ref = useRef<HTMLDivElement>(null);
  const [width, setWidth] = useState(0);
  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    const ro = new ResizeObserver(([e]) => setWidth(e.contentRect.width));
    ro.observe(el);
    return () => ro.disconnect();
  }, []);
  return [ref, width] as const;
}

function niceMax(v: number) {
  if (v <= 0) return 1;
  const p = 10 ** Math.floor(Math.log10(v));
  for (const m of [1, 2, 2.5, 5, 10]) if (m * p >= v) return m * p;
  return 10 * p;
}

const PAD = { left: 44, right: 8, top: 8, bottom: 18 };

function Tip({ x, y, children }: { x: number; y: number; children: ReactNode }) {
  return (
    <motion.div
      className="pointer-events-none absolute z-10 whitespace-nowrap rounded-md border border-white/10 bg-zinc-900/95 px-2 py-1 text-xs text-white shadow-lg"
      style={{ left: x, top: y - 8, x: "-50%", translateY: "-100%" }}
      initial={{ opacity: 0, y: 4 }}
      animate={{ opacity: 1, y: 0 }}
      exit={{ opacity: 0, y: 4 }}
      transition={{ duration: 0.12 }}
    >
      {children}
    </motion.div>
  );
}

export type Point = { t: number; v: number };

export function LineChart({ points, height = 120, format, color = "#0ea5e9", time }: { points: Point[]; height?: number; format: (v: number) => string; color?: string; time: (t: number) => string }) {
  const [ref, width] = useWidth();
  const [hover, setHover] = useState<number | null>(null);
  const w = Math.max(0, width - PAD.left - PAD.right);
  const h = height - PAD.top - PAD.bottom;
  const t0 = points[0]?.t ?? 0;
  const t1 = Math.max(points[points.length - 1]?.t ?? 1, t0 + 1);
  const lo = Math.min(...points.map((p) => p.v));
  const hi = Math.max(...points.map((p) => p.v));
  const span = hi - lo || Math.max(hi * 0.001, 1);
  const min = lo - span * 0.05;
  const max = hi + span * 0.05;
  const x = (t: number) => PAD.left + ((t - t0) / (t1 - t0)) * w;
  const y = (v: number) => PAD.top + h - ((v - min) / (max - min)) * h;
  const path = points.map((p, i) => `${i ? "L" : "M"}${x(p.t).toFixed(1)},${y(p.v).toFixed(1)}`).join("");
  const ticks = [min, (min + max) / 2, max];
  const hp = hover === null ? null : points[hover];

  return (
    <div ref={ref} className="relative w-full" style={{ height }}>
      {width > 0 && points.length > 0 && (
        <svg
          width={width}
          height={height}
          onPointerMove={(e) => {
            const r = e.currentTarget.getBoundingClientRect();
            const px = e.clientX - r.left;
            let best = 0;
            points.forEach((p, i) => Math.abs(x(p.t) - px) < Math.abs(x(points[best].t) - px) && (best = i));
            setHover(best);
          }}
          onPointerLeave={() => setHover(null)}
        >
          {ticks.map((v, i) => (
            <g key={i}>
              <line x1={PAD.left} x2={PAD.left + w} y1={y(v)} y2={y(v)} className="stroke-white/[0.07]" />
              <text x={PAD.left - 6} y={y(v) + 3} textAnchor="end" className="fill-white/40 text-[10px]">
                {format(v)}
              </text>
            </g>
          ))}
          <text x={PAD.left} y={height - 4} className="fill-white/40 text-[10px]">
            {time(t0)}
          </text>
          <text x={PAD.left + w} y={height - 4} textAnchor="end" className="fill-white/40 text-[10px]">
            {time(t1)}
          </text>
          <motion.path
            d={`${path}L${x(t1)},${PAD.top + h}L${x(t0)},${PAD.top + h}Z`}
            fill={color}
            initial={{ opacity: 0 }}
            animate={{ opacity: 0.12 }}
            transition={{ duration: 0.6, delay: 0.3 }}
          />
          <motion.path
            d={path}
            fill="none"
            stroke={color}
            strokeWidth={2}
            strokeLinejoin="round"
            strokeLinecap="round"
            initial={{ pathLength: 0 }}
            animate={{ pathLength: 1 }}
            transition={{ duration: 0.8, ease: "easeOut" }}
          />
          {points.length === 1 && <circle cx={x(points[0].t)} cy={y(points[0].v)} r={4} fill={color} />}
          {hp && (
            <>
              <line x1={x(hp.t)} x2={x(hp.t)} y1={PAD.top} y2={PAD.top + h} className="stroke-white/30" strokeDasharray="3 3" />
              <circle cx={x(hp.t)} cy={y(hp.v)} r={4.5} fill={color} className="stroke-zinc-800" strokeWidth={2} />
            </>
          )}
        </svg>
      )}
      <AnimatePresence>
        {hp && (
          <Tip key="tip" x={x(hp.t)} y={y(hp.v)}>
            {format(hp.v)} <span className="text-white/50">at {time(hp.t)}</span>
          </Tip>
        )}
      </AnimatePresence>
    </div>
  );
}

export type Bar = { key: string; value: number; label: ReactNode; tip: string };

export function BarChart({ bars, height = 120, format, color = "#0ea5e9", maxBar = 44 }: { bars: Bar[]; height?: number; format: (v: number) => string; color?: string; maxBar?: number }) {
  const [ref, width] = useWidth();
  const [hover, setHover] = useState<number | null>(null);
  const labelH = 22;
  const w = Math.max(0, width - PAD.left - PAD.right);
  const h = height - PAD.top - labelH;
  const max = niceMax(Math.max(...bars.map((b) => b.value), 0));
  const slot = bars.length ? w / bars.length : w;
  const bw = Math.max(2, Math.min(maxBar, slot - 2));
  const y = (v: number) => PAD.top + h - (v / max) * h;
  const hb = hover === null ? null : bars[hover];

  return (
    <div ref={ref} className="relative w-full" style={{ height }}>
      {width > 0 && (
        <svg width={width} height={height}>
          {[0, max / 2, max].map((v, i) => (
            <g key={i}>
              <line x1={PAD.left} x2={PAD.left + w} y1={y(v)} y2={y(v)} className="stroke-white/[0.07]" />
              <text x={PAD.left - 6} y={y(v) + 3} textAnchor="end" className="fill-white/40 text-[10px]">
                {format(v)}
              </text>
            </g>
          ))}
          {bars.map((b, i) => {
            const cx = PAD.left + slot * i + slot / 2;
            const top = y(b.value);
            const r = Math.min(4, bw / 2, PAD.top + h - top);
            const x0 = cx - bw / 2;
            const bottom = PAD.top + h;
            return (
              <g key={b.key}>
                {b.value > 0 && (
                  <motion.path
                    d={`M${x0},${bottom}V${top + r}Q${x0},${top} ${x0 + r},${top}H${x0 + bw - r}Q${x0 + bw},${top} ${x0 + bw},${top + r}V${bottom}Z`}
                    fill={color}
                    className="cursor-default"
                    style={{ transformOrigin: "bottom", transformBox: "fill-box" }}
                    initial={{ scaleY: 0 }}
                    animate={{ scaleY: 1, opacity: hover === null || hover === i ? 1 : 0.5 }}
                    transition={{ scaleY: { type: "spring", stiffness: 260, damping: 26, delay: i * 0.03 }, opacity: { duration: 0.12 } }}
                    onPointerEnter={() => setHover(i)}
                    onPointerLeave={() => setHover((h) => (h === i ? null : h))}
                  />
                )}
              </g>
            );
          })}
        </svg>
      )}
      <div className="pointer-events-none absolute flex flex-row" style={{ left: PAD.left, right: PAD.right, top: PAD.top + h + 3 }}>
        {bars.map((b) => (
          <span key={b.key} className="flex flex-1 justify-center truncate text-[10px] text-white/40">
            {b.label}
          </span>
        ))}
      </div>
      <AnimatePresence>
        {hb && hover !== null && (
          <Tip key={hover} x={PAD.left + slot * hover + slot / 2} y={y(hb.value)}>
            {hb.tip}
          </Tip>
        )}
      </AnimatePresence>
    </div>
  );
}
