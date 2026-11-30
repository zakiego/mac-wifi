import { Button } from "@ui-sdk/react/button"
import { site } from "@/lib/site"
import { CopyCommand } from "./copy-command"
import { SignalStage } from "./signal-stage"

const CONTAINER = "mx-auto max-w-[1200px] px-4 sm:px-6 lg:px-8"
const PRIMARY =
  "inline-flex items-center rounded-full bg-invert font-[510] text-ink transition-[background-color,scale] duration-150 hover:bg-white active:scale-[0.97]"
const SECONDARY =
  "inline-flex items-center rounded-full font-[510] text-fg shadow-[inset_0_0_0_1px_rgb(255_255_255/0.14)] transition-[background-color,scale] duration-150 hover:bg-white/[0.06] active:scale-[0.97]"
const SMALL = "h-8 px-3 text-[13px]"
const LARGE = "h-11 px-5 text-[16px]"
const SECTION_TITLE = "text-[clamp(1.75rem,1.2rem+2.2vw,3rem)] leading-[1.1] font-[510] tracking-[-0.022em] text-balance"
const CARD =
  "flex h-full flex-col gap-2 rounded-xl border border-line bg-panel p-5 transition-colors duration-150 hover:border-line-2 hover:bg-[#141516]"

export function Hero() {
  return (
    <section aria-labelledby="hero" className={`${CONTAINER} pt-12 pb-24 md:pt-20 md:pb-32`}>
      <p className="enter mb-5 flex h-[26px] w-fit items-center gap-1.5 rounded-full bg-white/[0.04] pr-[11px] pl-[9px] text-[12px] font-[510] text-[#d0d6e0] shadow-[inset_0_0_0_1px_rgb(255_255_255/0.12)]">
        <span aria-hidden="true" className="size-1.5 rounded-full bg-[#e2b340] shadow-[0_0_0_3px_rgb(226_179_64/0.16)]" />
        Experimental
      </p>
      <h1
        id="hero"
        className="-ml-0.5 max-w-[780px] text-[clamp(2.375rem,1.4rem+4vw,4rem)] leading-[1.05] font-[510] tracking-[-0.022em] text-balance"
      >
        <span className="enter-blur inline-block">See how good</span>{" "}
        <span className="enter-blur inline-block [--delay:40ms]">your Mac&apos;s Wi-Fi</span>{" "}
        <span className="enter-blur inline-block [--delay:80ms]">really is</span>
      </h1>
      <p className="enter mt-5 max-w-[480px] text-[15px] leading-6 text-pretty text-muted [--delay:200ms] md:text-[17px] md:leading-[27px]">
        Live signal, channel, speed and latency in a window, the menu bar and your terminal
      </p>
      <div className="enter mt-8 flex flex-wrap gap-3 [--delay:260ms]">
        <Button render={<a href="/docs" />} className={`${PRIMARY} ${SMALL}`}>
          Read the docs
        </Button>
        <Button render={<a href={site.releases} />} className={`${SECONDARY} ${SMALL}`}>
          Download
        </Button>
      </div>
      <SignalStage />
    </section>
  )
}

const PLACES: { title: string; text: string; href: string }[] = [
  { title: "Window", text: "Signal, noise, channel, rate and latency at a glance, refreshed every 5 seconds.", href: "/docs/what-it-shows" },
  { title: "Menu bar", text: "Bars and dBm always in view, with the details one click away.", href: "/docs/menu-bar" },
  { title: "Terminal", text: "mac-wifi status --json for scripts, and watch for a walk around the house.", href: "/docs/cli" },
]

export function Places() {
  return (
    <section aria-labelledby="places" className="border-t border-white/[0.08]">
      <div className={`${CONTAINER} py-24 md:py-32`}>
        <h2 id="places" className={SECTION_TITLE}>
          Three places to look. <span className="text-muted">One binary behind them.</span>
        </h2>
        <ul className="mt-12 grid gap-3 md:grid-cols-3">
          {PLACES.map(({ title, text, href }) => (
            <li key={title}>
              <a href={href} className={CARD}>
                <span className="text-[17px] font-[510]">{title}</span>
                <span className="text-[15px] leading-6 text-muted">{text}</span>
              </a>
            </li>
          ))}
        </ul>
      </div>
    </section>
  )
}

export function Install() {
  return (
    <section aria-labelledby="install" className="border-t border-white/[0.08]">
      <div className={`${CONTAINER} grid items-center gap-8 py-24 md:grid-cols-2 md:py-32`}>
        <div>
          <h2 id="install" className={SECTION_TITLE}>
            One line to install
          </h2>
          <p className="mt-4 max-w-[440px] text-[15px] leading-6 text-muted">
            It checks the release&apos;s signature, puts the app in Applications and opens it. Run it again to update. Apple silicon and Intel.{" "}
            <a href="/docs" className="text-fg-2 transition-colors duration-100 hover:text-fg">
              Other ways to install →
            </a>
          </p>
        </div>
        <CopyCommand command={site.install} />
      </div>
    </section>
  )
}

const SOURCES: { tool: string; reads: string }[] = [
  { tool: "system_profiler", reads: "signal, channel, rate, security" },
  { tool: "ipconfig getsummary", reads: "network name, BSSID, IP, router" },
  { tool: "ping", reads: "latency to the router and 1.1.1.1" },
]

export function Sources() {
  return (
    <section aria-labelledby="sources" className="border-t border-white/[0.08]">
      <div className={`${CONTAINER} py-24 md:py-32`}>
        <h2 id="sources" className={SECTION_TITLE}>
          No private APIs. <span className="text-muted">Only the tools your Mac already has.</span>
        </h2>
        <a href="/docs/how-it-works" className={`${CARD} mt-12`}>
          <ul className="grid gap-3 md:grid-cols-3">
            {SOURCES.map(({ tool, reads }) => (
              <li key={tool} className="flex flex-col gap-1">
                <code className="font-mono text-[13px] text-fg-2">{tool}</code>
                <span className="text-[15px] leading-6 text-muted">{reads}</span>
              </li>
            ))}
          </ul>
        </a>
      </div>
    </section>
  )
}

export function Closing() {
  return (
    <section aria-labelledby="closing" className="border-t border-white/[0.08]">
      <div className={`${CONTAINER} flex flex-col items-center py-24 text-center md:py-32`}>
        <h2 id="closing" className="text-[clamp(2rem,1.2rem+3.4vw,4rem)] leading-[1.05] font-[510] tracking-[-0.022em] text-balance">
          Find the weak spot in your house
        </h2>
        <div className="mt-8 flex flex-wrap justify-center gap-3">
          <Button render={<a href="/docs" />} className={`${PRIMARY} ${LARGE}`}>
            Read the docs
          </Button>
          <Button render={<a href={site.releases} />} className={`${SECONDARY} ${LARGE}`}>
            Download
          </Button>
        </div>
      </div>
    </section>
  )
}
