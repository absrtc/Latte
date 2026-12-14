import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { LuCheck, LuChevronLeft, LuChevronRight, LuCopy, LuImage, LuPlus, LuSearch, LuTrash2 } from "react-icons/lu";
import { studio, type Box, type Labels, type StudioClass, type StudioImage } from "../../lib/studio";
import { surface } from "../core/button";
import Switch from "../core/switch";

const name = (id: string) => id.replace(/_/g, " ").replace(/\b\w/g, (c) => c.toUpperCase());

export default function LabelView() {
  const [images, setImages] = useState<StudioImage[]>([]);
  const [classes, setClasses] = useState<StudioClass[]>([]);
  const [filter, setFilter] = useState<"todo" | "done" | "all">("todo");
  const [current, setCurrent] = useState<string | null>(null);
  const [src, setSrc] = useState("");
  const [labels, setLabels] = useState<Labels>({ done: false, boxes: [] });
  const [cls, setCls] = useState("sprinkler");
  const [duped, setDuped] = useState(false);
  const [selected, setSelected] = useState<number | null>(null);
  const [search, setSearch] = useState("");
  const [error, setError] = useState("");
  const [newName, setNewName] = useState<string | null>(null);
  const previous = useRef<Box[]>([]);

  const refresh = useCallback(() => studio.images().then(setImages).catch((e) => setError(String(e))), []);
  const loadClasses = useCallback((pick?: string) => studio.classes().then((c) => {
    setClasses(c);
    if (pick) setCls(pick);
    else if (c.length) setCls((cur) => (c.some((x) => x.id === cur) ? cur : c[0].id));
  }), []);
  useEffect(() => {
    refresh();
    loadClasses();
  }, [refresh, loadClasses]);

  const cropIcon = useCallback(
    (b: Box) =>
      new Promise<string>((resolve, reject) => {
        const img = new Image();
        img.onload = () => {
          const sw = b.w * img.naturalWidth;
          const sh = b.h * img.naturalHeight;
          const scale = Math.max(1, 64 / Math.max(sw, sh));
          const c = document.createElement("canvas");
          c.width = Math.max(1, Math.round(sw * scale));
          c.height = Math.max(1, Math.round(sh * scale));
          c.getContext("2d")!.drawImage(img, b.x * img.naturalWidth, b.y * img.naturalHeight, sw, sh, 0, 0, c.width, c.height);
          resolve(c.toDataURL("image/png"));
        };
        img.onerror = () => reject(new Error("couldn't read the screenshot"));
        img.src = src;
      }),
    [src],
  );
  const selectedBox = selected !== null ? labels.boxes[selected] : null;

  const shown = useMemo(() => images.filter((i) => filter === "all" || (filter === "done" ? i.done : !i.done)), [images, filter]);

  const open = useCallback(async (path: string) => {
    setCurrent(path);
    setSelected(null);
    const [data, l] = await Promise.all([studio.load(path), studio.labels(path)]);
    setSrc(data);
    setLabels(l);
  }, []);

  useEffect(() => {
    if (!current && shown.length) open(shown[0].path);
  }, [current, shown, open]);

  const commit = useCallback(
    (next: Labels) => {
      setLabels(next);
      if (!current) return;
      studio.save(current, next).catch((e) => setError(String(e)));
      setImages((all) => all.map((i) => (i.path === current ? { ...i, boxes: next.boxes.length, done: next.done } : i)));
    },
    [current],
  );

  const step = useCallback(
    (dir: 1 | -1, markDone = false) => {
      if (!current) return;
      if (markDone) commit({ ...labels, done: true });
      if (labels.boxes.length) previous.current = labels.boxes;
      const list = images;
      const i = list.findIndex((x) => x.path === current);
      let j = i + dir;
      if (markDone && filter === "todo") while (j >= 0 && j < list.length && list[j].done) j += dir;
      if (j >= 0 && j < list.length) open(list[j].path);
    },
    [current, labels, images, open, commit, filter],
  );

  useEffect(() => {
    const key = (e: KeyboardEvent) => {
      if ((e.target as HTMLElement).tagName === "INPUT") return;
      if (e.key === "d" || e.key === "ArrowRight") step(1);
      else if (e.key === "a" || e.key === "ArrowLeft") step(-1);
      else if (e.key === "f") step(1, true);
      else if (e.key === "q") setDuped((v) => !v);
      else if ((e.key === "Delete" || e.key === "Backspace") && selected !== null) {
        commit({ ...labels, boxes: labels.boxes.filter((_, i) => i !== selected) });
        setSelected(null);
      } else if (e.key === "z" && e.ctrlKey && labels.boxes.length) commit({ ...labels, boxes: labels.boxes.slice(0, -1) });
    };
    window.addEventListener("keydown", key);
    return () => window.removeEventListener("keydown", key);
  }, [step, selected, labels, commit]);

  const icon = (id: string) => classes.find((c) => c.id === id)?.icon;
  const visibleClasses = classes.filter((c) => c.id.includes(search.toLowerCase().replace(/ /g, "_")));
  const done = images.filter((i) => i.done).length;

  return (
    <div className="grid h-full min-h-0 grid-cols-[230px_1fr_290px] gap-2 p-2">
      <div className={`${surface} flex min-h-0 flex-col gap-2 border-white/10 bg-white/[0.03] p-2`}>
        <div className="flex flex-row gap-1">
          {(["todo", "done", "all"] as const).map((f) => (
            <button key={f} onClick={() => setFilter(f)} className={`h-7 flex-1 cursor-pointer rounded-md text-xs ${filter === f ? "bg-white/[0.12]" : "text-white/50 hover:text-white"}`}>
              {f === "todo" ? "To do" : f === "done" ? "Done" : "All"}
            </button>
          ))}
        </div>
        <span className="px-1 text-xs text-white/50">
          {done} of {images.length} done
        </span>
        <div className="flex min-h-0 flex-col overflow-y-auto">
          {shown.map((i) => (
            <button
              key={i.path}
              onClick={() => open(i.path)}
              className={`flex h-7 shrink-0 cursor-pointer flex-row items-center gap-2 rounded px-2 text-left text-xs ${i.path === current ? "bg-sky-600" : "hover:bg-white/10"}`}
            >
              <span className={`size-2 shrink-0 rounded-full ${i.done ? "bg-green-400" : "bg-white/20"}`} />
              <span className="flex-1 truncate">{i.path.split("/").pop()}</span>
              {i.boxes > 0 && <span className="text-white/60">{i.boxes}</span>}
            </button>
          ))}
          {shown.length === 0 && <span className="p-2 text-xs text-white/40">{images.length ? "Nothing here." : "No screenshots yet. Turn on AI screenshots in Latte and macro for a while."}</span>}
        </div>
      </div>

      <div className="flex min-h-0 flex-col gap-2">
        <Canvas
          src={src}
          boxes={labels.boxes}
          selected={selected}
          icon={icon}
          onSelect={setSelected}
          onAdd={(b) => {
            commit({ ...labels, boxes: [...labels.boxes, { ...b, cls, duped }] });
            setSelected(labels.boxes.length);
          }}
        />
        <div className="flex flex-row items-center gap-2">
          <StudioButton onClick={() => step(-1)}>
            <LuChevronLeft /> Back
          </StudioButton>
          <span className="flex-1 truncate text-center text-xs text-white/50">{current ?? ""}</span>
          <StudioButton onClick={() => step(1)}>
            Next <LuChevronRight />
          </StudioButton>
          <StudioButton primary onClick={() => step(1, true)}>
            <LuCheck /> Done & next
          </StudioButton>
        </div>
        {error && <span className="text-xs text-red-400">{error}</span>}
      </div>

      <div className={`${surface} flex min-h-0 flex-col gap-2 border-white/10 bg-white/[0.03] p-2`}>
        <div className="relative">
          <LuSearch className="absolute left-2 top-2 text-white/40" />
          <input
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="Find a token"
            className="h-8 w-full rounded-md border border-white/10 bg-white/[0.07] pl-7 pr-2 text-sm outline-none focus:border-sky-400/50"
          />
        </div>
        <div className="grid max-h-[300px] grid-cols-5 gap-1 overflow-y-auto">
          {visibleClasses.map((c) => (
            <button
              key={c.id}
              title={name(c.id)}
              onClick={() => {
                setCls(c.id);
                if (selected !== null) commit({ ...labels, boxes: labels.boxes.map((b, i) => (i === selected ? { ...b, cls: c.id } : b)) });
              }}
              className={`grid aspect-square cursor-pointer place-items-center rounded-md border text-[10px] ${cls === c.id ? "border-sky-400 bg-sky-500/20" : "border-transparent hover:bg-white/10"}`}
            >
              {c.icon ? <img src={c.icon} alt={c.id} className="size-8 object-contain" draggable={false} /> : name(c.id)}
            </button>
          ))}
        </div>
        <div className="flex flex-row gap-1.5">
          {newName === null ? (
            <button
              onClick={() => setNewName("")}
              className="flex h-7 flex-1 cursor-pointer flex-row items-center justify-center gap-1 rounded-md border border-white/10 bg-white/[0.05] text-xs hover:bg-white/[0.1]"
            >
              <LuPlus /> New token type
            </button>
          ) : (
            <form
              className="flex flex-1 flex-row gap-1"
              onSubmit={(e) => {
                e.preventDefault();
                if (!selectedBox) return setError("Box the token on the screenshot and select the box first; it becomes the icon.");
                const id = newName.trim().toLowerCase().replace(/ +/g, "_");
                cropIcon(selectedBox)
                  .then((icon) => studio.addClass(id, icon))
                  .then(() => {
                    setNewName(null);
                    setError("");
                    commit({ ...labels, boxes: labels.boxes.map((b, i) => (i === selected ? { ...b, cls: id } : b)) });
                    return loadClasses(id);
                  })
                  .catch((err) => setError(String(err)));
              }}
            >
              <input
                autoFocus
                value={newName}
                onChange={(e) => setNewName(e.target.value)}
                placeholder="Name, e.g. blue boost"
                className="h-7 min-w-0 flex-1 rounded-md border border-white/10 bg-white/[0.07] px-2 text-xs outline-none focus:border-sky-400/50"
              />
              <button className="h-7 cursor-pointer rounded-md bg-sky-600 px-2 text-xs hover:bg-sky-500">Add</button>
            </form>
          )}
          <button
            disabled={!selectedBox}
            title="Use the selected box as this token's icon"
            onClick={() =>
              selectedBox &&
              cropIcon(selectedBox)
                .then((icon) => studio.addClass(cls, icon))
                .then(() => loadClasses(cls))
                .catch((err) => setError(String(err)))
            }
            className="flex h-7 cursor-pointer flex-row items-center gap-1 rounded-md border border-white/10 bg-white/[0.05] px-2 text-xs hover:bg-white/[0.1] disabled:cursor-default disabled:opacity-40"
          >
            <LuImage /> Set icon
          </button>
        </div>
        <div className="flex flex-row items-center gap-2 text-sm">
          <span className="flex-1">
            {name(cls)} <span className="text-xs text-white/40">(Q toggles duped)</span>
          </span>
          Duped <Switch on={duped} onChange={setDuped} />
        </div>
        <div className="flex flex-row items-center justify-between text-xs text-white/50">
          <span>{labels.boxes.length} boxes on this screenshot</span>
          <button
            disabled={!previous.current.length}
            onClick={() => commit({ ...labels, boxes: [...labels.boxes, ...previous.current] })}
            className="flex cursor-pointer flex-row items-center gap-1 hover:text-white disabled:cursor-default disabled:opacity-40"
          >
            <LuCopy /> Copy last
          </button>
        </div>
        <div className="flex min-h-0 flex-col gap-0.5 overflow-y-auto">
          {labels.boxes.map((b, i) => (
            <div
              key={i}
              onClick={() => setSelected(i)}
              className={`flex cursor-pointer flex-row items-center gap-2 rounded px-1.5 py-1 text-xs ${selected === i ? "bg-sky-600/40" : "hover:bg-white/10"}`}
            >
              {icon(b.cls) ? <img src={icon(b.cls)} alt="" className="size-5" /> : <span className="size-5" />}
              <span className="flex-1 truncate">
                {name(b.cls)}
                {b.duped && <span className="ml-1 text-amber-300">duped</span>}
              </span>
              <button
                onClick={(e) => {
                  e.stopPropagation();
                  commit({ ...labels, boxes: labels.boxes.filter((_, j) => j !== i) });
                  setSelected(null);
                }}
                className="cursor-pointer text-white/50 hover:text-red-300"
              >
                <LuTrash2 />
              </button>
            </div>
          ))}
        </div>
        <p className="mt-auto text-[11px] leading-snug text-white/40">
          Drag on the screenshot to box a token. Wheel zooms, right-drag pans. Box every token you can see, your sprinkler, and mark duped tokens. Screenshots with nothing on them still count: press Done.
        </p>
      </div>
    </div>
  );
}

