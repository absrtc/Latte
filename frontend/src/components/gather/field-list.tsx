import { useEffect, useState } from "react";
import { AnimatePresence, Reorder, motion } from "motion/react";
import { LuPlus } from "react-icons/lu";
import type { Field } from "../../lib/latte";
import { useSaveFields, useSettings } from "../../lib/latte/settings";
import { missingRoute, newField } from "../../lib/fields";
import FieldCard, { type Row } from "./field-card";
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
            onRemove={() => {
              commit(rows.filter((r) => r !== current));
              setOpen(null);
            }}
            onBack={() => setOpen(null)}
          />
        ) : (
          <motion.div
            key="list"
            className="flex h-full flex-col gap-1.5 overflow-y-auto p-2"
            initial={{ opacity: 0, x: -16 }}
            animate={{ opacity: 1, x: 0 }}
            exit={{ opacity: 0, x: -16 }}
            transition={{ duration: 0.15, ease: "easeOut" }}
          >
            {save.error && <p className="text-sm text-red-400">Couldn't save: {String(save.error)}</p>}
            {rows.length === 0 && <p className="p-1 text-white/60">No fields yet. Add one to start gathering.</p>}

            <Reorder.Group axis="y" values={rows} onReorder={setRows} className="flex flex-col gap-1.5">
              {rows.map((row, i) => (
                <FieldCard
                  key={row.key}
                  row={row}
                  index={i}
                  missing={missingRoute(row.field.field, paths)}
                  onEdit={() => setOpen(row.key)}
                  onRemove={() => commit(rows.filter((r) => r !== row))}
                  onDragEnd={() => commit(rows)}
                />
              ))}
            </Reorder.Group>

            <button
              onClick={() => setAdding(true)}
              className="flex shrink-0 cursor-pointer flex-row items-center justify-center gap-2 rounded-md border border-dashed border-white/15 py-2 text-white/60 transition-colors hover:bg-white/5 hover:text-white"
            >
              <LuPlus /> Add field
            </button>
          </motion.div>
        )}
      </AnimatePresence>

      <AnimatePresence>
        {adding && (
          <FieldPicker
            key="add"
            paths={paths}
            onClose={() => setAdding(false)}
            onPick={(id) => {
              const [row] = toRows([newField(id, patterns[0] ?? "")]);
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
