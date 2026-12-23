import { type FormEvent, useEffect, useRef, useState } from "react";
import { Service } from "../bindings/localpass/internal/app";
import { Button, ErrorText, Field, useAction } from "./ui";

type FormProps = { open: boolean; onOpen: () => void };

// Cover is the closed book: it hides the window until the master password is given.
export default function Cover({ exists, open, onOpen }: FormProps & { exists: boolean }) {
  return (
    <div className="cover" inert={open}>
      <div className="h-full w-full bg-cloth" />
      <main className="max-h-full overflow-y-auto">
        <div className="book-label w-[30rem]">
          <div>
            <div className="px-11 py-9">
              {exists ? <Unlock open={open} onOpen={onOpen} /> : <Create open={open} onOpen={onOpen} />}
            </div>
          </div>
        </div>
      </main>
    </div>
  );
}

function Unlock({ open, onOpen }: FormProps) {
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
    </form>
  );
}

function Create({ onOpen }: FormProps) {
  const [password, setPassword] = useState("");
  const [repeated, setRepeated] = useState("");
  const { busy, error, setError, run } = useAction();

  function submit(event: FormEvent) {
    event.preventDefault();
    if (password !== repeated) return setError("The two passwords are different.");
    run(async () => {
      await Service.Create(password);
      setPassword("");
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
        type="password"
        value={password}
        onChange={(e) => setPassword(e.target.value)}
        hint="At least 12 characters. A few random words are easy to remember."
      />
      <Field label="Repeat it" type="password" value={repeated} onChange={(e) => setRepeated(e.target.value)} />
      <p className="rounded-md bg-butter px-3.5 py-2.5">
        <strong>It cannot be recovered.</strong> If you forget it, everything in the vault is lost. Write it down and
        keep it in a safe place.
      </p>
      <ErrorText>{error}</ErrorText>
      <Button type="submit" kind="primary" disabled={busy || password === ""}>
        {busy ? "Creating…" : "Create vault"}
      </Button>
    </form>
  );
}
