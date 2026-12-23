import { Eye, EyeOff } from "lucide-react";
import { type ComponentProps, type ReactNode, useId, useState } from "react";

const kinds = {
  primary: "bg-cloth text-paper hover:bg-cloth-deep",
  plain: "bg-paper-dim text-ink hover:bg-line",
  danger: "bg-danger text-paper hover:bg-danger-deep",
  onCloth: "text-paper hover:bg-cloth-light",
};

type ButtonProps = ComponentProps<"button"> & { kind?: keyof typeof kinds };

export function Button({ kind = "plain", className = "", ...props }: ButtonProps) {
  return <button type="button" className={`button ${kinds[kind]} ${className}`} {...props} />;
}

type FieldProps = ComponentProps<"input"> & { label: string; hint?: ReactNode };

export function Field({ label, hint, children, ...input }: FieldProps) {
  const id = useId();
  return (
    <div>
      <label htmlFor={id} className="mb-1 block font-semibold">
        {label}
      </label>
      <div className="flex gap-2">
        <input id={id} className="input" spellCheck={false} autoComplete="off" aria-describedby={hint ? `${id}-hint` : undefined} {...input} />
        {children}
      </div>
      {hint && (
        <p id={`${id}-hint`} className="mt-1 text-sm text-ink-soft">
          {hint}
        </p>
      )}
    </div>
  );
}

// PasswordField hides what is typed until the user asks to see it.
export function PasswordField({ show = false, children, ...props }: FieldProps & { show?: boolean }) {
  const [visible, setVisible] = useState(false);
  const shown = show || visible;
  return (
    <Field type={shown ? "text" : "password"} className="input font-mono" {...props}>
      <Button disabled={show} onClick={() => setVisible(!visible)}>
        {shown ? <EyeOff /> : <Eye />}
        {shown ? "Hide" : "Show"}
      </Button>
      {children}
    </Field>
  );
}

export function ErrorText({ children }: { children: string }) {
  return (
    <p role="alert" className="font-semibold text-danger empty:hidden">
      {children}
    </p>
  );
}

// useAction runs calls to the program and remembers whether one is running
// and what went wrong.
export function useAction() {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  async function run(action: () => Promise<void>) {
    setBusy(true);
    setError("");
    try {
      await action();
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }
  return { busy, error, setError, run };
}

// errorText turns a Go error, which starts with a small letter, into a sentence.
function errorText(error: unknown) {
  const text = error instanceof Error ? error.message : String(error);
  return text.charAt(0).toUpperCase() + text.slice(1) + ".";
}
