import { useCallback, useEffect, useRef, useState } from "react";

import type { Switch2ProState } from "@/hooks/hidRpc";

type Props = {
  onEnable: (enabled: boolean) => void;
  onState: (state: Switch2ProState) => void;
  onClose: () => void;
};

const buttonNames = [
  "B", "A", "Y", "X", "L", "R", "ZL", "ZR", "Plus", "Minus",
  "LeftStick", "RightStick", "Home", "Capture", "GL", "GR", "C",
  "DUp", "DDown", "DLeft", "DRight",
] as const;

const emptyState = (): Switch2ProState => ({
  buttons: Object.fromEntries(buttonNames.map(name => [name, false])),
  leftStick: { x: 0, y: 0 },
  rightStick: { x: 0, y: 0 },
});

const keyButtons: Record<string, string> = {
  KeyJ: "B", KeyK: "A", KeyU: "Y", KeyI: "X",
  KeyQ: "L", KeyE: "R", Digit1: "ZL", Digit3: "ZR",
  Enter: "Plus", Backspace: "Minus", Space: "LeftStick",
  ShiftLeft: "RightStick", Escape: "Home", Tab: "Capture",
  F1: "GL", F2: "GR", KeyC: "C",
  Numpad8: "DUp", Numpad2: "DDown", Numpad4: "DLeft", Numpad6: "DRight",
};

const axisKeys = new Set(["KeyW", "KeyA", "KeyS", "KeyD", "ArrowUp", "ArrowDown", "ArrowLeft", "ArrowRight"]);

export default function Switch2ProController({ onEnable, onState, onClose }: Props) {
  const pressed = useRef(new Set<string>());
  const [state, setState] = useState<Switch2ProState>(emptyState);
  const latestState = useRef<Switch2ProState>(emptyState());

  const publish = useCallback(() => {
    const keys = pressed.current;
    const next = emptyState();
    for (const [code, name] of Object.entries(keyButtons)) next.buttons[name] = keys.has(code) || keys.has(`button:${name}`);
    const axis = (positive: string, negative: string) => (keys.has(positive) ? 32767 : 0) - (keys.has(negative) ? 32768 : 0);
    next.leftStick = { x: axis("KeyD", "KeyA"), y: axis("KeyW", "KeyS") };
    next.rightStick = { x: axis("ArrowRight", "ArrowLeft"), y: axis("ArrowUp", "ArrowDown") };
    setState(next);
    latestState.current = next;
    onState(next);
  }, [onState]);

  useEffect(() => {
    onEnable(true);
    const down = (event: KeyboardEvent) => {
      if (event.code === "Escape" && pressed.current.has("Escape")) return;
      if (keyButtons[event.code] || axisKeys.has(event.code)) {
        event.preventDefault();
        event.stopImmediatePropagation();
        pressed.current.add(event.code);
        publish();
      }
    };
    const up = (event: KeyboardEvent) => {
      if (keyButtons[event.code] || axisKeys.has(event.code)) {
        event.preventDefault();
        event.stopImmediatePropagation();
        pressed.current.delete(event.code);
        publish();
      }
    };
    const blur = () => { pressed.current.clear(); publish(); };
    window.addEventListener("keydown", down, true);
    window.addEventListener("keyup", up, true);
    window.addEventListener("blur", blur);
    const keepAlive = window.setInterval(() => onState(latestState.current), 50);
    return () => {
      window.clearInterval(keepAlive);
      window.removeEventListener("keydown", down, true);
      window.removeEventListener("keyup", up, true);
      window.removeEventListener("blur", blur);
      pressed.current.clear();
      onState(emptyState());
      onEnable(false);
    };
  }, [onEnable, onState, publish]);

  const setButton = (name: string, down: boolean) => {
    if (down) pressed.current.add(`button:${name}`);
    else pressed.current.delete(`button:${name}`);
    publish();
  };

  return (
    <section className="fixed right-4 bottom-20 z-[60] w-[min(94vw,560px)] rounded-xl border border-slate-300/30 bg-slate-950/95 p-4 text-white shadow-2xl backdrop-blur">
      <header className="mb-3 flex items-center justify-between gap-3">
        <div>
          <h2 className="text-sm font-semibold">Switch 2 Pro Controller</h2>
          <p className="text-xs text-slate-300">Keyboard and touch input mapping</p>
        </div>
        <button type="button" onClick={onClose} className="rounded-md px-3 py-1 text-sm hover:bg-white/10">Close</button>
      </header>
      <div className="mb-3 rounded-md border border-amber-400/40 bg-amber-400/10 px-3 py-2 text-xs text-amber-100">
        Experimental input preview. USB controller transport and console handshake are still being implemented.
      </div>
      <div className="grid grid-cols-3 gap-3">
        <div className="col-span-1 rounded-lg bg-white/5 p-2">
          <p className="mb-2 text-center text-xs text-slate-300">Left stick · WASD</p>
          <div className="grid grid-cols-3 gap-1 text-center text-xs">
            <span />
            <kbd className="rounded bg-slate-700 p-2">W</kbd>
            <span />
            <kbd className="rounded bg-slate-700 p-2">A</kbd>
            <kbd className="rounded bg-slate-700 p-2">S</kbd>
            <kbd className="rounded bg-slate-700 p-2">D</kbd>
          </div>
          <p className="mt-2 text-center text-[10px] text-slate-400">{state.leftStick.x}, {state.leftStick.y}</p>
        </div>
        <div className="col-span-1 rounded-lg bg-white/5 p-2">
          <p className="mb-2 text-center text-xs text-slate-300">Right stick · Arrows</p>
          <div className="grid grid-cols-3 gap-1 text-center text-xs">
            <span />
            <kbd className="rounded bg-slate-700 p-2">↑</kbd>
            <span />
            <kbd className="rounded bg-slate-700 p-2">←</kbd>
            <kbd className="rounded bg-slate-700 p-2">↓</kbd>
            <kbd className="rounded bg-slate-700 p-2">→</kbd>
          </div>
          <p className="mt-2 text-center text-[10px] text-slate-400">{state.rightStick.x}, {state.rightStick.y}</p>
        </div>
        <div className="col-span-1 rounded-lg bg-white/5 p-2">
          <p className="mb-2 text-center text-xs text-slate-300">Face buttons</p>
          <div className="grid grid-cols-2 gap-1">
            {(["Y", "X", "B", "A"] as const).map(name => (
              <button key={name} type="button" onPointerDown={() => setButton(name, true)} onPointerUp={() => setButton(name, false)} onPointerLeave={() => setButton(name, false)} className={`rounded-full py-2 text-xs font-bold ${state.buttons[name] ? "bg-blue-500" : "bg-slate-700"}`}>{name}</button>
            ))}
          </div>
        </div>
      </div>
      <div className="mt-3 flex flex-wrap gap-1.5">
        {buttonNames.filter(name => !["A","B","X","Y"].includes(name)).map(name => (
          <button key={name} type="button" onPointerDown={() => setButton(name, true)} onPointerUp={() => setButton(name, false)} onPointerLeave={() => setButton(name, false)} className={`rounded-md px-2 py-1 text-[10px] font-medium ${state.buttons[name] ? "bg-blue-500" : "bg-slate-700"}`}>{name}</button>
        ))}
      </div>
      <p className="mt-3 text-[10px] text-slate-400">Buttons: J/K/U/I · L/R: Q/E · ZL/ZR: 1/3 · Plus/Minus: Enter/Backspace · Home/Capture: Esc/Tab · D-pad: numpad 8/2/4/6</p>
    </section>
  );
}
