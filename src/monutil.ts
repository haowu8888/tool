// Shared sensor/level helpers used by both the monitor page (src/monitor.ts)
// and the small floating overlay window (src/overlay.ts), kept separate so
// the overlay does not load the full monitor page or its global listeners.
import type { MonitorSample } from "./mygo";
import { settings } from "./settings";

// level colors a temperature: ok, warm from 15 below the warning, hot.
export function level(temp: number) {
  const warn = settings.monitor.tempWarn;
  return temp >= warn ? "hot" : temp >= warn - 15 ? "warm" : "ok";
}

export function loadLevel(percent: number) {
  return percent >= 90 ? "hot" : percent >= 70 ? "warm" : "ok";
}

// This laptop does not report its fan's speed, so the fan's effort is
// guessed from the CPU's temperature and power over the last 10 seconds,
// which is what the fan follows.
const fanWindow = 10_000;
const fanSamples: { time: number; temp: number; power: number }[] = [];

export const fanTip =
  "这台华为笔记本读不到风扇转速，这里按 CPU 最近 10 秒的平均温度和功耗估计，仅供参考：平均 ≥80°C 或 ≥35 W 时风扇一般在高速转，≥68°C 或 ≥20 W 中速，再低多半很安静或停转。";

// feedFan keeps a sample for the guess.
export function feedFan(s: MonitorSample) {
  if (!s.cpu.temp || fanSamples.at(-1)?.time === s.time) return;
  fanSamples.push({ time: s.time, temp: s.cpu.temp, power: s.cpu.power });
  while (fanSamples.length && fanSamples[0]!.time < s.time - fanWindow) fanSamples.shift();
}

// fanGuess is the fan's likely effort, or null without the CPU's
// temperature.
export function fanGuess(): { level: "hot" | "warm" | "ok"; label: string; temp: number; power: number } | null {
  if (!fanSamples.length) return null;
  const temp = fanSamples.reduce((n, x) => n + x.temp, 0) / fanSamples.length;
  const power = fanSamples.reduce((n, x) => n + x.power, 0) / fanSamples.length;
  if (temp >= 80 || power >= 35) return { level: "hot", label: "高速", temp, power };
  if (temp >= 68 || power >= 20) return { level: "warm", label: "中速", temp, power };
  return { level: "ok", label: "安静", temp, power };
}

// diskTemp is the hottest disk's own temperature, its first sensor.
export function diskTemp(s: MonitorSample) {
  return Math.max(0, ...s.temps.filter((t) => t.group === "硬盘" && !t.name.includes("传感器")).map((t) => t.value));
}
