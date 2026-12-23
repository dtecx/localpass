import { Plus, Star, TriangleAlert } from "lucide-react";
import { type CSSProperties, type KeyboardEvent, type ReactNode, type RefObject, useRef } from "react";
import type { Problem, Summary } from "../bindings/localpass/internal/vault";
import { kinds } from "./kinds";
import { problemNames } from "./sections";
import { Button } from "./ui";

type Props = {
  search: RefObject<HTMLInputElement | null>;
  query: string;
  entries: Summary[];
  problems: Map<string, Problem>; // shown instead of the usernames
  selected?: Summary;
  locked: boolean; // while an entry is edited, so that a stray click does not lose the changes
  footer: ReactNode;
  onQuery: (query: string) => void;
  onSelect: (id: string) => void;
  onCopy: (entry: Summary) => void;
  onNew: () => void;
};

export default function List(props: Props) {
  const { search, query, entries, problems, selected, onSelect, onCopy } = props;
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

  return (
    <aside
      inert={props.locked}
      className="on-cloth flex w-66 shrink-0 flex-col bg-cloth text-paper transition-opacity inert:opacity-60 lg:w-76"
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
          <Row
            key={entry.id}
            entry={entry}
            problem={problems.get(entry.id)}
            row={row}
            selected={entry === selected}
            onSelect={() => onSelect(entry.id)}
          />
        ))}
      </ul>

      <div className="flex min-h-15 items-center gap-1 p-3 pl-7 text-sm text-mint">{props.footer}</div>
    </aside>
  );
}

type RowProps = { entry: Summary; problem?: Problem; row: number; selected: boolean; onSelect: () => void };

function Row({ entry, problem, row, selected, onSelect }: RowProps) {
  const { name, icon: Icon } = kinds[entry.kind] ?? kinds.login; // a damaged entry has no kind
  return (
    <li className="pr-3">
      <button
        type="button"
        aria-current={selected}
        tabIndex={selected ? 0 : -1}
        onClick={onSelect}
        onFocus={onSelect}
        style={{ "--row": row } as CSSProperties}
        className="flex h-14 w-full rounded-r-md text-left text-mint hover:bg-cloth-light aria-current:bg-paper aria-current:text-ink-soft"
      >
        {entry.damaged ? (
          <span className="edge-break">
            <TriangleAlert className="size-4" />
          </span>
        ) : (
          <span className={`edge ${selected ? "w-10" : ""}`} />
        )}
        <span className="grid min-w-0 flex-1 content-center px-3">
          <span className={`truncate font-semibold ${selected ? "text-ink" : "text-paper"}`}>
            {entry.damaged ? "Damaged entry" : entry.title}
          </span>
          <span className={`truncate text-sm ${problem ? "first-letter:uppercase" : ""}`}>
            {entry.damaged ? "Failed the integrity check" : problem ? problemNames(problem) : entry.username || entry.url}
          </span>
        </span>
        <span className="flex items-center gap-2 pr-3 [&>svg]:size-4">
          {entry.favorite && <Star className="fill-current" aria-label="Favourite" />}
          {!entry.damaged && entry.kind !== "login" && <Icon aria-label={name} />}
        </span>
      </button>
    </li>
  );
}
