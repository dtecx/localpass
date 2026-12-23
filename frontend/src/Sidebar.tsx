import { Lock, Plus, SlidersHorizontal, TriangleAlert } from "lucide-react";
import { type CSSProperties, type KeyboardEvent, type RefObject, useRef } from "react";
import { Service } from "../bindings/localpass/internal/app";
import type { Summary } from "../bindings/localpass/internal/vault";
import { Button } from "./ui";

type Props = {
  search: RefObject<HTMLInputElement | null>;
  query: string;
  entries: Summary[];
  selected?: Summary;
  locked: boolean; // while an entry is edited, so that a stray click does not lose the changes
  onQuery: (query: string) => void;
  onSelect: (id: string) => void;
  onCopy: (entry: Summary) => void;
  onNew: () => void;
  onSettings: () => void;
};

export default function Sidebar(props: Props) {
  const { search, query, entries, selected, onSelect, onCopy } = props;
  const list = useRef<HTMLUListElement>(null);

  // The arrows move between the search field and the entries, and Enter copies.
  function onKeyDown(event: KeyboardEvent) {
    if (event.key === "Enter" && selected) {
      event.preventDefault();
      onCopy(selected);
      return;
    }
    const step = { ArrowDown: 1, ArrowUp: -1 }[event.key];
    if (!step || !list.current) return;
    event.preventDefault();
    const rows = [...list.current.querySelectorAll("button")];
    const next = rows.findIndex((row) => row === document.activeElement) + step;
    if (next < 0) search.current?.focus();
    else rows[Math.min(next, rows.length - 1)]?.focus();
  }

  const damaged = entries.filter((entry) => entry.damaged).length;
  const count = `${entries.length} ${entries.length === 1 ? "entry" : "entries"}`;

  return (
    <aside
      inert={props.locked}
      className="on-cloth flex w-80 shrink-0 flex-col bg-cloth text-paper transition-opacity inert:opacity-60"
    >
      <div className="flex gap-1 p-3 pl-7">
        <input
          ref={search}
          type="search"
          aria-label="Search"
          placeholder="Search"
          autoComplete="off"
          spellCheck={false}
          value={query}
          onChange={(e) => props.onQuery(e.target.value)}
          onKeyDown={onKeyDown}
          className="h-9 min-w-0 flex-1 rounded-md bg-cloth-deep px-3 select-text placeholder:text-mint"
        />
        <Button kind="onCloth" className="px-2.5" aria-label="New entry" title="New entry (Ctrl+N)" onClick={props.onNew}>
          <Plus />
        </Button>
      </div>

      <ul ref={list} onKeyDown={onKeyDown} className="min-h-0 flex-1 overflow-y-auto">
        {entries.map((entry, row) => (
          <Row key={entry.id} entry={entry} row={row} selected={entry === selected} onSelect={() => onSelect(entry.id)} />
        ))}
      </ul>

      <div className="flex items-center gap-1 p-3 pl-7">
        <p className="mr-auto text-sm text-mint">
          {count}
          {query ? " found" : damaged ? `, ${damaged} damaged` : entries.length > 0 && ", all intact"}
        </p>
        <Button kind="onCloth" className="px-2.5" aria-label="Settings" title="Settings" onClick={props.onSettings}>
          <SlidersHorizontal />
        </Button>
        <Button kind="onCloth" className="px-2.5" title="Lock (Ctrl+L)" onClick={() => Service.Lock()}>
          <Lock />
          Lock
        </Button>
      </div>
    </aside>
  );
}

type RowProps = { entry: Summary; row: number; selected: boolean; onSelect: () => void };

function Row({ entry, row, selected, onSelect }: RowProps) {
  return (
    <li className="pr-3">
      <button
        type="button"
        aria-current={selected}
        tabIndex={selected ? 0 : -1}
        onClick={onSelect}
        onFocus={onSelect}
        style={{ "--row": row } as CSSProperties}
        className="flex h-14 w-full rounded-r-md text-left hover:bg-cloth-light aria-current:bg-paper aria-current:text-ink"
      >
        {entry.damaged ? (
          <span className="edge-break">
            <TriangleAlert className="size-4" />
          </span>
        ) : (
          <span className={`edge ${selected ? "w-10" : ""}`} />
        )}
        <span className="grid min-w-0 flex-1 content-center px-3">
          <span className="truncate font-semibold">{entry.damaged ? "Damaged entry" : entry.title}</span>
          <span className={`truncate text-sm ${selected ? "text-ink-soft" : "text-mint"}`}>
            {entry.damaged ? "Failed the integrity check" : entry.username || entry.url}
          </span>
        </span>
      </button>
    </li>
  );
}
