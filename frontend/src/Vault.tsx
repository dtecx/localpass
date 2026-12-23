import { FileDown } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { Service } from "../bindings/localpass/internal/app";
import type { Fields, Health, Summary } from "../bindings/localpass/internal/vault";
import Details from "./Details";
import EntryForm from "./EntryForm";
import { fieldName, kinds } from "./kinds";
import List from "./List";
import Nav from "./Nav";
import { sectionsOf } from "./sections";
import Settings from "./Settings";
import { Button, Confirm, ErrorText, useAction } from "./ui";

type Props = { path: string; onRestore: () => Promise<void> };

// Vault is the open book: the sections on the spine, then the entries, then one page.
export default function Vault({ path, onRestore }: Props) {
  const [query, setQuery] = useState("");
  const [lists, setLists] = useState<{ all: Summary[]; found: Summary[] }>();
  const [health, setHealth] = useState<Health>();
  const [changes, setChanges] = useState(0); // grows with every change, to load the lists again
  const [key, setKey] = useState("all"); // of the open section
  const [selectedId, setSelectedId] = useState("");
  const [page, setPage] = useState<"entry" | "new" | "edit" | "settings">("entry");
  const [notice, setNotice] = useState({ text: "", number: 0 });
  const { error, run } = useAction();
  const search = useRef<HTMLInputElement>(null);
  const editing = page === "new" || page === "edit";

  useEffect(() => {
    let latest = true;
    run(async () => {
      const [all, found] = await Promise.all([Service.Search(""), query ? Service.Search(query) : []]);
      if (latest) setLists({ all: all ?? [], found: found ?? [] });
    });
    return () => {
      latest = false; // the answer comes too late, there is a newer query
    };
  }, [query, changes]);

  useEffect(() => {
    if (key === "health") run(async () => setHealth(await Service.Health()));
  }, [key, changes]);

  const sections = sectionsOf(lists?.all ?? [], health);
  const section = Object.values(sections).flat().find((section) => section.key === key) ?? sections.main[0];
  const entries = query ? (lists?.found ?? []).filter((entry) => !entry.deletedAt) : section.entries;
  const selected = entries.find((entry) => entry.id === selectedId) ?? entries[0];

  useEffect(() => {
    function shortcut(event: KeyboardEvent) {
      if (!event.ctrlKey || event.altKey || event.shiftKey) return;
      const entry = page === "entry" && selected?.kind === "login" && !selected.deletedAt ? selected : undefined;
      const action = {
        f: () => search.current?.select(),
        n: () => page !== "edit" && setPage("new"),
        l: () => Service.Lock(),
        b: () => entry && copy(entry, "username"),
        u: () => entry && run(() => Service.OpenWebsite(entry.id)),
        t: () => entry && run(() => Service.Type(entry.id)),
      }[event.key];
      if (!action) return;
      event.preventDefault();
      action();
    }
    addEventListener("keydown", shortcut);
    return () => removeEventListener("keydown", shortcut);
  });

  useEffect(() => {
    // A password selected and copied by hand gets the same protection as with the Copy button.
    function onCopy(event: ClipboardEvent) {
      const text = String(getSelection());
      if (!text) return;
      event.preventDefault();
      run(async () => {
        await Service.CopyText(text);
        copied("the selected text");
      });
    }
    document.addEventListener("copy", onCopy);
    return () => document.removeEventListener("copy", onCopy);
  }, []);

  const ready = lists !== undefined;
  useEffect(() => {
    if (!editing) search.current?.focus();
  }, [editing, ready]);

  if (!lists) return <p className="p-12 text-paper">{error}</p>;

  function select(id: string) {
    setSelectedId(id);
    setPage("entry");
  }

  function openSection(key: string) {
    setKey(key);
    setQuery("");
    select("");
  }

  function copied(what: string) {
    setNotice((n) => ({ text: `Copied ${what}. It can be pasted for 20 seconds.`, number: n.number + 1 }));
  }

  function copy(entry: Summary, field: string) {
    run(async () => {
      await Service.Copy(entry.id, field);
      copied(`the ${fieldName(entry.kind, field)} of ${entry.title}`);
    });
  }

  const reload = () => setChanges((n) => n + 1);

  return (
    <div className="flex h-full">
      <Nav
        sections={sections}
        current={page === "settings" ? "settings" : section.key}
        locked={editing}
        onSelect={openSection}
        onSettings={() => setPage("settings")}
      />
      <List
        search={search}
        query={query}
        entries={entries}
        problems={new Map(key === "health" ? health?.problems?.map((problem) => [problem.id, problem]) : [])}
        selected={page === "entry" ? selected : undefined}
        locked={editing}
        footer={<Footer section={section.key} query={query} entries={entries} checked={health?.checked} onEmptied={reload} />}
        onQuery={(text) => {
          setQuery(text);
          setKey("all"); // the search looks everywhere
          setPage("entry");
        }}
        onSelect={select}
        onCopy={(entry) => {
          const main = kinds[entry.kind]?.main;
          if (main) copy(entry, main);
        }}
        onNew={() => setPage("new")}
      />
      <main className="flex min-w-0 flex-1 flex-col bg-paper">
        <div className="min-h-0 flex-1 overflow-y-auto px-4 py-10 lg:px-10 [scrollbar-gutter:stable_both-edges]">
          <div className="mx-auto max-w-xl">
            {page === "settings" && <Settings path={path} onRestore={onRestore} onImported={reload} />}
            {editing && (
              <EntryForm
                id={page === "edit" ? selected.id : ""}
                start={section.fields}
                folders={sections.folders.map((folder) => folder.name)}
                onSaved={(id, saved) => {
                  const wanted = Object.entries(section.fields ?? {});
                  const belongs = wanted.every(([name, value]) => saved[name as keyof Fields] === value);
                  if (!belongs || (page === "new" && !section.fields)) setKey("all"); // where every entry is
                  setQuery("");
                  reload();
                  select(id);
                }}
                onCancel={() => setPage("entry")}
              />
            )}
            {page === "entry" && selected && (
              <Details
                key={selected.id}
                entry={selected}
                problem={key === "health" ? health?.problems?.find((problem) => problem.id === selected.id) : undefined}
                onCopy={(field) => copy(selected, field)}
                onEdit={() => setPage("edit")}
                onChanged={reload}
                onRemoved={() => {
                  reload();
                  select("");
                  search.current?.focus(); // the button that had it is gone
                }}
              />
            )}
            {page === "entry" && !selected && (
              <Nothing
                section={section.key}
                query={query}
                checked={health?.checked}
                onNew={() => setPage("new")}
                onImport={() => setPage("settings")}
              />
            )}
          </div>
        </div>
        {error && (
          <div className="px-4 py-3 lg:px-10">
            <ErrorText>{error}</ErrorText>
          </div>
        )}
        {notice.text && !error && (
          <div role="status" key={notice.number} className="bg-paper-dim">
            <div className="px-4 py-3 lg:px-10">
              <p className="mx-auto max-w-xl">{notice.text}</p>
            </div>
            <div className="countdown" onAnimationEnd={() => setNotice((n) => ({ ...n, text: "" }))} />
          </div>
        )}
      </main>
    </div>
  );
}

