import { useEffect, useRef, useState } from "react";
import { Service } from "../bindings/localpass/internal/app";
import type { Summary } from "../bindings/localpass/internal/vault";
import Details, { type Copied } from "./Details";
import EntryForm from "./EntryForm";
import Settings from "./Settings";
import Sidebar from "./Sidebar";
import { Button, ErrorText, useAction } from "./ui";

// Vault is the open book: the entries on the left, one page on the right.
export default function Vault({ path }: { path: string }) {
  const [query, setQuery] = useState("");
  const [entries, setEntries] = useState<Summary[]>();
  const [changes, setChanges] = useState(0); // grows with every change, to load the list again
  const [selectedId, setSelectedId] = useState("");
  const [page, setPage] = useState<"entry" | "new" | "edit" | "settings">("entry");
  const [notice, setNotice] = useState({ text: "", number: 0 });
  const { error, run } = useAction();
  const search = useRef<HTMLInputElement>(null);
  const editing = page === "new" || page === "edit";

  useEffect(() => {
    let latest = true;
    run(async () => {
      const found = await Service.Search(query);
      if (latest) setEntries(found ?? []);
    });
    return () => {
      latest = false; // the answer comes too late, there is a newer query
    };
  }, [query, changes]);

  useEffect(() => {
    function shortcut(event: KeyboardEvent) {
      if (!event.ctrlKey || event.altKey || event.shiftKey) return;
      const action = {
        f: () => search.current?.select(),
        n: () => setPage((page) => (page === "edit" ? page : "new")),
        l: () => Service.Lock(),
      }[event.key];
      if (!action) return;
      event.preventDefault();
      action();
    }
    addEventListener("keydown", shortcut);
    return () => removeEventListener("keydown", shortcut);
  }, []);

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

  const ready = entries !== undefined;
  useEffect(() => {
    if (!editing) search.current?.focus();
  }, [editing, ready]);

  if (!entries) return <p className="p-12 text-paper">{error}</p>;
  const selected = entries.find((entry) => entry.id === selectedId) ?? entries[0];

  function select(id: string) {
    setSelectedId(id);
    setPage("entry");
  }

  function copied(what: string) {
    setNotice((n) => ({ text: `Copied ${what}. It can be pasted for 20 seconds.`, number: n.number + 1 }));
  }

  function copy(entry: Summary, what: Copied) {
    if (entry.damaged) return;
    run(async () => {
      await (what === "password" ? Service.CopyPassword(entry.id) : Service.CopyUsername(entry.id));
      copied(`the ${what} of ${entry.title}`);
    });
  }

  function reload(id: string) {
    setQuery("");
    setChanges(changes + 1);
    select(id);
  }

  return (
    <div className="flex h-full">
      <Sidebar
        search={search}
        query={query}
        entries={entries}
        selected={page === "entry" ? selected : undefined}
        locked={editing}
        onQuery={(text) => {
          setQuery(text);
          setPage("entry");
        }}
        onSelect={select}
        onCopy={(entry) => copy(entry, "password")}
        onNew={() => setPage("new")}
        onSettings={() => setPage("settings")}
      />
      <main className="flex min-w-0 flex-1 flex-col bg-paper">
        <div className="min-h-0 flex-1 overflow-y-auto px-6 py-10 lg:px-12 [scrollbar-gutter:stable_both-edges]">
          <div className="mx-auto max-w-xl">
            {page === "settings" && <Settings path={path} />}
            {editing && (
              <EntryForm
                id={page === "edit" ? selected.id : ""}
                onSaved={reload}
                onCancel={() => setPage("entry")}
              />
            )}
            {page === "entry" && selected && (
              <Details
                key={`${selected.id} ${changes}`}
                entry={selected}
                onCopy={(what) => copy(selected, what)}
                onEdit={() => setPage("edit")}
                onDeleted={() => {
                  reload("");
                  search.current?.focus(); // the button that had it is gone
                }}
              />
            )}
            {page === "entry" && !selected && query === "" && <Empty onNew={() => setPage("new")} />}
            {page === "entry" && !selected && query !== "" && <p>Nothing matches “{query}”.</p>}
          </div>
        </div>
        {error && (
          <div className="px-6 py-3 lg:px-12">
            <ErrorText>{error}</ErrorText>
          </div>
        )}
        {notice.text && !error && (
          <div role="status" key={notice.number} className="bg-paper-dim">
            <div className="px-6 py-3 lg:px-12">
              <p className="mx-auto max-w-xl">{notice.text}</p>
            </div>
            <div className="countdown" onAnimationEnd={() => setNotice((n) => ({ ...n, text: "" }))} />
          </div>
        )}
      </main>
    </div>
  );
}

function Empty({ onNew }: { onNew: () => void }) {
  return (
    <div className="grid justify-items-start gap-4">
      <h1 className="text-xl font-bold">Your vault is empty</h1>
      <p>Start with your e-mail account. Whoever gets into it can reset most of your other passwords.</p>
      <Button kind="primary" onClick={onNew}>
        Add the first entry
      </Button>
    </div>
  );
}
