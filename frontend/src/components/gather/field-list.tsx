import { useEffect, useState } from "react";
import { AnimatePresence, Reorder, motion } from "motion/react";
import { LuPlus } from "react-icons/lu";
import type { Field } from "../../lib/latte";
import { useSaveFields, useSettings } from "../../lib/latte/settings";
import { fieldInfo, missingRoute, newField } from "../../lib/fields";
import FieldCard, { type Row } from "./field-card";
import Dialog from "../core/dialog";
import Tooltip from "../core/tooltip";
import warning from "../../assets/icons/warning.webp";
import FieldPicker from "./field-picker";
import FieldPage from "./field-page";

let nextKey = 0;
const toRows = (fields: Field[]): Row[] => fields.map((field) => ({ key: String(nextKey++), field }));
const same = (rows: Row[], fields: Field[]) => JSON.stringify(rows.map((r) => r.field)) === JSON.stringify(fields);

export default function FieldList() {
  const settings = useSettings();
  const save = useSaveFields();
  const [rows, setRows] = useState<Row[]>([]);
  const [adding, setAdding] = useState(false);
  const [open, setOpen] = useState<string | null>(null);
  const [deleting, setDeleting] = useState<Row | null>(null);

  const saved = settings.data?.fields;
  useEffect(() => {
    if (saved && !same(rows, saved)) setRows(toRows(saved));
  }, [saved]);

  if (settings.isPending) return null;
  if (settings.error) return <p className="p-3 text-red-400">{String(settings.error)}</p>;
  const { patterns, paths } = settings.data;

  const commit = (next: Row[]) => {
    setRows(next);
    save.mutate(next.map((r) => r.field));
  };
  const current = rows.find((r) => r.key === open);

  return (
    <div className="relative h-full overflow-hidden">
      <AnimatePresence mode="wait" initial={false}>
        {current ? (
          <FieldPage
            key={current.key}
            value={current.field}
            patterns={patterns}
            paths={paths}
            onChange={(field) => commit(rows.map((r) => (r === current ? { ...r, field } : r)))}
            onRemove={() => setDeleting(current)}
            onBack={() => setOpen(null)}
          />
        ) : (
          <motion.div
            key="list"
            className="flex h-full flex-col gap-1.5 overflow-y-auto overflow-x-hidden p-2"
            initial={{ opacity: 0, x: -16 }}
            animate={{ opacity: 1, x: 0 }}
            exit={{ opacity: 0, x: -16 }}
            transition={{ duration: 0.15, ease: "easeOut" }}
          >
            {save.error && <p className="text-sm text-red-400">Couldn't save: {String(save.error)}</p>}
            <AnimatePresence>
              {rows.length === 0 && (
                <motion.p
                  key="empty"
                  className="pointer-events-none absolute inset-0 grid place-items-center text-sm text-white/35"
                  initial={{ opacity: 0 }}
                  animate={{ opacity: 1, transition: { delay: 0.35 } }}
                  exit={{ opacity: 0, transition: { duration: 0.1 } }}
                >
                  No fields yet. Add one to start gathering.
                </motion.p>
              )}
            </AnimatePresence>

            <Reorder.Group axis="y" values={rows} onReorder={setRows} className="flex flex-col gap-1.5">
              <AnimatePresence initial={false}>
              {rows.map((row, i) => (
                <FieldCard
                  key={row.key}
                  row={row}
                  index={i}
                  missing={missingRoute(row.field.field, paths)}
                  onEdit={() => setOpen(row.key)}
                  onRemove={() => setDeleting(row)}
                  onDragEnd={() => commit(rows)}
                />
              ))}
              </AnimatePresence>
            </Reorder.Group>

            <div className="h-12 shrink-0" />
            <div className="pointer-events-none sticky bottom-0 mt-auto flex shrink-0 justify-end">
              <Tooltip text="Add new field">
                <motion.button
                  aria-label="Add new field"
                  onClick={() => setAdding(true)}
                  whileHover={{ scale: 1.06 }}
                  whileTap={{ scale: 0.92 }}
                  className="pointer-events-auto grid size-10 cursor-pointer place-items-center rounded-full border border-sky-300/30 bg-sky-600 text-xl text-white transition-colors hover:bg-sky-500"
                >
                  <LuPlus />
                </motion.button>
              </Tooltip>
            </div>
          </motion.div>
        )}
      </AnimatePresence>

      <Dialog
        open={!!deleting}
        icon={warning}
        title="Delete this field?"
        yes="Yes, Delete"
        no="No, Keep It"
        onNo={() => setDeleting(null)}
        onYes={() => {
          const row = deleting;
          setDeleting(null);
          if (!row) return;
          const remove = () => setRows((now) => {
            const next = now.filter((r) => r.key !== row.key);
            save.mutate(next.map((r) => r.field));
            return next;
          });
          if (open === row.key) {
            setOpen(null);
            setTimeout(remove, 350);
          } else remove();
        }}
      >
        Are you sure you want to delete {deleting ? fieldInfo(deleting.field.field).name : "this field"} from your rotation? This can't be undone.
      </Dialog>

      <AnimatePresence>
        {adding && (
          <FieldPicker
            key="add"
            paths={paths}
            onClose={() => setAdding(false)}
            onPick={(id) => {
              const [row] = toRows([newField(id, patterns.includes("zigzag") ? "zigzag" : (patterns[0] ?? ""))]);
              commit([...rows, row]);
              setAdding(false);
              setOpen(row.key);
            }}
          />
        )}
      </AnimatePresence>
    </div>
  );
}
