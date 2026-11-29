// The site's mark: the four signal bars the menu bar item draws.
export function WifiMark({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 16 16" aria-hidden="true" className={className}>
      <rect x="1" y="11" width="3" height="4" rx="0.5" fill="currentColor" />
      <rect x="5" y="8" width="3" height="7" rx="0.5" fill="currentColor" />
      <rect x="9" y="5" width="3" height="10" rx="0.5" fill="currentColor" />
      <rect x="13" y="2" width="3" height="13" rx="0.5" fill="currentColor" />
    </svg>
  )
}
