import { FileDown, FileUp, HardDriveDownload, History } from "lucide-react";
import { type FormEvent, type ReactNode, useEffect, useState } from "react";
import { type Imported, Service } from "../bindings/localpass/internal/app";
import { Button, ErrorText, PasswordField, Strength, useAction } from "./ui";

type Props = { path: string; onRestore: () => Promise<void>; onImported: () => void };

export default function Settings({ path, onRestore, onImported }: Props) {
  return (
    <div className="grid gap-9">
      <h1 className="text-xl font-bold">Settings</h1>
      <AutoLock />
      <Backup onRestore={onRestore} />
      <Import onImported={onImported} />
      <Export />
      <ChangeMaster />
      <Section title="Vault file">
        <p className="font-mono break-all select-text">{path}</p>
      </Section>
    </div>
  );
}

function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="grid justify-items-start gap-3">
      <h2 className="text-lg font-bold">{title}</h2>
      {children}
    </section>
  );
}

const Path = ({ children }: { children: string }) => <span className="font-mono break-all select-text">{children}</span>;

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

function Backup({ onRestore }: { onRestore: () => Promise<void> }) {
  const [saved, setSaved] = useState("");
  const { busy, error, run } = useAction();
  return (
    <Section title="Backup">
      <p>
        A backup is a copy of the vault. It is encrypted too, and it opens with the master password that you have now.
        Keep it on another disk.
      </p>
      <div className="flex gap-2">
        <Button disabled={busy} onClick={() => run(async () => setSaved(await Service.Backup()))}>
          <HardDriveDownload />
          Back up
        </Button>
        <Button disabled={busy} onClick={() => run(onRestore)}>
          <History />
          Restore a backup
        </Button>
      </div>
      {saved && <p role="status">Saved as <Path>{saved}</Path></p>}
      <ErrorText>{error}</ErrorText>
    </Section>
  );
}

function Import({ onImported }: { onImported: () => void }) {
  const [result, setResult] = useState<Imported>();
  const { busy, error, run } = useAction();
  return (
    <Section title="Import">
      <p>Takes over passwords from a CSV file of Chrome, Edge, Firefox, Bitwarden, KeePassXC or LastPass.</p>
      <Button
        disabled={busy}
        onClick={() =>
          run(async () => {
            const imported = await Service.ImportCSV();
            setResult(imported.file ? imported : undefined);
            onImported();
          })
        }
      >
        <FileDown />
        Import a CSV file
      </Button>
      {result && (
        <p role="status" className="rounded-md bg-butter px-3.5 py-2.5">
          Added: {result.added}. Already in the vault: {result.skipped}.{" "}
          <strong>Now delete the CSV file,</strong> because anyone can read the passwords in it: <Path>{result.file}</Path>
        </p>
      )}
      <ErrorText>{error}</ErrorText>
    </Section>
  );
}

function Export() {
  const [asking, setAsking] = useState(false);
  const [master, setMaster] = useState("");
  const [saved, setSaved] = useState("");
  const { busy, error, run } = useAction();

  function submit(event: FormEvent) {
    event.preventDefault();
    run(async () => {
      setSaved(await Service.ExportCSV(master));
      setMaster("");
      setAsking(false);
    });
  }

  return (
    <Section title="Export">
      <p>
        Writes everything except the trash to a CSV file, for another password manager.{" "}
        <strong>The file is not encrypted,</strong> so delete it as soon as you have used it.
      </p>
      {asking ? (
        <form onSubmit={submit} className="grid w-full gap-4">
          <PasswordField autoFocus label="Master password" value={master} onChange={(e) => setMaster(e.target.value)} />
          <div className="flex gap-2">
            <Button type="submit" kind="primary" disabled={busy || master === ""}>
              Choose where to save it
            </Button>
            <Button onClick={() => (setMaster(""), setAsking(false))}>Cancel</Button>
          </div>
        </form>
      ) : (
        <Button onClick={() => (setSaved(""), setAsking(true))}>
          <FileUp />
          Export to a CSV file
        </Button>
      )}
      {saved && <p role="status">Saved as <Path>{saved}</Path></p>}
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
      <form onSubmit={submit} className="grid w-full gap-4">
        <PasswordField label="Current password" value={current} onChange={(e) => setCurrent(e.target.value)} />
        <PasswordField
          label="New password"
          value={next}
          onChange={(e) => setNext(e.target.value)}
          hint={next ? <Strength password={next} hints={["LocalPass"]} /> : "At least 12 characters."}
        />
        <PasswordField label="Repeat the new password" value={repeated} onChange={(e) => setRepeated(e.target.value)} />
        <ErrorText>{error}</ErrorText>
        {done && <p role="status">Master password changed. Older backups still open with the old one.</p>}
        <Button type="submit" kind="primary" className="justify-self-start" disabled={busy || current === "" || next === ""}>
          {busy ? "Changing…" : "Change password"}
        </Button>
      </form>
    </Section>
  );
}
