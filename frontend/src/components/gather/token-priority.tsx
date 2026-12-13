import { Reorder, motion } from "motion/react";
import { LuChevronLeft, LuGripVertical, LuRotateCcw } from "react-icons/lu";
import { defaultTokens, tokenIcon, tokenName, tokenOrder } from "../../lib/tokens";
import { surface } from "../core/button";

type Props = { value?: string[] | null; onChange: (order: string[]) => void; onBack: () => void };

export default function TokenPriority({ value, onChange, onBack }: Props) {
  const order = tokenOrder(value);
  return (
    <motion.div
      className="flex h-full flex-col gap-2 p-2"
      initial={{ opacity: 0, x: 16 }}
      animate={{ opacity: 1, x: 0 }}
      exit={{ opacity: 0, x: 16 }}
      transition={{ duration: 0.15, ease: "easeOut" }}
    >
      <div className="flex flex-row items-center gap-2">
        <button
          onClick={onBack}
          className="grid size-8 shrink-0 cursor-pointer place-items-center rounded-full border border-white/10 text-lg text-white/80 transition-colors hover:bg-white/10"
        >
          <LuChevronLeft />
        </button>
        <div className="flex flex-1 flex-col leading-tight">
          <span>Token priority</span>
          <span className="text-sm text-white/50">Drag to reorder. AI Gather chases higher tokens first.</span>
        </div>
        <motion.button
          whileTap={{ scale: 0.95 }}
          onClick={() => onChange(defaultTokens)}
          className={`${surface} flex h-8 cursor-pointer flex-row items-center gap-1.5 border-white/10 bg-white/[0.07] px-2.5 text-sm hover:bg-white/[0.12]`}
        >
          <LuRotateCcw /> Reset
        </motion.button>
      </div>
      <motion.div layoutScroll className={`${surface} flex-1 overflow-y-auto border-white/10 bg-white/[0.03] p-1`}>
        <Reorder.Group axis="y" values={order} onReorder={onChange} className="flex flex-col gap-0.5">
          {order.map((t, i) => (
            <Reorder.Item
              key={t}
              value={t}
              className="flex cursor-grab flex-row items-center gap-2.5 rounded-md bg-zinc-800 px-2 py-1 hover:bg-zinc-700 active:cursor-grabbing"
            >
              <span className="w-6 text-right text-sm text-white/40 tabular-nums">{i + 1}</span>
              <img src={tokenIcon(t)} alt="" className="size-7" draggable={false} />
              <span className="flex-1">{tokenName(t)}</span>
              <LuGripVertical className="text-white/30" />
            </Reorder.Item>
          ))}
        </Reorder.Group>
      </motion.div>
    </motion.div>
  );
}
