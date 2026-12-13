import { LuCircleHelp } from "react-icons/lu";
import Tooltip from "./tooltip";

export default function Help({ text, align = "center" }: { text: string; align?: "left" | "center" | "right" }) {
  return (
    <Tooltip text={text} align={align}>
      <LuCircleHelp className="cursor-help text-sm text-white/40 hover:text-white/70" />
    </Tooltip>
  );
}
