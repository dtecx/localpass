import { Eye, EyeOff } from "lucide-react";
import { type ComponentProps, type ReactNode, useEffect, useId, useState } from "react";
import { Service } from "../bindings/localpass/internal/app";

const looks = {
  primary: "bg-cloth text-paper hover:bg-cloth-deep",
  plain: "bg-paper-dim text-ink hover:bg-line",
  bare: "text-ink hover:bg-paper-dim",
  danger: "bg-danger text-paper hover:bg-danger-deep",
  onCloth: "text-paper hover:bg-cloth-light",
};

type ButtonProps = ComponentProps<"button"> & { kind?: keyof typeof looks };

export function Button({ kind = "plain", className = "", ...props }: ButtonProps) {
  return <button type="button" className={`button ${looks[kind]} ${className}`} {...props} />;
}

type ConfirmProps = { question: string; yes: string; no: string; kind?: keyof typeof looks; onYes: () => void; children: ReactNode };

// Confirm is a button that asks once more before it does something final.
export function Confirm({ question, yes, no, kind, onYes, children }: ConfirmProps) {
  const [asking, setAsking] = useState<boolean>(); // false after a refusal, which gives the focus back
  if (!asking) {
    return (
      <Button kind={kind} autoFocus={asking === false} onClick={() => setAsking(true)}>
        {children}
      </Button>
    );
  }
  return (
    <div
      role="alertdialog"
      aria-label={question}
      className="flex items-center gap-2"
      onKeyDown={(e) => e.key === "Escape" && setAsking(false)}
    >
      <span className="font-semibold">{question}</span>
      <Button kind="danger" onClick={() => (setAsking(undefined), onYes())}>
        {yes}
      </Button>
      <Button kind={kind} autoFocus onClick={() => setAsking(false)}>
        {no}
      </Button>
    </div>
  );
}

type ChoicesProps = {
  legend: string;
  value: string;
  options: Record<string, ReactNode>;
  onChange: (value: string) => void;
};

// Choices is a row of buttons, one of which is chosen.
export function Choices({ legend, value, options, onChange }: ChoicesProps) {
  const name = useId();
  return (
    <fieldset className="flex flex-wrap gap-2">
      <legend className="sr-only">{legend}</legend>
      {Object.entries(options).map(([option, label]) => (
        <label key={option} className="button choice">
          <input
            type="radio"
            name={name}
            className="sr-only"
            checked={option === value}
            onChange={() => onChange(option)}
          />
          {label}
        </label>
      ))}
    </fieldset>
  );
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
    // WebView2 has a button of its own to show a password, and one is enough.
    <Field type={shown ? "text" : "password"} className="input font-mono [&::-ms-reveal]:hidden" {...props}>
      <Button disabled={show} onClick={() => setVisible(!visible)}>
        {shown ? <EyeOff /> : <Eye />}
        {shown ? "Hide" : "Show"}
      </Button>
      {children}
    </Field>
  );
}

const strengths = [
  "Very weak: one of the first guesses",
  "Very weak: easy to guess",
  "Weak: a guessing program would find it",
  "Good: hard to guess",
  "Strong: very hard to guess",
];

// Strength says how hard a password is to guess. The hints are texts that
// someone would try first, such as the username.
export function Strength({ password, hints }: { password: string; hints: string[] }) {
  const [score, setScore] = useState<number>();
  useEffect(() => {
    let latest = true;
    Service.Strength(password, hints).then((score) => latest && setScore(score));
    return () => {
      latest = false;
    };
  }, [password, hints.join("\n")]);
  if (score === undefined) return null;
  return <span className={score < 3 ? "font-semibold text-danger" : "font-semibold text-ink"}>{strengths[score]}</span>;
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
