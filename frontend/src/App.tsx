import { Events } from "@wailsio/runtime";
import { useEffect, useState } from "react";
import { Service, type State } from "../bindings/localpass/internal/app";
import Cover from "./Cover";
import { useAction } from "./ui";
import Vault from "./Vault";

export default function App() {
  const [state, setState] = useState<State>();
  const [replaced, setReplaced] = useState<string>(); // set after a backup has been restored
  const { error, run } = useAction();

  useEffect(() => {
    run(async () => setState(await Service.State()));
    // The program locks the vault, on request or after the auto-lock time, and says so here.
    return Events.On("locked", () => setState((s) => s && { ...s, locked: true }));
  }, []);
  useEffect(reportActivity, []);

  async function restore() {
    const result = await Service.RestoreBackup();
    if (!result.done) return; // the user has closed the dialog
    setReplaced(result.replaced);
    setState(await Service.State());
  }

  function open(state: State) {
    setReplaced(undefined);
    setState({ ...state, exists: true, locked: false });
  }

  if (!state) return <p className="p-12 text-paper">{error}</p>;
  return (
    <>
      {!state.locked && <Vault path={state.path} onRestore={restore} />}
      <Cover
        exists={state.exists}
        open={!state.locked}
        replaced={replaced}
        onOpen={() => open(state)}
        onRestore={restore}
      />
    </>
  );
}

// reportActivity postpones the automatic lock while the user does something,
// with at most one call a second.
function reportActivity() {
  const events = ["pointermove", "pointerdown", "wheel", "keydown"];
  let last = 0;
  const report = () => {
    if (Date.now() - last < 1000) return;
    last = Date.now();
    Service.Touch();
  };
  events.forEach((name) => addEventListener(name, report));
  return () => events.forEach((name) => removeEventListener(name, report));
}
