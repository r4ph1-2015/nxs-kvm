import { useCallback, useEffect, useRef, useState } from "react";

import type { Switch2ProState } from "@/hooks/hidRpc";

type Target = "switch1" | "switch2";
type Props = {
  onEnable: (target: Target, enabled: boolean) => void;
  onState: (target: Target, state: Switch2ProState) => void;
  onClose: () => void;
};

type KeyboardLayout = "qwerty" | "qwertz";

const buttonNames = [
  "B",
  "A",
  "Y",
  "X",
  "L",
  "R",
  "ZL",
  "ZR",
  "Plus",
  "Minus",
  "LeftStick",
  "RightStick",
  "Home",
  "Capture",
  "GL",
  "GR",
  "C",
  "DUp",
  "DDown",
  "DLeft",
  "DRight",
] as const;

const emptyState = (): Switch2ProState => ({
  buttons: Object.fromEntries(buttonNames.map(name => [name, false])),
  leftStick: { x: 0, y: 0 },
  rightStick: { x: 0, y: 0 },
});

// Letter keys use physical KeyboardEvent.code positions. QWERTZ moves the
// printed Y key to the physical KeyZ position; the profile accounts for it.
const baseKeyButtons: Record<string, string> = {
  KeyJ: "B",
  KeyK: "A",
  KeyU: "Y",
  KeyI: "X",
  KeyQ: "L",
  KeyE: "R",
  Digit3: "ZR",
  Enter: "Plus",
  Backspace: "Minus",
  Space: "LeftStick",
  ShiftLeft: "RightStick",
  Escape: "Home",
  Tab: "Capture",
  F1: "GL",
  F2: "GR",
  KeyC: "C",
  Numpad8: "DUp",
  Numpad2: "DDown",
  Numpad4: "DLeft",
  Numpad6: "DRight",
};

const axisKeys = new Set(["KeyW", "KeyA", "KeyS", "KeyD"]);

const clampAxis = (value: number) => Math.max(-32768, Math.min(32767, Math.round(value)));
const normalize = (x: number, y: number) => {
  const magnitude = Math.hypot(x, y);
  if (magnitude > 1) return { x: x / magnitude, y: y / magnitude };
  return { x, y };
};

