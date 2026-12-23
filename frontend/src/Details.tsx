import { ArchiveRestore, Copy, CornerDownLeft, ExternalLink, Eye, EyeOff, Keyboard, Pencil, Star, Trash2 } from "lucide-react";
import { type ReactNode, useEffect, useState } from "react";
import { type Details as EntryDetails, type OneTimeCode, Service } from "../bindings/localpass/internal/app";
import type { Fields, OldPassword, Problem, Summary } from "../bindings/localpass/internal/vault";
import { kinds } from "./kinds";
import { Button, Confirm, ErrorText, useAction } from "./ui";

type Props = {
  entry: Summary;
  problem?: Problem;
  onCopy: (field: string) => void;
  onEdit: () => void;
  onChanged: () => void; // something has changed that the list shows
  onRemoved: () => void;
};

// Details is the page of one entry. It shows only the fields that are filled in.
export default function Details({ entry, problem, onCopy, onEdit, onChanged, onRemoved }: Props) {
  const [details, setDetails] = useState<EntryDetails>();
  const { error, run } = useAction();

  useEffect(() => {
    if (!entry.damaged) run(async () => setDetails(await Service.Get(entry.id)));
  }, [entry]);

  const remove = () => run(async () => (await Service.Delete(entry.id), onRemoved()));

  if (entry.damaged) {
    return (
      <div className="grid justify-items-start gap-4">
        <h1 className="text-xl font-bold">This entry is damaged</h1>
        <p>
          It failed the integrity check: its data in the vault file is not what LocalPass saved. The disk may be
          failing, or someone changed the file.
        </p>
        <p>The other entries are not affected. If you have a backup, you can get this one back from it.</p>
        <ErrorText>{error}</ErrorText>
        <Confirm question="Delete it for good?" yes="Delete" no="Keep" onYes={remove}>
          <Trash2 />
          Delete
        </Confirm>
      </div>
    );
  }
  if (!details) return <ErrorText>{error}</ErrorText>;

  const { fields, main } = kinds[entry.kind];
  const open = (field: keyof Fields) => {
    const name = fields[field]!;
    if (field === "totp") return <Code id={entry.id} onCopy={() => onCopy(field)} />;
    if (details.secrets?.includes(field)) {
      return <Secret id={entry.id} field={field} name={name} main={field === main} onCopy={() => onCopy(field)} />;
    }
    const text = field === "expires" ? details.expires : field === "url" ? entry.url : field === "username" ? entry.username : "";
    if (!text) return null;
    return (
      <Item
        name={name}
        actions={
          field === "url" ? (
            <Button title="Open in the browser (Ctrl+U)" onClick={() => run(() => Service.OpenWebsite(entry.id))}>
              <ExternalLink />
              Open
            </Button>
          ) : (
            field === "username" && (
              <Button title="Copy (Ctrl+B)" onClick={() => onCopy(field)}>
                <Copy />
                Copy
              </Button>
            )
          )
        }
      >
        <span className="break-all select-text">{text}</span>
      </Item>
    );
  };

  return (
    <article>
      <div className="flex items-start justify-between gap-3">
        <h1 className="min-w-0 text-xl font-bold break-words select-text">{entry.title}</h1>
        {!entry.deletedAt && (
          <Button
            kind="bare"
            className="-mr-2.5 px-2.5"
            aria-label="Favourite"
            aria-pressed={entry.favorite}
            title={entry.favorite ? "Remove from favourites" : "Add to favourites"}
            onClick={() => run(async () => (await Service.SetFavorite(entry.id, !entry.favorite), onChanged()))}
          >
            <Star className={entry.favorite ? "fill-butter" : ""} />
          </Button>
        )}
      </div>
      {problem && <Advice problem={problem} />}

      <dl className="mt-6 border-b border-line">
        {(Object.keys(fields) as (keyof Fields)[]).map((field) => {
          if (field === "totp" && !details.secrets?.includes("totp")) return null;
          return <div key={field}>{open(field)}</div>;
        })}
        {details.notes && (
          <Item name="Notes">
            <p className="break-words whitespace-pre-wrap select-text">{details.notes}</p>
          </Item>
        )}
        {details.oldPasswords > 0 && <OldPasswords id={entry.id} count={details.oldPasswords} />}
      </dl>
      <p className="mt-3 text-sm text-ink-soft">
        {entry.folder && `In the folder ${entry.folder}. `}
        {dates(details)}
      </p>

      <ErrorText>{error}</ErrorText>
      <div className="mt-6 flex flex-wrap items-center gap-2">
        {entry.deletedAt ? (
          <>
            <Button kind="primary" onClick={() => run(async () => (await Service.Restore(entry.id), onRemoved()))}>
              <ArchiveRestore />
              Restore
            </Button>
            <Confirm question="Delete it for good?" yes="Delete" no="Keep" onYes={remove}>
              <Trash2 />
              Delete for good
            </Confirm>
          </>
        ) : (
          <>
            <Button onClick={onEdit}>
              <Pencil />
              Edit
            </Button>
            {entry.kind === "login" && (
              <Button
                title="Types the username and password into the window that you used before this one (Ctrl+T)"
                onClick={() => run(() => Service.Type(entry.id))}
              >
                <Keyboard />
                Type it for me
              </Button>
            )}
            <Button onClick={() => run(async () => (await Service.Trash(entry.id), onRemoved()))}>
              <Trash2 />
              Move to trash
            </Button>
          </>
        )}
      </div>
    </article>
  );
}

