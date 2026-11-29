"use client"

// The hero visual: the window, the menu bar item and `mac-wifi watch`, all
// showing one drifting signal. Ported from site/index.html, the old landing.
import { useEffect, useRef, useState } from "react"

type Line = { at: string; rssi: number; quality: string }

// Thresholds from internal/collect/wifi.go, SignalQuality.
const quality = (rssi: number) => (rssi >= -55 ? "Excellent" : rssi >= -67 ? "Good" : rssi >= -75 ? "Fair" : "Poor")
const lit = (rssi: number) => (rssi >= -55 ? 4 : rssi >= -67 ? 3 : rssi >= -75 ? 2 : 1)
const pad = (n: number) => String(n).padStart(2, "0")
// The demo clock starts at 9:41 and moves 5 s per line, like the real refresh.
const START = new Date(2026, 10, 28, 9, 41, 0).getTime()
const STEP_MS = 2200
// A fixed walk, so the server render and the first client render agree.
const WALK = [-58, -61, -57, -55, -59, -64, -68, -66, -62, -60, -56, -58]

function lineAt(step: number): Line {
  const at = new Date(START + step * 5000)
  const rssi = WALK[step % WALK.length]!
  return { at: `${pad(at.getHours())}:${pad(at.getMinutes())}:${pad(at.getSeconds())}`, rssi, quality: quality(rssi) }
}

function useSignal() {
  const [step, setStep] = useState(2)
  const stage = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (matchMedia("(prefers-reduced-motion: reduce)").matches) return
    let inView = true
    let timer: ReturnType<typeof setInterval> | undefined
    const sync = () => {
      clearInterval(timer)
      timer = undefined
      if (inView && !document.hidden) timer = setInterval(() => setStep((s) => s + 1), STEP_MS)
    }
    const observer = new IntersectionObserver(([entry]) => {
      inView = !!entry?.isIntersecting
      sync()
    })
    if (stage.current) observer.observe(stage.current)
    document.addEventListener("visibilitychange", sync)
    sync()
    return () => {
      observer.disconnect()
      document.removeEventListener("visibilitychange", sync)
      clearInterval(timer)
    }
  }, [])

  const lines = Array.from({ length: Math.min(step + 1, 6) }, (_, i) => lineAt(step - Math.min(step, 5) + i))
  return { stage, now: lineAt(step), lines }
}

function Bars({ on }: { on: number }) {
  return (
    <svg viewBox="0 0 16 16" className="size-[15px]">
      {[
        [1, 11, 4],
        [5, 8, 7],
        [9, 5, 10],
        [13, 2, 13],
      ].map(([x, y, h], i) => (
        <rect key={x} x={x} y={y} width="3" height={h} rx="0.5" fill="currentColor" opacity={i < on ? 1 : 0.28} />
      ))}
    </svg>
  )
}

function TitleBar({ title }: { title: string }) {
  return (
    <div className="flex h-[30px] items-center gap-[7px] border-b border-white/[0.06] px-3">
      <i className="size-[11px] rounded-full bg-[#3a3a3e]" />
      <i className="size-[11px] rounded-full bg-[#3a3a3e]" />
      <i className="size-[11px] rounded-full bg-[#3a3a3e]" />
      <span className="mr-10 flex-1 text-center text-[12px] text-muted">{title}</span>
    </div>
  )
}

export function SignalStage() {
  const { stage, now, lines } = useSignal()
  return (
    <figure ref={stage} className="stage relative mt-14 overflow-hidden rounded-xl border border-line pb-6 md:mt-20">
      <div className="stage-dots pointer-events-none absolute inset-0" aria-hidden="true" />
      <div aria-hidden="true" className="relative flex h-[30px] items-center justify-end gap-4 border-b border-white/[0.08] bg-white/[0.05] px-3.5 text-[12.5px] text-fg-2 tabular-nums">
        <span className="flex items-center gap-1.5 rounded-[5px] bg-white/[0.12] px-2 py-0.5 text-fg">
          <Bars on={lit(now.rssi)} />
          {now.rssi} dBm
        </span>
        <span className="hidden text-muted sm:inline">Fri 9:41</span>
      </div>
      <div aria-hidden="true" className="relative flex flex-col items-center gap-0 px-5 pt-6 md:block md:min-h-[520px] md:px-9 md:pt-9">
        <div className="relative z-[1] w-full max-w-[300px] overflow-hidden rounded-xl border border-white/10 bg-[#141416] shadow-[0_24px_64px_rgba(0,0,0,0.55),0_2px_8px_rgba(0,0,0,0.4)]">
          <TitleBar title="Wi-Fi" />
          <img src="/app.webp" alt="" width={880} height={1390} className="block h-auto w-full" />
        </div>
        <div className="relative z-[2] -mt-14 w-full max-w-[420px] overflow-hidden rounded-xl border border-white/10 bg-[rgba(15,16,17,0.92)] shadow-[0_24px_64px_rgba(0,0,0,0.6)] backdrop-blur-md md:absolute md:right-9 md:bottom-0 md:mt-0">
          <TitleBar title="mac-wifi watch" />
          <pre className="m-0 h-[150px] overflow-hidden px-3.5 pt-3 pb-3.5 font-mono text-[11.5px] leading-[1.75] text-fg-2 tabular-nums">
            <span className="text-muted">$ </span>mac-wifi watch
            {lines.map((line) => (
              <span key={line.at}>
                {"\n"}
                {line.at}
                {"  "}
                {String(line.rssi).padStart(4)} dBm{"  "}
                <span className={line.quality === "Fair" ? "text-[#f0bf00]" : "text-[#4cb782]"}>{line.quality.padEnd(9)}</span>
                {"  "}149 · 5 GHz · 80 MHz
              </span>
            ))}
          </pre>
        </div>
      </div>
      <figcaption className="sr-only">mac-wifi showing a live signal in the window, the menu bar and the terminal</figcaption>
    </figure>
  )
}
