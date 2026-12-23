import { Lock, SlidersHorizontal } from "lucide-react";
import { Service } from "../bindings/localpass/internal/app";
import type { Section, Sections } from "./sections";

type Props = {
  sections: Sections;
  current: string; // the key of the open section, or "settings"
  locked: boolean; // while an entry is edited, so that a stray click does not lose the changes
  onSelect: (key: string) => void;
  onSettings: () => void;
};

// Nav is the spine of the book. The open section has the colour of the list next to it.
export default function Nav({ sections, current, locked, onSelect, onSettings }: Props) {
  const items = (group: Section[]) =>
    group.map(({ key, name, icon: Icon, entries }) => (
      <li key={key}>
        <button type="button" className="nav-item" aria-current={key === current} onClick={() => onSelect(key)}>
          <Icon />
          <span className="truncate">{name}</span>
          <span className="ml-auto text-sm tabular-nums">{entries.length || ""}</span>
        </button>
      </li>
    ));

  return (
    <nav
      inert={locked}
      aria-label="Sections"
      className="on-cloth flex w-50 shrink-0 flex-col bg-cloth-deep pl-2 text-mint transition-opacity inert:opacity-60"
    >
      <div className="min-h-0 flex-1 overflow-y-auto pt-3">
        <ul>{items(sections.main)}</ul>
        {sections.folders.length > 0 && <h2 className="mt-5 mb-1 px-3 text-sm">Folders</h2>}
        <ul>{items(sections.folders)}</ul>
      </div>
      <ul className="py-3">
        {items(sections.tools)}
        <li>
          <button type="button" className="nav-item" aria-current={current === "settings"} onClick={onSettings}>
            <SlidersHorizontal />
            Settings
          </button>
        </li>
        <li>
          <button type="button" className="nav-item" title="Lock (Ctrl+L)" onClick={() => Service.Lock()}>
            <Lock />
            Lock
          </button>
        </li>
      </ul>
    </nav>
  );
}