function Item({ name, actions, children }: { name: string; actions?: ReactNode; children: ReactNode }) {
  return (
    <div className="border-t border-line py-3.5">
      <dt className="mb-1 text-sm text-ink-soft">{name}</dt>
      <dd className="flex items-start gap-3">
        <div className="min-w-0 flex-1 self-center">{children}</div>
        <div className="flex gap-2">{actions}</div>
      </dd>
    </div>
  );
}

type SecretProps = { id: string; field: string; name: string; main: boolean; onCopy: () => void };

// Secret is a field that stays covered until the user asks to see it.
function Secret({ id, field, name, main, onCopy }: SecretProps) {
  const [value, setValue] = useState<string>(); // set while it is visible
  const { error, run } = useAction();
  const toggle = () => run(async () => setValue(value === undefined ? await Service.Secret(id, field) : undefined));

  return (
    <Item
      name={name}
      actions={
        <>
          <Button onClick={toggle}>
            {value === undefined ? <Eye /> : <EyeOff />}
            {value === undefined ? "Show" : "Hide"}
          </Button>
          {main ? (
            <Button kind="primary" title="Copy (Enter in the search or the list)" onClick={onCopy}>
              <Copy />
              Copy
              <CornerDownLeft className="opacity-70" />
            </Button>
          ) : (
            <Button onClick={onCopy}>
              <Copy />
              Copy
            </Button>
          )}
        </>
      }
    >
      <div className="relative min-h-9">
        <p className="py-1 font-mono text-lg break-all select-text">
          {value && (field === "password" ? <Characters text={value} /> : value)}
        </p>
        <div className="seal" data-open={value !== undefined}>
          <span className="rounded-sm bg-paper px-3 text-lg leading-5 tracking-widest" role="img" aria-label="Hidden">
            ••••••••
          </span>
        </div>
      </div>
      <ErrorText>{error}</ErrorText>
    </Item>
  );
}

// Characters shows digits and symbols in other colours than letters.
function Characters({ text }: { text: string }) {
  return [...text].map((c, i) => (
    <span key={i} className={/\p{L}/u.test(c) ? "" : /\d/.test(c) ? "text-coral" : "text-ochre"}>
      {c}
    </span>
  ));
}

// Code shows the one-time code and gets the next one when its time is over.
function Code({ id, onCopy }: { id: string; onCopy: () => void }) {
  const [current, setCurrent] = useState<OneTimeCode>();
  const { error, run } = useAction();

  useEffect(() => {
    let timer = 0;
    let closed = false;
    const load = () =>
      run(async () => {
        const next = await Service.OneTimeCode(id);
        if (closed) return;
        setCurrent(next);
        timer = setTimeout(load, next.secondsLeft * 1000);
      });
    load();
    return () => {
      closed = true;
      clearTimeout(timer);
    };
  }, [id]);

  return (
    <Item
      name="One-time code"
      actions={
        <Button onClick={onCopy}>
          <Copy />
          Copy
        </Button>
      }
    >
      {current && (
        <div className="w-32" key={current.code}>
          <p className="font-mono text-lg select-text">
            {current.code.slice(0, 3)}
            <span className="ml-2.5">{current.code.slice(3)}</span>
          </p>
          {/* Codes are valid for 30 seconds, so the full length is 30 seconds. */}
          <div className="countdown mt-1" style={{ animationDuration: "30s", animationDelay: `${current.secondsLeft - 30}s` }} />
        </div>
      )}
      <ErrorText>{error}</ErrorText>
    </Item>
  );
}

function OldPasswords({ id, count }: { id: string; count: number }) {
  const [list, setList] = useState<OldPassword[] | null>(); // set while they are visible
  const { error, run } = useAction();
  return (
    <Item
      name="Previous passwords"
      actions={
        <Button onClick={() => run(async () => setList(list ? undefined : await Service.OldPasswords(id)))}>
          {list ? <EyeOff /> : <Eye />}
          {list ? "Hide" : "Show"}
        </Button>
      }
    >
      {list ? (
        <ul className="grid gap-2">
          {list.map(({ password, until }) => (
            <li key={until}>
              <span className="font-mono break-all select-text">
                <Characters text={password} />
              </span>
              <span className="ml-3 text-sm whitespace-nowrap text-ink-soft">until {date(until)}</span>
            </li>
          ))}
        </ul>
      ) : (
        `${count} kept`
      )}
      <ErrorText>{error}</ErrorText>
    </Item>
  );
}

function Advice({ problem: { weak, reused, old, unencrypted } }: { problem: Problem }) {
  return (
    <p className="mt-4 rounded-md bg-butter px-3.5 py-2.5">
      {(weak || reused > 0 || old) && <strong>Change this password. </strong>}
      {weak && "It is easy to guess. "}
      {reused > 0 && `The same one is used in ${reused} other ${reused === 1 ? "entry" : "entries"}. `}
      {old && "It is over three years old. "}
      {unencrypted && "The address starts with http://, so the website gets the password without encryption. Try https://."}
    </p>
  );
}

function dates({ createdAt, updatedAt }: EntryDetails) {
  const [added, changed] = [date(createdAt), date(updatedAt)];
  return added === changed ? `Added ${added}.` : `Added ${added}, changed ${changed}.`;
}

function date(time: string) {
  return new Date(time).toLocaleDateString("en-GB", { day: "numeric", month: "long", year: "numeric" });
}
