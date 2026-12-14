import { useState, type ReactNode } from "react";
import { motion } from "motion/react";
import Tooltip from "./core/tooltip";
import logo from "../assets/icons/latte.webp";
import { closeWindow, dragWindow, minimizeWindow, setTopmost } from "../lib/latte";

type Props = { children: ReactNode };

export default function TitleBar({ children }: Props) {
  const [pinned, setPinned] = useState(false);

  return (
    <div
      className="flex h-11 shrink-0 select-none flex-row items-center gap-1 border-b border-white/10 px-2"
      onMouseDown={(e) => {
        if (e.button === 0 && !(e.target as HTMLElement).closest("button")) dragWindow();
      }}
    >
      <img src={logo} alt="" draggable={false} className="pointer-events-none mr-1 size-8 shrink-0" />
      {children}
      <div className="ml-auto flex flex-row items-center gap-2 pr-1">
        <Light
          color="#28c840"
          label={pinned ? "Stop keeping on top" : "Keep on top"}
          active={pinned}
          onClick={() => {
            setPinned(!pinned);
            setTopmost(!pinned);
          }}
        />
        <Light color="#febc2e" label="Minimize" onClick={minimizeWindow} />
        <Light color="#ff5f57" label="Close" onClick={closeWindow} />
      </div>
    </div>
  );
}

function Light({ color, label, onClick, active = false }: { color: string; label: string; onClick: () => void; active?: boolean }) {
  return (
    <Tooltip text={label}>
    <motion.button
      aria-label={label}
      onClick={onClick}
      className="size-3.5 cursor-pointer rounded-full"
      style={{ backgroundColor: color }}
      initial={false}
      animate={{ boxShadow: active ? `0 0 0 2.5px rgba(255,255,255,0.45), 0 0 10px ${color}` : "0 0 0 0px rgba(255,255,255,0)" }}
      whileHover={{ scale: 1.1, filter: "brightness(1.15)" }}
      whileTap={{ scale: 0.9 }}
      transition={{ type: "spring", stiffness: 500, damping: 25 }}
    />
    </Tooltip>
  );
}