function StudioButton({ children, onClick, primary = false }: { children: React.ReactNode; onClick: () => void; primary?: boolean }) {
  return (
    <button
      onClick={onClick}
      className={`${surface} flex h-8 cursor-pointer flex-row items-center gap-1.5 whitespace-nowrap px-3 text-sm transition-colors ${
        primary ? "border-sky-300/30 bg-sky-600 hover:bg-sky-500" : "border-white/10 bg-white/[0.07] hover:bg-white/[0.12]"
      }`}
    >
      {children}
    </button>
  );
}

type Draft = { x0: number; y0: number; x1: number; y1: number };

function Canvas({
  src,
  boxes,
  selected,
  icon,
  onSelect,
  onAdd,
}: {
  src: string;
  boxes: Box[];
  selected: number | null;
  icon: (id: string) => string | undefined;
  onSelect: (i: number | null) => void;
  onAdd: (b: Omit<Box, "cls" | "duped">) => void;
}) {
  const wrap = useRef<HTMLDivElement>(null);
  const [nat, setNat] = useState({ w: 1920, h: 1080 });
  const [view, setView] = useState({ scale: 1, x: 0, y: 0 });
  const [fit, setFit] = useState(1);
  const [draft, setDraft] = useState<Draft | null>(null);
  const pan = useRef<{ x: number; y: number } | null>(null);

  useEffect(() => {
    const el = wrap.current;
    if (!el) return;
    const ro = new ResizeObserver(() => {
      const f = Math.min(el.clientWidth / nat.w, el.clientHeight / nat.h);
      setFit(f);
      setView({ scale: f, x: (el.clientWidth - nat.w * f) / 2, y: (el.clientHeight - nat.h * f) / 2 });
    });
    ro.observe(el);
    return () => ro.disconnect();
  }, [nat, src]);

  const toImage = (e: { clientX: number; clientY: number }) => {
    const r = wrap.current!.getBoundingClientRect();
    return { x: (e.clientX - r.left - view.x) / view.scale / nat.w, y: (e.clientY - r.top - view.y) / view.scale / nat.h };
  };

  return (
    <div
      ref={wrap}
      className={`${surface} relative min-h-0 flex-1 cursor-crosshair overflow-hidden border-white/10 bg-black/40`}
      onContextMenu={(e) => e.preventDefault()}
      onWheel={(e) => {
        const r = wrap.current!.getBoundingClientRect();
        const mx = e.clientX - r.left;
        const my = e.clientY - r.top;
        const scale = Math.min(fit * 8, Math.max(fit, view.scale * (e.deltaY < 0 ? 1.2 : 1 / 1.2)));
        setView({ scale, x: mx - ((mx - view.x) / view.scale) * scale, y: my - ((my - view.y) / view.scale) * scale });
      }}
      onPointerDown={(e) => {
        e.currentTarget.setPointerCapture(e.pointerId);
        if (e.button === 2 || e.button === 1) {
          pan.current = { x: e.clientX, y: e.clientY };
          return;
        }
        const p = toImage(e);
        setDraft({ x0: p.x, y0: p.y, x1: p.x, y1: p.y });
        onSelect(null);
      }}
      onPointerMove={(e) => {
        if (pan.current) {
          const dx = e.clientX - pan.current.x;
          const dy = e.clientY - pan.current.y;
          pan.current = { x: e.clientX, y: e.clientY };
          setView((v) => ({ ...v, x: v.x + dx, y: v.y + dy }));
        } else if (draft) {
          const p = toImage(e);
          setDraft({ ...draft, x1: p.x, y1: p.y });
        }
      }}
      onPointerUp={() => {
        pan.current = null;
        if (draft) {
          const x = Math.max(0, Math.min(draft.x0, draft.x1));
          const y = Math.max(0, Math.min(draft.y0, draft.y1));
          const w = Math.min(1, Math.max(draft.x0, draft.x1)) - x;
          const h = Math.min(1, Math.max(draft.y0, draft.y1)) - y;
          if (w * nat.w * view.scale > 4 && h * nat.h * view.scale > 4) onAdd({ x, y, w, h });
          setDraft(null);
        }
      }}
    >
      {src && (
        <div className="absolute left-0 top-0 origin-top-left" style={{ transform: `translate(${view.x}px, ${view.y}px) scale(${view.scale})`, width: nat.w, height: nat.h }}>
          <img src={src} alt="" draggable={false} className="pointer-events-none select-none" onLoad={(e) => setNat({ w: e.currentTarget.naturalWidth, h: e.currentTarget.naturalHeight })} />
          {boxes.map((b, i) => (
            <div
              key={i}
              onPointerDown={(e) => {
                if (e.button !== 0) return;
                e.stopPropagation();
                onSelect(i);
              }}
              className={`absolute cursor-pointer border-2 ${selected === i ? "border-sky-300 bg-sky-400/20" : b.duped ? "border-amber-400" : "border-green-400"}`}
              style={{ left: b.x * nat.w, top: b.y * nat.h, width: b.w * nat.w, height: b.h * nat.h, borderWidth: 2 / view.scale }}
            >
              {icon(b.cls) && (
                <img
                  src={icon(b.cls)}
                  alt=""
                  className="pointer-events-none absolute"
                  style={{ width: 18 / view.scale, height: 18 / view.scale, left: 0, top: -20 / view.scale }}
                />
              )}
            </div>
          ))}
          {draft && (
            <div
              className="absolute border-sky-300 bg-sky-400/10"
              style={{
                left: Math.min(draft.x0, draft.x1) * nat.w,
                top: Math.min(draft.y0, draft.y1) * nat.h,
                width: Math.abs(draft.x1 - draft.x0) * nat.w,
                height: Math.abs(draft.y1 - draft.y0) * nat.h,
                borderWidth: 2 / view.scale,
                borderStyle: "dashed",
              }}
            />
          )}
        </div>
      )}
    </div>
  );
}
