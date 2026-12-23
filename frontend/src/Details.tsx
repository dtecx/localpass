import { Copy, CornerDownLeft, Eye, EyeOff, Pencil, Trash2 } from "lucide-react";
import { type ReactNode, useEffect, useState } from "react";
import { type Details as EntryDetails, Service } from "../bindings/localpass/internal/app";
import type { Summary } from "../bindings/localpass/internal/vault";
import { Button, ErrorText, useAction } from "./ui";

export type Copied = "username" | "password";

type Props = { entry: Summary; onCopy: (what: Copied) => void; onEdit: () => void; onDeleted: () => void };

export default function Details({ entry, onCopy, onEdit, onDeleted }: Props) {
  const [details, setDetails] = useState<EntryDetails>();
  const [password, setPassword] = useState<string>(); // set while it is visible
  const { error, run } = useAction();

  useEffect(() => {
    if (!entry.damaged) run(async () => setDetails(await Service.Get(entry.id)));
  }, [entry]);

  const remove = () => run(async () => (await Service.Delete(entry.id), onDeleted()));

  if (entry.damaged) {
    return (
      <div className="grid justify-items-start gap-4">
        <h1 className="text-xl font-bold">This entry is damaged</h1>
        <p>
          It failed the integrity check: its data in the vault file is not what LocalPass saved. The disk may be
          failing, or someone changed the file.
        </p>
        <p>The other entries are not affected. To get this one back, restore the vault file from a backup.</p>
        <ErrorText>{error}</ErrorText>
        <Delete onDelete={remove} />
      </div>
    );
  }

  const toggle = () => run(async () => setPassword(password === undefined ? await Service.Password(entry.id) : undefined));

  return (
    <article>
      <h1 className="text-xl font-bold break-words select-text">{entry.title}</h1>
      <p className="min-h-6 break-all text-ink-soft select-text">{entry.url}</p>

      <dl className="mt-7">
        <Item name="Username" actions={entry.username && <Button onClick={() => onCopy("username")}><Copy />Copy</Button>}>
          <span className="break-all select-text">{entry.username || <None />}</span>
        </Item>
        <Item
          name="Password"
          actions={
            <>
              <Button onClick={toggle}>
                {password === undefined ? <Eye /> : <EyeOff />}
                {password === undefined ? "Show" : "Hide"}
              </Button>
              <Button kind="primary" title="Copy (Enter in the search or the list)" onClick={() => onCopy("password")}>
                <Copy />
                Copy
                <CornerDownLeft className="opacity-70" />
              </Button>
            </>
          }
        >
          <div className="relative min-h-11">
            <p className="py-2 font-mono text-lg break-all select-text">{password === "" ? <None /> : password && <Characters text={password} />}</p>
            <div className="seal" data-open={password !== undefined}>
              <span className="rounded-sm bg-paper px-3 text-lg tracking-widest" role="img" aria-label="Hidden">
                ••••••••
              </span>
            </div>
          </div>
        </Item>
        <Item name="Notes">
          <p className="break-words whitespace-pre-wrap select-text">{details?.notes || (details && <None />)}</p>
        </Item>
      </dl>

      <ErrorText>{error}</ErrorText>
      <div className="mt-8 flex flex-wrap items-center gap-2">
        <Button onClick={onEdit}>
          <Pencil />
          Edit
        </Button>
        <Delete onDelete={remove} />
        <p className="ml-auto text-sm text-ink-soft">{details && dates(details)}</p>
      </div>
    </article>
  );
}

function Item({ name, actions, children }: { name: string; actions?: ReactNode; children: ReactNode }) {
  return (
    <div className="border-t border-line py-4">
      <dt className="mb-1 text-sm text-ink-soft">{name}</dt>
      <dd className="flex items-start gap-3">
        <div className="min-w-0 flex-1 self-center">{children}</div>
        <div className="flex gap-2">{actions}</div>
      </dd>
    </div>
  );
}

const None = () => <span className="text-ink-soft">None</span>;

// Characters shows digits and symbols in other colours than letters.
function Characters({ text }: { text: string }) {
  return [...text].map((c, i) => (
    <span key={i} className={/\p{L}/u.test(c) ? "" : /\d/.test(c) ? "text-coral" : "text-ochre"}>
      {c}
    </span>
  ));
}

function Delete({ onDelete }: { onDelete: () => void }) {
  const [asking, setAsking] = useState<boolean>(); // false after Keep, which gives the focus back to Delete
  if (!asking) {
    return (
      <Button autoFocus={asking === false} onClick={() => setAsking(true)}>
        <Trash2 />
        Delete
      </Button>
    );
  }
  return (
    <div
      role="alertdialog"
      aria-label="Delete this entry for good?"
      className="flex items-center gap-2"
      onKeyDown={(e) => e.key === "Escape" && setAsking(false)}
    >
      <span className="font-semibold">Delete it for good?</span>
      <Button kind="danger" onClick={onDelete}>
        Delete
      </Button>
      <Button autoFocus onClick={() => setAsking(false)}>
        Keep
      </Button>
    </div>
  );
}

function dates({ createdAt, updatedAt }: EntryDetails) {
  const [added, changed] = [createdAt, updatedAt].map((time) =>
    new Date(time).toLocaleDateString("en-GB", { day: "numeric", month: "long", year: "numeric" }),
  );
  return added === changed ? `Added ${added}` : `Added ${added}, changed ${changed}`;
}
