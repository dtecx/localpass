import { RefreshCw } from "lucide-react";
import { useEffect, useState } from "react";
import { Service } from "../bindings/localpass/internal/app";
import type { Options } from "../bindings/localpass/internal/generator";
import { Button, Choices, ErrorText, useAction } from "./ui";

const sets = { lower: "a–z", upper: "A–Z", digits: "0–9", symbols: "!@#" };

// Generator proposes a password as soon as it opens and after every change.
export default function Generator({ onPassword }: { onPassword: (password: string) => void }) {
  const [type, setType] = useState("characters");
  const [options, setOptions] = useState<Options>({ length: 20, lower: true, upper: true, digits: true, symbols: true });
  const [words, setWords] = useState(5);
  const [again, setAgain] = useState(0);
  const [bits, setBits] = useState(0);
  const { error, run } = useAction();

  useEffect(() => {
    let latest = true;
    run(async () => {
      const generated = await (type === "words" ? Service.GeneratePhrase(words) : Service.Generate(options));
      if (!latest) return;
      setBits(generated.entropyBits);
      onPassword(generated.password);
    });
    return () => {
      latest = false;
    };
  }, [type, options, words, again]);

  const range =
    type === "words"
      ? { min: 4, max: 10, value: words, set: setWords }
      : { min: 8, max: 64, value: options.length, set: (length: number) => setOptions({ ...options, length }) };

  return (
    <section aria-label="Password generator" className="grid gap-3 rounded-md bg-paper-dim p-4">
      <Choices
        legend="What the password is made of"
        value={type}
        options={{ characters: "Characters", words: "Words, easier to type" }}
        onChange={setType}
      />
      <label className="flex items-center gap-3">
        <span className="w-28">
          {range.value} {type}
        </span>
        <input
          type="range"
          min={range.min}
          max={range.max}
          className="min-w-0 flex-1"
          value={range.value}
          onChange={(e) => range.set(e.target.valueAsNumber)}
        />
        <span className="w-32 text-right">{!error && `${Math.round(bits)} bits, ${strength(bits)}`}</span>
      </label>
      <div className="flex flex-wrap items-center gap-x-5 gap-y-2">
        {type === "characters" &&
          (Object.keys(sets) as (keyof typeof sets)[]).map((set) => (
            <label key={set} className="flex items-center gap-2 font-mono">
              <input
                type="checkbox"
                className="size-4"
                checked={options[set]}
                onChange={(e) => setOptions({ ...options, [set]: e.target.checked })}
              />
              {sets[set]}
            </label>
          ))}
        <Button className="ml-auto bg-paper" onClick={() => setAgain(again + 1)}>
          <RefreshCw />
          Another one
        </Button>
      </div>
      <ErrorText>{error}</ErrorText>
    </section>
  );
}

function strength(bits: number) {
  if (bits < 50) return "weak";
  if (bits < 75) return "good";
  return "strong";
}
