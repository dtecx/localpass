import { Dices, RefreshCw } from "lucide-react";
import { type ChangeEvent, type FormEvent, useEffect, useId, useState } from "react";
import { type Form, Service } from "../bindings/localpass/internal/app";
import type { Options } from "../bindings/localpass/internal/generator";
import { Button, ErrorText, Field, PasswordField, useAction } from "./ui";

type Props = { id: string; onSaved: (id: string) => void; onCancel: () => void };

const blank: Form = { id: "", title: "", username: "", password: "", url: "", notes: "" };

// EntryForm adds a new entry, or changes an existing one if it is given an id.
export default function EntryForm({ id, onSaved, onCancel }: Props) {
  const [form, setForm] = useState(id ? undefined : blank); // undefined until the entry is loaded
  const [generating, setGenerating] = useState(false);
  const { busy, error, run } = useAction();
  const notes = useId();

  useEffect(() => {
    if (!id) return;
    run(async () => {
      const [{ title, username, url, notes }, password] = await Promise.all([Service.Get(id), Service.Password(id)]);
      setForm({ id, title, username, password, url, notes });
    });
  }, [id]);

  if (!form) return <ErrorText>{error}</ErrorText>;

  const bind = (name: keyof Form) => ({
    value: form[name],
    onChange: (event: ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) => {
      const { value } = event.target;
      setForm((f) => f && { ...f, [name]: value });
    },
  });

  const submit = (event: FormEvent) => {
    event.preventDefault();
    run(async () => onSaved((await Service.Save(form)).id));
  };

  return (
    <form onSubmit={submit} className="grid gap-4">
      <h1 className="text-xl font-bold">{id ? "Edit entry" : "New entry"}</h1>
      <Field autoFocus label="Title" {...bind("title")} />
      <Field label="Website" {...bind("url")} />
      <Field label="Username" {...bind("username")} />
      <div className="grid gap-3">
        <PasswordField label="Password" show={generating} {...bind("password")}>
          <Button aria-expanded={generating} onClick={() => setGenerating(!generating)}>
            <Dices />
            Generate
          </Button>
        </PasswordField>
        {generating && <Generator onPassword={(password) => setForm((f) => f && { ...f, password })} />}
      </div>
      <div>
        <label htmlFor={notes} className="mb-1 block font-semibold">
          Notes
        </label>
        <textarea id={notes} rows={2} spellCheck={false} className="input block" {...bind("notes")} />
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

// Generator proposes a password as soon as it opens and after every change.
function Generator({ onPassword }: { onPassword: (password: string) => void }) {
  const [options, setOptions] = useState<Options>({ length: 20, lower: true, upper: true, digits: true, symbols: true });
  const [bits, setBits] = useState(0);
  const { error, run } = useAction();

  useEffect(() => {
    let latest = true;
    run(async () => {
      const generated = await Service.Generate(options);
      if (!latest) return;
      setBits(generated.entropyBits);
      onPassword(generated.password);
    });
    return () => {
      latest = false;
    };
  }, [options]);

  const kinds = { lower: "a–z", upper: "A–Z", digits: "0–9", symbols: "!@#" };

  return (
    <fieldset className="grid gap-3 rounded-md bg-paper-dim p-4">
      <legend className="sr-only">Password generator</legend>
      <label className="flex items-center gap-3">
        <span className="w-28">{options.length} characters</span>
        <input
          type="range"
          min={8}
          max={64}
          className="min-w-0 flex-1"
          value={options.length}
          onChange={(e) => setOptions({ ...options, length: e.target.valueAsNumber })}
        />
        <span className="w-36 text-right">{error ? "" : `${Math.round(bits)} bits, ${strength(bits)}`}</span>
      </label>
      <div className="flex flex-wrap items-center gap-x-5 gap-y-2">
        {(Object.keys(kinds) as (keyof typeof kinds)[]).map((kind) => (
          <label key={kind} className="flex items-center gap-2 font-mono">
            <input
              type="checkbox"
              className="size-4"
              checked={options[kind]}
              onChange={(e) => setOptions({ ...options, [kind]: e.target.checked })}
            />
            {kinds[kind]}
          </label>
        ))}
        <Button className="ml-auto bg-paper" onClick={() => setOptions({ ...options })}>
          <RefreshCw />
          Another one
        </Button>
      </div>
      <ErrorText>{error}</ErrorText>
    </fieldset>
  );
}

function strength(bits: number) {
  if (bits < 50) return "weak";
  if (bits < 75) return "fair";
  if (bits < 100) return "strong";
  return "very strong";
}
