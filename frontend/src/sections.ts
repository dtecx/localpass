import { BookOpen, Folder, type LucideIcon, ShieldCheck, Star, Trash2 } from "lucide-react";
import type { Fields, Health, Problem, Summary } from "../bindings/localpass/internal/vault";
import { kinds } from "./kinds";

// Section is one item of the menu with the entries that it shows.
export type Section = {
  key: string;
  name: string;
  icon: LucideIcon;
  entries: Summary[];
  fields?: Partial<Fields>; // what a new entry needs to belong here
};

export type Sections = Record<"main" | "folders" | "tools", Section[]>;

// sectionsOf divides the entries. Kinds and folders appear only when they have some.
export function sectionsOf(all: Summary[], health?: Health): Sections {
  const kept = all.filter((entry) => !entry.deletedAt);
  const folders = [...new Set(kept.map((entry) => entry.folder))].filter(Boolean).sort((a, b) => a.localeCompare(b));
  const problems = health?.problems ?? [];

  const main: Section[] = [
    { key: "all", name: "All entries", icon: BookOpen, entries: kept },
    { key: "favorites", name: "Favourites", icon: Star, entries: kept.filter((entry) => entry.favorite), fields: { favorite: true } },
    ...Object.entries(kinds).map(([kind, { plural, icon }]) => ({
      key: kind,
      name: plural,
      icon,
      entries: kept.filter((entry) => entry.kind === kind),
      fields: { kind },
    })),
  ];
  return {
    main: main.filter(({ key, entries }) => entries.length > 0 || key === "all" || key === "favorites"),
    folders: folders.map((folder) => ({
      key: `folder ${folder}`,
      name: folder,
      icon: Folder,
      entries: kept.filter((entry) => entry.folder === folder),
      fields: { folder },
    })),
    tools: [
      {
        key: "health",
        name: "Password check",
        icon: ShieldCheck,
        entries: problems.flatMap(({ id }) => kept.find((entry) => entry.id === id) ?? []),
      },
      { key: "trash", name: "Trash", icon: Trash2, entries: all.filter((entry) => entry.deletedAt) },
    ],
  };
}

// problemNames are the short names of what is wrong with a password.
export function problemNames({ weak, reused, old, unencrypted }: Problem) {
  return [weak && "easy to guess", reused > 0 && "reused", old && "old", unencrypted && "sent without encryption"]
    .filter(Boolean)
    .join(", ");
}
