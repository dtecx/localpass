import { Dices, History } from "lucide-react";
import { type FormEvent, useEffect, useRef, useState } from "react";
import { Service } from "../bindings/localpass/internal/app";
import { Button, ErrorText, Field, Strength, useAction } from "./ui";

type FormProps = { open: boolean; onOpen: () => void; onRestore: () => Promise<void> };
type Props = FormProps & { exists: boolean; replaced?: string };

// Cover is the closed book: it hides the window until the master password is given.
export default function Cover({ exists, replaced, ...props }: Props) {
  return (
    <div className="cover" inert={props.open}>
      <div className="h-full w-full bg-cloth" />
      <main className="max-h-full overflow-y-auto">
        <div className="book-label w-[30rem]">
          <div>
            <div className="px-11 py-9">
              {exists ? <Unlock replaced={replaced} {...props} /> : <Create {...props} />}
            </div>
          </div>
        </div>
      </main>
    </div>
  );
}

type UnlockProps = FormProps & { replaced?: string }; // set after a backup has been restored

function Unlock({ open, onOpen, onRestore, replaced }: UnlockProps) {
  const [password, setPassword] = useState("");
  const { busy, error, setError, run } = useAction();
  const input = useRef<HTMLInputElement>(null);

  useEffect(() => {
    if (!open) input.current?.focus();
  }, [open]);

  function submit(event: FormEvent) {
    event.preventDefault();
    run(async () => {
      try {
        await Service.Unlock(password);
      } catch (e) {
        input.current?.select();
        throw e;
      }
      setPassword("");
      onOpen();
    });
  }

  return (
    <form onSubmit={submit} className="grid gap-5">
      <h1 className="text-xl font-bold">LocalPass</h1>
      {replaced !== undefined && (
        <p role="status" className="rounded-md bg-butter px-3.5 py-2.5">
          <strong>The backup is restored.</strong> It opens with the master password from the time when it was made.
          {replaced && (
            <>
              {" "}
              The vault from before is still here: <span className="font-mono break-all select-text">{replaced}</span>
            </>
          )}
        </p>
      )}
      <Field
        ref={input}
        label="Master password"
        type="password"
        value={password}
        aria-invalid={error !== ""}
        onChange={(e) => {
          setPassword(e.target.value);
          setError("");
        }}
      />
      <ErrorText>{error}</ErrorText>
      <Button type="submit" kind="primary" disabled={busy || password === ""}>
        {busy ? "Unlocking…" : "Unlock"}
      </Button>
      <RestoreButton onClick={() => run(onRestore)} />
    </form>
  );
}

function RestoreButton({ onClick }: { onClick: () => void }) {
  return (
    <Button kind="bare" className="justify-self-center" onClick={onClick}>
      <History />
      Restore a backup
    </Button>
  );
}

function Create({ onOpen, onRestore }: FormProps) {
  const [password, setPassword] = useState("");
  const [visible, setVisible] = useState(false); // after a suggestion, so that it can be written down
  const [repeated, setRepeated] = useState("");
  const { busy, error, setError, run } = useAction();

  function submit(event: FormEvent) {
    event.preventDefault();
    if (password !== repeated) return setError("The two passwords are different.");
    run(async () => {
      await Service.Create(password);
      setPassword("");
      setVisible(false);
      setRepeated("");
      onOpen();
    });
  }

  return (
    <form onSubmit={submit} className="grid gap-4">
      <h1 className="text-xl font-bold">Create your vault</h1>
      <p>One master password opens everything you save here. Nothing leaves this computer.</p>
      <Field
        autoFocus
        label="Master password"
        type={visible ? "text" : "password"}
        value={password}
        onChange={(e) => setPassword(e.target.value)}
        hint={password ? <Strength password={password} hints={["LocalPass"]} /> : "At least 12 characters."}
      >
        <Button
          title="A few random words are easy to remember and hard to guess"
          onClick={() =>
            run(async () => {
              setPassword((await Service.GeneratePhrase(5)).password);
              setVisible(true);
            })
          }
        >
          <Dices />
          Suggest
        </Button>
      </Field>
      <Field label="Repeat it" type="password" value={repeated} onChange={(e) => setRepeated(e.target.value)} />
      <p className="rounded-md bg-butter px-3.5 py-2.5">
        <strong>It cannot be recovered.</strong> If you forget it, everything in the vault is lost. Write it down and
        keep it in a safe place{visible ? ":" : "."}
        {visible && <strong className="mt-1 block break-words">{password}</strong>}
      </p>
      <ErrorText>{error}</ErrorText>
      <Button type="submit" kind="primary" disabled={busy || password === ""}>
        {busy ? "Creating…" : "Create vault"}
      </Button>
      <RestoreButton onClick={() => run(onRestore)} />
    </form>
  );
}