export default function Switch2ProController({ onEnable, onState, onClose }: Props) {
  const pressed = useRef(new Set<string>());
  const [state, setState] = useState<Switch2ProState>(emptyState);
  const latestState = useRef<Switch2ProState>(emptyState());
  const [layout, setLayout] = useState<KeyboardLayout>("qwerty");
  const [target, setTarget] = useState<Target>("switch2");
  const [mouseCaptured, setMouseCaptured] = useState(false);
  const mouseReset = useRef<number | undefined>(undefined);

  const publish = useCallback(() => {
    const keys = pressed.current;
    const next = emptyState();
    const keyButtons = {
      ...baseKeyButtons,
      [layout === "qwertz" ? "KeyZ" : "KeyY"]: "ZL",
    };
    for (const [code, name] of Object.entries(keyButtons)) {
      next.buttons[name] = keys.has(code) || keys.has(`button:${name}`);
    }
    const x = (keys.has("KeyD") ? 1 : 0) - (keys.has("KeyA") ? 1 : 0);
    const y = (keys.has("KeyW") ? 1 : 0) - (keys.has("KeyS") ? 1 : 0);
    const left = normalize(x, y);
    next.leftStick = { x: clampAxis(left.x * 32767), y: clampAxis(left.y * 32767) };
    const rx = (keys.has("ArrowRight") ? 1 : 0) - (keys.has("ArrowLeft") ? 1 : 0);
    const ry = (keys.has("ArrowDown") ? 1 : 0) - (keys.has("ArrowUp") ? 1 : 0);
    const right = normalize(rx, ry);
    // Mouse deltas are represented as a short-lived right-stick deflection.
    const mouse = mouseVector.current;
    const combined = normalize(right.x + mouse.x, right.y + mouse.y);
    next.rightStick = { x: clampAxis(combined.x * 32767), y: clampAxis(combined.y * 32767) };
    setState(next);
    latestState.current = next;
    onState(target, next);
  }, [layout, onState, target]);

  const mouseVector = useRef({ x: 0, y: 0 });

  useEffect(() => {
    onEnable(target, true);
    const handled = (code: string) =>
      Boolean(
        baseKeyButtons[code] ||
        axisKeys.has(code) ||
        code === "ArrowUp" ||
        code === "ArrowDown" ||
        code === "ArrowLeft" ||
        code === "ArrowRight" ||
        code === (layout === "qwertz" ? "KeyZ" : "KeyY"),
      );
    const down = (event: KeyboardEvent) => {
      if (!handled(event.code)) return;
      event.preventDefault();
      event.stopImmediatePropagation();
      pressed.current.add(event.code);
      publish();
    };
    const up = (event: KeyboardEvent) => {
      if (!handled(event.code)) return;
      event.preventDefault();
      event.stopImmediatePropagation();
      pressed.current.delete(event.code);
      publish();
    };
    const mouseMove = (event: MouseEvent) => {
      if (document.pointerLockElement !== document.documentElement) return;
      mouseVector.current = {
        x: Math.max(-1, Math.min(1, event.movementX / 18)),
        y: Math.max(-1, Math.min(1, event.movementY / 18)),
      };
      if (mouseReset.current !== undefined) window.clearTimeout(mouseReset.current);
      mouseReset.current = window.setTimeout(() => {
        mouseVector.current = { x: 0, y: 0 };
        publish();
      }, 110);
      publish();
    };
    const mouseButton = (event: MouseEvent, downState: boolean) => {
      if (document.pointerLockElement !== document.documentElement) return;
      const name =
        event.button === 0 ? "A" : event.button === 2 ? "B" : event.button === 1 ? "C" : null;
      if (!name) return;
      event.preventDefault();
      if (downState) pressed.current.add(`button:${name}`);
      else pressed.current.delete(`button:${name}`);
      publish();
    };
    const mouseDown = (event: MouseEvent) => mouseButton(event, true);
    const mouseUp = (event: MouseEvent) => mouseButton(event, false);
    const contextMenu = (event: MouseEvent) => {
      if (document.pointerLockElement === document.documentElement) event.preventDefault();
    };
    const blur = () => {
      pressed.current.clear();
      mouseVector.current = { x: 0, y: 0 };
      if (mouseReset.current !== undefined) window.clearTimeout(mouseReset.current);
      publish();
    };
    const pointerLockChange = () => {
      const captured = document.pointerLockElement === document.documentElement;
      setMouseCaptured(captured);
      if (!captured) {
        pressed.current.delete("button:A");
        pressed.current.delete("button:B");
        pressed.current.delete("button:C");
        mouseVector.current = { x: 0, y: 0 };
        publish();
      }
    };

    window.addEventListener("keydown", down, true);
    window.addEventListener("keyup", up, true);
    window.addEventListener("blur", blur);
    document.addEventListener("mousemove", mouseMove);
    document.addEventListener("mousedown", mouseDown, true);
    document.addEventListener("mouseup", mouseUp, true);
    document.addEventListener("contextmenu", contextMenu);
    document.addEventListener("pointerlockchange", pointerLockChange);
    const keepAlive = window.setInterval(() => onState(target, latestState.current), 50);
    const pressedAtCleanup = pressed.current;
    return () => {
      window.clearInterval(keepAlive);
      if (mouseReset.current !== undefined) window.clearTimeout(mouseReset.current);
      window.removeEventListener("keydown", down, true);
      window.removeEventListener("keyup", up, true);
      window.removeEventListener("blur", blur);
      document.removeEventListener("mousemove", mouseMove);
      document.removeEventListener("mousedown", mouseDown, true);
      document.removeEventListener("mouseup", mouseUp, true);
      document.removeEventListener("contextmenu", contextMenu);
      document.removeEventListener("pointerlockchange", pointerLockChange);
      if (document.pointerLockElement === document.documentElement) document.exitPointerLock();
      pressedAtCleanup.clear();
      onState(target, emptyState());
      onEnable(target, false);
    };
  }, [layout, onEnable, onState, publish, target]);

  const setButton = (name: string, down: boolean) => {
    if (down) pressed.current.add(`button:${name}`);
    else pressed.current.delete(`button:${name}`);
    publish();
  };

  const captureMouse = async () => {
    try {
      await document.documentElement.requestPointerLock();
    } catch {
      // Pointer lock can be denied by browser policy; keyboard/touch controls remain available.
    }
  };

  const layoutYKey = layout === "qwertz" ? "Y (KeyZ)" : "Y (KeyY)";

  return (
    <section className="fixed right-4 bottom-20 z-[60] w-[min(94vw,600px)] rounded-xl border border-slate-300/30 bg-slate-950/95 p-4 text-white shadow-2xl backdrop-blur">
      <header className="mb-3 flex items-center justify-between gap-3">
        <div>
          <h2 className="text-sm font-semibold">
            {target === "switch1" ? "Switch Pro Controller" : "Switch 2 Pro Controller 2"}
          </h2>
          <p className="text-xs text-slate-300">Keyboard, mouse and touch input mapping</p>
        </div>
        <button
          type="button"
          onClick={onClose}
          className="rounded-md px-3 py-1 text-sm hover:bg-white/10"
        >
          Close
        </button>
      </header>
      <div className="mb-3 rounded-md border border-amber-400/40 bg-amber-400/10 px-3 py-2 text-xs text-amber-100">
        Controller input is sent to the firmware over the active HID RPC session. The console
        connection is established only after the USB gadget enumerates.
      </div>
      <div className="mb-3 flex flex-wrap items-center gap-2 text-xs">
        <label htmlFor="switch-pro-generation" className="text-slate-300">
          Console generation
        </label>
        <select
          id="switch-pro-generation"
          value={target}
          onChange={event => {
            pressed.current.clear();
            setTarget(event.target.value as Target);
          }}
          className="rounded-md border border-white/15 bg-slate-800 px-2 py-1 text-white"
        >
          <option value="switch2">Nintendo Switch 2 · Pro Controller 2</option>
          <option value="switch1">Nintendo Switch · Pro Controller</option>
        </select>
      </div>
      <div className="mb-3 flex flex-wrap items-center gap-2 text-xs">
        <label htmlFor="switch2-keyboard-layout" className="text-slate-300">
          Keyboard layout
        </label>
        <select
          id="switch2-keyboard-layout"
          value={layout}
          onChange={event => {
            pressed.current.clear();
            setLayout(event.target.value as KeyboardLayout);
          }}
          className="rounded-md border border-white/15 bg-slate-800 px-2 py-1 text-white"
        >
          <option value="qwerty">QWERTY (US/UK)</option>
          <option value="qwertz">QWERTZ (German)</option>
        </select>
        <span className="text-slate-400">ZL: {layoutYKey} · WASD: left stick</span>
      </div>
      <div className="mb-3 flex flex-wrap items-center gap-2">
        <button
          type="button"
          onClick={captureMouse}
          className="rounded-md bg-indigo-600 px-3 py-2 text-xs font-medium hover:bg-indigo-500"
        >
          {mouseCaptured
            ? "Mouse captured · click Esc to release"
            : "Capture mouse for right stick"}
        </button>
        <span className="text-[10px] text-slate-400">
          {target === "switch2"
            ? "Move mouse to aim · left/right/middle click: A/B/C"
            : "Move mouse to aim · left/right click: A/B"}
        </span>
      </div>
      <div className="grid grid-cols-3 gap-3">
        <div className="rounded-lg bg-white/5 p-2">
          <p className="mb-2 text-center text-xs text-slate-300">Left stick · WASD</p>
          <div className="grid grid-cols-3 gap-1 text-center text-xs">
            <span />
            <kbd className="rounded bg-slate-700 p-2">W</kbd>
            <span />
            <kbd className="rounded bg-slate-700 p-2">A</kbd>
            <kbd className="rounded bg-slate-700 p-2">S</kbd>
            <kbd className="rounded bg-slate-700 p-2">D</kbd>
          </div>
          <p className="mt-2 text-center text-[10px] text-slate-400">
            {state.leftStick.x}, {state.leftStick.y}
          </p>
        </div>
        <div className="rounded-lg bg-white/5 p-2">
          <p className="mb-2 text-center text-xs text-slate-300">Right stick · Mouse / arrows</p>
          <div className="grid grid-cols-3 gap-1 text-center text-xs">
            <span />
            <kbd className="rounded bg-slate-700 p-2">↑</kbd>
            <span />
            <kbd className="rounded bg-slate-700 p-2">←</kbd>
            <kbd className="rounded bg-slate-700 p-2">↓</kbd>
            <kbd className="rounded bg-slate-700 p-2">→</kbd>
          </div>
          <p className="mt-2 text-center text-[10px] text-slate-400">
            {state.rightStick.x}, {state.rightStick.y}
          </p>
        </div>
        <div className="rounded-lg bg-white/5 p-2">
          <p className="mb-2 text-center text-xs text-slate-300">Face buttons</p>
          <div className="grid grid-cols-2 gap-1">
            {(["Y", "X", "B", "A"] as const).map(name => (
              <button
                key={name}
                type="button"
                onPointerDown={() => setButton(name, true)}
                onPointerUp={() => setButton(name, false)}
                onPointerLeave={() => setButton(name, false)}
                className={`rounded-full py-2 text-xs font-bold ${state.buttons[name] ? "bg-blue-500" : "bg-slate-700"}`}
              >
                {name}
              </button>
            ))}
          </div>
        </div>
      </div>
      <div className="mt-3 flex flex-wrap gap-1.5">
        {buttonNames
          .filter(
            name =>
              !["A", "B", "X", "Y"].includes(name) &&
              (target === "switch2" || !["GL", "GR", "C"].includes(name)),
          )
          .map(name => (
            <button
              key={name}
              type="button"
              onPointerDown={() => setButton(name, true)}
              onPointerUp={() => setButton(name, false)}
              onPointerLeave={() => setButton(name, false)}
              className={`rounded-md px-2 py-1 text-[10px] font-medium ${state.buttons[name] ? "bg-blue-500" : "bg-slate-700"}`}
            >
              {name}
            </button>
          ))}
      </div>
      <p className="mt-3 text-[10px] text-slate-400">
        Buttons: J/K/U/I · L/R: Q/E · ZL: {layoutYKey} · ZR: 3 · Plus/Minus: Enter/Backspace ·
        Home/Capture: Esc/Tab · D-pad: numpad 8/2/4/6{target === "switch2" ? " · GL/GR: F1/F2" : ""}
      </p>
    </section>
  );
}
