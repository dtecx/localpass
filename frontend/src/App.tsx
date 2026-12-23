import { Events } from "@wailsio/runtime";
import { useEffect, useState } from "react";
import { Service, type State } from "../bindings/localpass/internal/app";
import Cover from "./Cover";
import Vault from "./Vault";

export default function App() {
  const [state, setState] = useState<State>();

  useEffect(() => {
    Service.State().then(setState);
    // The program locks the vault, on request or after the auto-lock time, and says so here.
    return Events.On("locked", () => setState((s) => s && { ...s, exists: true, locked: true }));
  }, []);
  useEffect(reportActivity, []);

  if (!state) return null;
  return (
    <>
      {!state.locked && <Vault path={state.path} />}
      <Cover exists={state.exists} open={!state.locked} onOpen={() => setState({ ...state, locked: false })} />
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