type FooterProps = { section: string; query: string; entries: Summary[]; checked?: number; onEmptied: () => void };

function Footer({ section, query, entries, checked, onEmptied }: FooterProps) {
  const { error, run } = useAction();
  const damaged = entries.filter((entry) => entry.damaged).length;
  const count = entries.length === 1 ? "1 entry" : `${entries.length} entries`;

  if (query) return `${count} found`;
  if (section === "health") return checked !== undefined && `${checked} passwords checked`;
  if (section === "trash" && entries.length > 0) {
    return error || (
      <Confirm
        kind="onCloth"
        question="For good?"
        yes="Delete"
        no="Keep"
        onYes={() => run(async () => (await Service.EmptyTrash(), onEmptied()))}
      >
        Empty the trash
      </Confirm>
    );
  }
  return `${count}${damaged ? `, ${damaged} damaged` : section === "all" && entries.length > 0 ? ", all intact" : ""}`;
}

type NothingProps = { section: string; query: string; checked?: number; onNew: () => void; onImport: () => void };

// Nothing is the page of a section without entries.
function Nothing({ section, query, checked, onNew, onImport }: NothingProps) {
  if (query) return <p>Nothing matches “{query}”.</p>;
  if (section === "trash") return <p>The trash is empty.</p>;
  if (section === "favorites") return <p>No favourites yet. Press the star next to the title of an entry to add it here.</p>;
  if (section === "health") {
    if (checked === undefined) return null; // still checking
    return (
      <div className="grid gap-4">
        <h1 className="text-xl font-bold">No problems found</h1>
        <p>None of the {checked} passwords is easy to guess, used twice, over three years old or sent without encryption.</p>
      </div>
    );
  }
  return (
    <div className="grid justify-items-start gap-4">
      <h1 className="text-xl font-bold">Your vault is empty</h1>
      <p>Start with your e-mail account. Whoever gets into it can reset most of your other passwords.</p>
      <Button kind="primary" onClick={onNew}>
        Add the first entry
      </Button>
      <p className="mt-4">Are your passwords in a browser or in another password manager?</p>
      <Button onClick={onImport}>
        <FileDown />
        Import them
      </Button>
    </div>
  );
}
