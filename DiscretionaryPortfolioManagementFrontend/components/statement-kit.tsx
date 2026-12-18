'use client'

// Shared visual building blocks for the printable statement templates
// (client-statements-page.tsx, sibk-statement-page.tsx) — kept in one place
// so both documents stay visually identical: same wordmark, same KPI box
// styling, matching the branded reference templates.

export function StatementLogo() {
  return (
    <div className="statement-logo">
      <svg viewBox="0 0 48 48" width="40" height="40" aria-hidden="true">
        <g fill="none" stroke="#16284a" strokeWidth="1.6">
          <rect x="14" y="14" width="20" height="20" transform="rotate(0 24 24)" />
          <rect x="14" y="14" width="20" height="20" transform="rotate(45 24 24)" />
        </g>
        <circle cx="24" cy="24" r="4" fill="#16284a" />
      </svg>
      <div className="statement-wordmark">
        <strong>SALAAM</strong>
        <span>INVESTMENT BANK</span>
      </div>
    </div>
  )
}

export function StatementKpi({ label, value }: { label: string; value: string }) {
  return (
    <div className="statement-kpi">
      <span>{label}</span>
      <strong>{value}</strong>
    </div>
  )
}
