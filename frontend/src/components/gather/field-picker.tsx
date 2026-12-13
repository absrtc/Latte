import { createPortal } from "react-dom";
import { motion } from "motion/react";
import { LuX } from "react-icons/lu";
import { fields, missingRoute, zoneNames } from "../../lib/fields";
import { surface } from "../core/button";

type Props = {
  selected?: string;
  paths: string[];
  onPick: (id: string) => void;
  onClose: () => void;
};

export default function FieldPicker({ selected, paths, onPick, onClose }: Props) {
  return createPortal(
    <motion.div
      className="fixed inset-0 z-50 grid place-items-center bg-black/60 p-3"
      initial={{ opacity: 0 }}
      animate={{ opacity: 1 }}
      exit={{ opacity: 0 }}
      transition={{ duration: 0.15 }}
      onPointerDown={(e) => e.target === e.currentTarget && onClose()}
    >
      <motion.div
        className={`${surface} flex w-full max-w-lg flex-col gap-1 border-white/10 bg-zinc-800 p-2 text-white`}
        initial={{ y: 12, scale: 0.98 }}
        animate={{ y: 0, scale: 1 }}
        exit={{ y: 12, scale: 0.98 }}
        transition={{ type: "spring", stiffness: 500, damping: 35 }}
      >
        <div className="flex flex-row items-center justify-between px-1 pb-1">
          <span>Pick a field</span>
          <button onClick={onClose} className="cursor-pointer text-lg text-white/60 hover:text-white">
            <LuX />
          </button>
        </div>
        {zoneNames.map((zone) => (
          <div key={zone} className={`${surface} flex flex-row items-center gap-1 border-white/10 bg-white/[0.04] px-2 py-0.5`}>
            <span className="w-20 shrink-0 text-sm text-white/70">{zone}</span>
            {fields
              .filter((f) => f.zone === zone)
              .map((f) => (
                <button
                  key={f.id}
                  title={missingRoute(f.id, paths) ? `${f.name} (no route yet)` : f.name}
                  onClick={() => onPick(f.id)}
                  className={`cursor-pointer rounded-md p-0.5 transition-colors ${
                    f.id === selected ? "bg-sky-500/25" : "hover:bg-white/10"
                  }`}
                >
                  <img
                    src={f.stamp}
                    alt={f.name}
                    draggable={false}
                    className={`size-8 ${missingRoute(f.id, paths) && f.id !== selected ? "opacity-40" : ""}`}
                  />
                </button>
              ))}
          </div>
        ))}
      </motion.div>
    </motion.div>,
    document.body,
  );
}
