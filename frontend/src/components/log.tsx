import { useEffect, useRef } from "react";
import { useMacro } from "../lib/latte/store";

export default function Log() {
  const log = useMacro((s) => s.log);
  const ref = useRef<HTMLPreElement>(null);
  const pinned = useRef(true);

  useEffect(() => {
    const el = ref.current;
    if (el && pinned.current) el.scrollTop = el.scrollHeight;
  }, [log]);

  return (
    <pre
      ref={ref}
      onScroll={(e) => {
        const el = e.currentTarget;
        pinned.current = el.scrollHeight - el.scrollTop - el.clientHeight < 8;
      }}
      className="h-full overflow-auto whitespace-pre-wrap p-2 text-xs leading-5 text-white/80"
    >
      {log.length ? log.join("\n") : <span className="text-white/40">Nothing logged yet. Press Start and what Latte does shows up here.</span>}
    </pre>
  );
}
