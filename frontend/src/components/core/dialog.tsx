import type { ReactNode } from "react";
import { createPortal } from "react-dom";
import { AnimatePresence, motion } from "motion/react";
import { surface } from "./button";
import check from "../../assets/icons/check.webp";
import cross from "../../assets/icons/cross.webp";

type Props = {
  open: boolean;
  icon: string;
  title: string;
  children: ReactNode;
  yes: string;
  no?: string;
  onYes: () => void;
  onNo: () => void;
};

export default function Dialog({ open, icon, title, children, yes, no, onYes, onNo }: Props) {
  const button = `${surface} flex h-9 flex-auto cursor-pointer whitespace-nowrap px-3 flex-row items-center justify-center gap-2 transition-colors`;
  return createPortal(
    <AnimatePresence>
      {open && (
        <motion.div
          className="fixed inset-0 z-50 grid place-items-center bg-black/60 p-3"
          initial={{ opacity: 0 }}
          animate={{ opacity: 1 }}
          exit={{ opacity: 0 }}
          transition={{ duration: 0.15 }}
          onPointerDown={(e) => e.target === e.currentTarget && onNo()}
        >
          <motion.div
            role="dialog"
            className={`${surface} flex w-full max-w-lg flex-col gap-3 border-white/10 bg-zinc-800 p-3 text-white`}
            initial={{ y: 12, scale: 0.96 }}
            animate={{ y: 0, scale: 1 }}
            exit={{ y: 12, scale: 0.96 }}
            transition={{ type: "spring", stiffness: 500, damping: 32 }}
          >
            <div className="flex flex-row items-start gap-3">
              <motion.img
                src={icon}
                alt=""
                draggable={false}
                className="size-12 shrink-0"
                initial={{ rotate: -12, scale: 0.6 }}
                animate={{ rotate: [-12, 8, -4, 0], scale: 1 }}
                transition={{ duration: 0.45, ease: "easeOut" }}
              />
              <div className="flex flex-col gap-1 text-left">
                <span className="text-lg">{title}</span>
                <p className="text-sm text-white/70">{children}</p>
              </div>
            </div>
            <div className="flex flex-row gap-1.5">
              <motion.button whileTap={{ scale: 0.97 }} onClick={onYes} className={`${button} border-sky-300/30 bg-sky-600 hover:bg-sky-500`}>
                <img src={check} alt="" draggable={false} className="-my-1 size-6" /> {yes}
              </motion.button>
              {no && (
                <motion.button whileTap={{ scale: 0.97 }} onClick={onNo} className={`${button} border-white/10 bg-white/[0.07] hover:bg-white/[0.12]`}>
                  <img src={cross} alt="" draggable={false} className="-my-1 size-6" /> {no}
                </motion.button>
              )}
            </div>
          </motion.div>
        </motion.div>
      )}
    </AnimatePresence>,
    document.body,
  );
}
