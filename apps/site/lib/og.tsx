import { ImageResponse } from "next/og"

export const ogSize = { width: 1200, height: 630 }
export const ogAlt = "mac-wifi: see how good your Mac's Wi-Fi really is"

// The mark from components/wifi-mark.tsx: the menu bar item's four bars.
function Mark({ size, fg }: { size: number; fg: string }) {
  return (
    <svg width={size} height={size} viewBox="0 0 16 16">
      <rect x="1" y="11" width="3" height="4" rx="0.5" fill={fg} />
      <rect x="5" y="8" width="3" height="7" rx="0.5" fill={fg} />
      <rect x="9" y="5" width="3" height="10" rx="0.5" fill={fg} />
      <rect x="13" y="2" width="3" height="13" rx="0.5" fill={fg} />
    </svg>
  )
}

export function markImage(size: number) {
  return new ImageResponse(
    (
      <div style={{ display: "flex", width: "100%", height: "100%", alignItems: "center", justifyContent: "center", background: "#08090a" }}>
        <Mark size={size * 0.56} fg="#f7f8f8" />
      </div>
    ),
    { width: size, height: size },
  )
}

// One card for the home page and every docs page. `kicker` replaces
// "by Zakiego" on a docs page, the way ui.md's Social card asks.
export function ogImage({
  kicker,
  title = "See how good your Mac\u2019s Wi-Fi really is",
  description = "Live signal, channel, speed and latency in a window, the menu bar and your terminal",
}: { kicker?: string; title?: string; description?: string } = {}) {
  return new ImageResponse(
    (
      <div
        style={{
          display: "flex",
          flexDirection: "column",
          justifyContent: "space-between",
          width: "100%",
          height: "100%",
          padding: 72,
          background: "#08090a",
          backgroundImage: "radial-gradient(circle at 1px 1px, rgba(255,255,255,0.07) 1px, transparent 0)",
          backgroundSize: "24px 24px",
          color: "#f7f8f8",
        }}
      >
        <div style={{ display: "flex", alignItems: "center", gap: 18 }}>
          <Mark size={48} fg="#f7f8f8" />
          <div style={{ fontSize: 36, fontWeight: 600, letterSpacing: "-0.02em" }}>mac-wifi</div>
          <div style={{ fontSize: 36, letterSpacing: "-0.02em", color: "#8a8f98" }}>{kicker ?? "by Zakiego"}</div>
        </div>
        <div style={{ display: "flex", flexDirection: "column", gap: 24 }}>
          <div style={{ fontSize: 72, lineHeight: 1.06, fontWeight: 500, letterSpacing: "-0.022em", maxWidth: 980 }}>{title}</div>
          <div style={{ display: "flex", fontSize: 32, color: "#8a8f98", maxWidth: 980 }}>{description}</div>
          {!kicker && (
            <div style={{ display: "flex", gap: 12 }}>
              {["-58 dBm", "Good", "149 \u00b7 5 GHz"].map((chip) => (
                <div
                  key={chip}
                  style={{ display: "flex", fontSize: 28, color: chip === "Good" ? "#4cb782" : "#d0d6e0", border: "1px solid #34343a", borderRadius: 999, padding: "6px 20px" }}
                >
                  {chip}
                </div>
              ))}
            </div>
          )}
        </div>
        <div style={{ display: "flex", fontSize: 32, color: "#8a8f98" }}>mac-wifi.zakiego.com</div>
      </div>
    ),
    ogSize,
  )
}
