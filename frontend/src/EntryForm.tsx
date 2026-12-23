import { Dices } from "lucide-react";
import { type ChangeEvent, type FormEvent, useEffect, useId, useState } from "react";
import { Service } from "../bindings/localpass/internal/app";
import type { Fields } from "../bindings/localpass/internal/vault";
import Generator from "./Generator";
import { kinds } from "./kinds";
import { Button, Choices, ErrorText, Field, PasswordField, Strength, useAction } from "./ui";

type Props = {
  id: string; // empty for a new entry
  start?: Partial<Fields>; // what a new entry begins with
  folders: string[];
  onSaved: (id: string, saved: Fields) => void;
  onCancel: () => void;
};

const blank: Fields = {
  kind: "login",
  title: "",
  folder: "",
  favorite: false,
  username: "",
  password: "",
  totp: "",
  url: "",
  number: "",
  expires: "",
  code: "",
  pin: "",
  notes: "",
};

// EntryForm adds a new entry, or changes an existing one if it is given an id.
export default function EntryForm({ id, start, folders, onSaved, onCancel }: Props) {
  const [form, setForm] = useState(id ? undefined : { ...blank, ...start }); // undefined until the entry is loaded
  const [generating, setGenerating] = useState(false);
  const { busy, error, run } = useAction();
  const unique = useId();

  useEffect(() => {
    if (id) run(async () => setForm(await Service.Edit(id)));
  }, [id]);

  if (!form) return <ErrorText>{error}</ErrorText>;

  const set = (changes: Partial<Fields>) => setForm((f) => f && { ...f, ...changes });
  const bind = (name: keyof Fields) => ({
    value: String(form[name]),
    onChange: (event: ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) => set({ [name]: event.target.value }),
  });
  const { fields } = kinds[form.kind];

  const submit = (event: FormEvent) => {
    event.preventDefault();
    // What was typed for another kind before the user chose this one must not stay there unseen.
    const unused = Object.values(kinds).flatMap((kind) => Object.keys(kind.fields)).filter((name) => !(name in fields));
    const empty = Object.fromEntries(unused.map((name) => [name, ""]));
    const saved = id ? form : { ...form, ...empty };
    run(async () => onSaved(await Service.Save(id, saved), saved));
  };

  const inputs: Partial<Record<keyof Fields, React.ReactNode>> = {
    password: (
      <div className="grid gap-3">
        <PasswordField
          label="Password"
          show={generating}
          hint={form.password && !generating && <Strength password={form.password} hints={[form.title, form.username, form.url]} />}
          {...bind("password")}
        >
          <Button aria-expanded={generating} onClick={() => setGenerating(!generating)}>
            <Dices />
            Generate
          </Button>
        </PasswordField>
        {generating && <Generator onPassword={(password) => set({ password })} />}
      </div>
    ),
    totp: (
      <PasswordField
        label="Key of one-time codes"
        hint="If the website uses them: the text shown next to its QR code."
        {...bind("totp")}
      />
    ),
    code: <PasswordField label="Security code" {...bind("code")} />,
    pin: <PasswordField label="PIN" {...bind("pin")} />,
    expires: <Field label="Expires" placeholder={form.kind === "card" ? "MM/YY" : ""} {...bind("expires")} />,
  };

  return (
    <form onSubmit={submit} className="grid gap-4">
      <h1 className="text-xl font-bold">{id ? `Edit ${kinds[form.kind].name.toLowerCase()}` : "New entry"}</h1>
      {!id && (
        <Choices
          legend="Kind of entry"
          value={form.kind}
          options={Object.fromEntries(
            Object.entries(kinds).map(([kind, { name, icon: Icon }]) => [kind, <><Icon />{name}</>]),
          )}
          onChange={(kind) => set({ kind })}
        />
      )}
      <Field autoFocus label="Title" {...bind("title")} />
      {(Object.keys(fields) as (keyof Fields)[]).map((name) => (
        <div key={name}>{inputs[name] ?? <Field label={fields[name]!} {...bind(name)} />}</div>
      ))}
      <Field label="Folder" list={`${unique}-folders`} {...bind("folder")} />
      <datalist id={`${unique}-folders`}>
        {folders.map((folder) => (
          <option key={folder} value={folder} />
        ))}
      </datalist>
      <div>
        <label htmlFor={`${unique}-notes`} className="mb-1 block font-semibold">
          Notes
        </label>
        <textarea
          id={`${unique}-notes`}
          rows={form.kind === "note" ? 10 : 2}
          spellCheck={false}
          className="input block"
          {...bind("notes")}
        />
      </div>
      <ErrorText>{error}</ErrorText>
      <div className="flex gap-2">
        <Button type="submit" kind="primary" disabled={busy}>
          Save
        </Button>
        <Button onClick={onCancel}>Cancel</Button>
      </div>
    </form>
  );
}
