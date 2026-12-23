import { type FormEvent, type ReactNode, useEffect, useState } from "react";
import { Service } from "../bindings/localpass/internal/app";
import { Button, ErrorText, PasswordField, useAction } from "./ui";

export default function Settings({ path }: { path: string }) {
  return (
    <div className="grid gap-9">
      <h1 className="text-xl font-bold">Settings</h1>
      <AutoLock />
      <ChangeMaster />
      <Section title="Vault file">
        <p className="font-mono break-all select-text">{path}</p>
        <p>To make a backup, copy this file to another disk. It is encrypted, so the copy is as safe as the original.</p>
      </Section>
    </div>
  );
}

function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="grid gap-3">
      <h2 className="text-lg font-bold">{title}</h2>
      {children}
    </section>
  );
}

function AutoLock() {
  const [minutes, setMinutes] = useState(5);
  const { error, run } = useAction();

  useEffect(() => {
    run(async () => setMinutes(await Service.AutoLockMinutes()));
  }, []);

  return (
    <Section title="Automatic lock">
      <label className="flex items-center gap-3">
        Lock when not used for
        <select
          className="input w-auto"
          value={minutes}
          onChange={(e) => {
            const chosen = Number(e.target.value);
            run(async () => {
              await Service.SetAutoLock(chosen);
              setMinutes(chosen);
            });
          }}
        >
          {[1, 5, 10, 15, 30, 60].map((n) => (
            <option key={n} value={n}>
              {n === 1 ? "1 minute" : `${n} minutes`}
            </option>
          ))}
        </select>
      </label>
      <ErrorText>{error}</ErrorText>
    </Section>
  );
}

function ChangeMaster() {
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const [repeated, setRepeated] = useState("");
  const [done, setDone] = useState(false);
  const { busy, error, setError, run } = useAction();

  function submit(event: FormEvent) {
    event.preventDefault();
    setDone(false);
    if (next !== repeated) return setError("The two new passwords are different.");
    run(async () => {
      await Service.ChangeMaster(current, next);
      setCurrent("");
      setNext("");
      setRepeated("");
      setDone(true);
    });
  }

  return (
    <Section title="Master password">
      <form onSubmit={submit} className="grid gap-4">
        <PasswordField label="Current password" value={current} onChange={(e) => setCurrent(e.target.value)} />
        <PasswordField
          label="New password"
          value={next}
          onChange={(e) => setNext(e.target.value)}
          hint="At least 12 characters."
        />
        <PasswordField label="Repeat the new password" value={repeated} onChange={(e) => setRepeated(e.target.value)} />
        <ErrorText>{error}</ErrorText>
        {done && <p role="status">Master password changed. Older copies of the file still open with the old one.</p>}
        <Button type="submit" kind="primary" className="justify-self-start" disabled={busy || current === "" || next === ""}>
          {busy ? "Changing…" : "Change password"}
        </Button>
      </form>
    </Section>
  );
}
