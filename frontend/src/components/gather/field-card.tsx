import { useEffect, useState, type Ref } from "react";
import { AnimatePresence, Reorder, motion, useDragControls } from "motion/react";
import { LuGripVertical, LuInfinity, LuPencil, LuTrash2, LuTriangleAlert } from "react-icons/lu";
import type { Field } from "../../lib/latte";
import { useView } from "../../lib/latte/store";
import { fieldInfo } from "../../lib/fields";
import { surface } from "../core/button";
import Ring from "../core/ring";
import check from "../../assets/icons/check.webp";
import Tooltip from "../core/tooltip";

export type Row = { key: string; field: Field };

type Props = {
  row: Row;
  index: number;
  missing: string | null;
  onEdit: () => void;
  onRemove: () => void;
  onDragEnd: () => void;
  ref?: Ref<HTMLLIElement>;
};

export function clock(seconds: number) {
  const s = Math.max(0, Math.round(seconds));
  const two = (n: number) => String(n).padStart(2, "0");
  const h = Math.floor(s / 3600);
  const rest = `${two(Math.floor((s % 3600) / 60))}:${two(s % 60)}`;
  return h ? `${h}:${rest}` : rest;
}

export default function FieldCard({ row, index, missing, onEdit, onRemove, onDragEnd, ref }: Props) {
  const drag = useDragControls();
  const { field, pattern, minutes } = row.field;
  const info = fieldInfo(field);

  const view = useView();
  const running = view.state !== "Stopped";
  const live = view.progress?.index === index ? view.progress : null;
  const progressAt = view.progressAt;
  const ticking = view.state === "Running" && !!live?.gathering;
  const active = running && !!live;

  const [now, setNow] = useState(Date.now());
  useEffect(() => {
    if (!ticking) return;
    const id = setInterval(() => setNow(Date.now()), 500);
    return () => clearInterval(id);
  }, [ticking]);
  const spent = live ? live.spent + (ticking ? Math.max(0, now - progressAt) / 1000 : 0) : 0;

  const total = minutes * 60;
  const done = active && minutes > 0 && spent >= total;
  const time = minutes > 0 ? clock(active ? total - spent : total) : <LuInfinity className="text-xl" />;
  const bag = live?.bag ?? -1;
  const ring = minutes > 0 ? (active ? spent / total : 0) : active ? (bag >= 0 ? bag : ticking ? "spin" : 0) : 0;

  return (
    <Reorder.Item
      value={row}
      dragListener={false}
      dragControls={drag}
      onDragEnd={onDragEnd}
      ref={ref}
      layout
      initial={{ opacity: 0, y: -6 }}
      animate={{ opacity: 1, x: 0, y: 0, scale: 1 }}
      exit={{
        x: "105%",
        height: 0,
        marginTop: -6,
        paddingTop: 0,
        paddingBottom: 0,
        borderTopWidth: 0,
        borderBottomWidth: 0,
        transition: {
          x: { duration: 0.22, ease: "easeIn" },
          default: { delay: 0.2, duration: 0.2, ease: "easeInOut" },
        },
      }}
      whileDrag={{ scale: 1.02, zIndex: 10, boxShadow: "0 8px 24px rgba(0,0,0,0.45)" }}
      style={{ position: "relative" }}
      className={`${surface} flex flex-row items-center gap-3 overflow-hidden px-3 py-2 backdrop-blur-md ${
        active ? "border-sky-400/40 bg-[#24343d]" : "border-white/10 bg-[#333336]"
      }`}
    >
      <AnimatePresence mode="popLayout" initial={false}>
        {done ? (
          <motion.img
            key="done"
            src={check}
            alt=""
            draggable={false}
            className="size-8 shrink-0"
            initial={{ scale: 0, rotate: -30 }}
            animate={{ scale: 1, rotate: 0 }}
            exit={{ scale: 0 }}
            transition={{ type: "spring", stiffness: 500, damping: 18 }}
          />
        ) : (
          <motion.span key="ring" className="grid shrink-0 place-items-center" exit={{ scale: 0 }} transition={{ duration: 0.15 }}>
            <Tooltip text={`Backpack ${Math.round(bag * 100)}%`} enabled={minutes === 0 && active && bag >= 0} className="grid place-items-center">
              <Ring value={ring} active={active} />
            </Tooltip>
          </motion.span>
        )}
      </AnimatePresence>
      <span className="flex flex-row items-center gap-1.5 text-white/70">
        {done ? <span className="text-green-300">Gathering Complete</span> : <>Gathering for: <span className="flex flex-row items-center text-white">{time}</span></>}
      </span>

      <span className="ml-auto flex flex-col items-end leading-tight">
        <span className="flex flex-row items-center gap-1.5">
          {missing && (
            <Tooltip text={missing}>
              <LuTriangleAlert className="text-amber-400" />
            </Tooltip>
          )}
          {info.name}
        </span>
        <span className="text-xs text-white/50">{pattern.replace(/_/g, " ").replace(/\b\w/g, (c) => c.toUpperCase())}</span>
      </span>
      {info.stamp && <img src={info.stamp} alt="" className="size-9" draggable={false} />}
      <span className="flex flex-row items-center gap-1">
      <button
        onClick={onEdit}
        title="Edit"
        className="grid size-8 cursor-pointer place-items-center rounded-full border border-white/10 text-white/80 transition-colors hover:bg-white/10"
      >
        <LuPencil />
      </button>
      <button
        onClick={onRemove}
        title="Remove"
        className="grid size-8 cursor-pointer place-items-center rounded-full border border-white/10 text-white/80 transition-colors hover:border-red-400/40 hover:bg-red-500/15 hover:text-red-300"
      >
        <LuTrash2 />
      </button>
      <span
        onPointerDown={(e) => drag.start(e)}
        className="cursor-grab touch-none text-lg text-white/50 active:cursor-grabbing"
      >
        <LuGripVertical />
      </span>
      </span>
    </Reorder.Item>
  );
}
