import type { ReactNode } from "react";
import Tooltip from "./tooltip";

type Props = {
  onClick: () => void;
  disabled?: boolean;
  disabledReason?: string;
  variant?: "primary" | "normal";
  hotkey?: string;
  center?: boolean;
  children: ReactNode;
};

export const surface = "rounded-md border shadow-[inset_0_1px_0_rgba(255,255,255,0.07)] transition-colors";

const variants = {
  normal: "border-white/10 bg-white/[0.07] hover:bg-white/[0.12]",
  primary: "border-sky-300/30 bg-sky-600 hover:bg-sky-500",
};

export default function Button({ onClick, disabled = false, disabledReason, variant = "normal", hotkey, center = false, children }: Props) {
  const button = (
    <button
      onClick={onClick}
      disabled={disabled}
      className={`${surface} ${variants[variant]} flex w-full flex-row items-center ${center ? "justify-center" : "justify-between"} gap-2 px-3 py-1 text-left text-white ${
        disabled ? "pointer-events-none opacity-40" : "cursor-pointer"
      }`}
    >
      <span className="flex flex-row items-center gap-2 whitespace-nowrap">{children}</span>
      {hotkey && <span className="text-sm text-white/50">{hotkey}</span>}
    </button>
  );

  if (!disabledReason) return button;
  return (
    <Tooltip text={disabledReason} enabled={disabled} align="center" className="flex w-full">
      <span className={`w-full ${disabled ? "cursor-not-allowed" : ""}`}>{button}</span>
    </Tooltip>
  );
}
