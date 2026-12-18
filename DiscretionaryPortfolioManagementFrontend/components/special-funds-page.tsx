'use client'

import { useMemo, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { ChevronDown, ChevronRight, LoaderCircle, Plus, RefreshCw, Wallet, X } from "lucide-react"
import { apiRequest, displayValue, getField, unwrapCollection } from "@/lib/api/client"
import { EmptyState, ErrorState, KpiCard, formatAmount, getId, readError, toNumber } from "./report-helpers"

export function SpecialFundsPage({ apiUrl, token }: { apiUrl: string; token: string | null }) {
  const queryClient = useQueryClient()
  const [expandedId, setExpandedId] = useState<string | null>(null)
  const [showCreateFund, setShowCreateFund] = useState(false)
  const [showCreateSubscription, setShowCreateSubscription] = useState<string | null>(null)
  const [navFormOpenFor, setNavFormOpenFor] = useState<string | null>(null)
  const [allocateResult, setAllocateResult] = useState<Record<string, unknown>[] | null>(null)

  const fundsQuery = useQuery({
    queryKey: ["special-funds", apiUrl, token],
    queryFn: async () => (await apiRequest(apiUrl, "/api/getspecialfunds", {}, token)).data,
    enabled: !!token,
    retry: false,
  })
  const funds = unwrapCollection(fundsQuery.data)

  const totalSubscriptions = funds.reduce((sum: number, f) => sum + ((getField(f, "subscriptions") as unknown[] | undefined)?.length || 0), 0)
  const totalCost = funds.reduce((sum: number, f) => {
    const subs = (getField(f, "subscriptions") as Record<string, unknown>[] | undefined) || []
    return sum + subs.reduce((s: number, sub) => s + toNumber(sub.amount_subscribed), 0)
  }, 0)

  function toggleExpanded(id: string) {
    setExpandedId((current) => (current === id ? null : id))
    setAllocateResult(null)
    setNavFormOpenFor(null)
  }

  return (
    <section>
      <div className="page-heading">
        <div>
          <div className="eyebrow">INVESTMENT MANAGEMENT</div>
          <h1>Special funds</h1>
          <p>Pooled external funds held in custody — NAV gains allocated pro-rata across each portfolio's own subscription.</p>
        </div>
        <div className="heading-actions">
          <button className="primary-button" disabled={!token} onClick={() => setShowCreateFund(true)}>
            <Plus size={16} />
            New fund
          </button>
          <button className="secondary-button" disabled={!token} onClick={() => { if (token) void fundsQuery.refetch() }}>
            <RefreshCw size={14} />
            Refresh
          </button>
        </div>
      </div>

      <div className="metrics-grid" style={{ marginBottom: 14 }}>
        <KpiCard label="Special funds" value={String(funds.length)} icon={<Wallet size={17} />} />
        <KpiCard label="Subscriptions" value={String(totalSubscriptions)} />
        <KpiCard label="Total cost basis" value={formatAmount(totalCost)} />
      </div>

      <section className="data-panel">
        <div className="panel-toolbar">
          <div className="panel-title">
            <strong>Fund register</strong>
            <span>{fundsQuery.isLoading ? "Loading records" : `${funds.length} funds`}</span>
          </div>
        </div>

        {fundsQuery.isLoading ? (
          <div className="detail-loading"><LoaderCircle className="spin" size={18} />Loading…</div>
        ) : fundsQuery.error ? (
          <ErrorState message={readError(fundsQuery.error)} onRetry={() => fundsQuery.refetch()} apiUrl={apiUrl} />
        ) : funds.length ? (
          <div className="fund-list">
            {funds.map((item) => {
              const id = getId(item)
              const isExpanded = expandedId === id
              const subs = (getField(item, "subscriptions") as Record<string, unknown>[] | undefined) || []
              const fundCost = subs.reduce((sum, sub) => sum + toNumber(sub.amount_subscribed), 0)
              return (
                <div key={id}>
                  <div className="fund-row" onClick={() => toggleExpanded(id)}>
                    <span className="expand-icon">{isExpanded ? <ChevronDown size={18} /> : <ChevronRight size={18} />}</span>
                    <div className="fund-info">
                      <strong>{displayValue(getField(item, "name"))}</strong>
                      <span>{displayValue(getField(item, "fund_manager"))} · {displayValue(getField(item, "bank.name"))}</span>
                    </div>
                    <div className="fund-metric">
                      <span className="metric-label">Subscriptions</span>
                      <strong>{subs.length}</strong>
                    </div>
                    <div className="fund-metric">
                      <span className="metric-label">Total cost basis</span>
                      <strong>{formatAmount(fundCost)} {displayValue(getField(item, "currency"))}</strong>
                    </div>
                    <div className="fund-metric fund-metric-status">
                      <span className="metric-label">Status</span>
                      <span className={`status-chip ${String(getField(item, "status")).toUpperCase() === "ACTIVE" ? "status-active" : ""}`}>{displayValue(getField(item, "status"))}</span>
                    </div>
                  </div>

                  {isExpanded && (
                    <FundDetail
                      apiUrl={apiUrl}
                      token={token}
                      fundId={id}
                      fundCurrency={String(getField(item, "currency") || "")}
                      subscriptions={subs}
                      onAddSubscription={() => setShowCreateSubscription(id)}
                      navFormOpen={navFormOpenFor === id}
                      onToggleNavForm={() => setNavFormOpenFor((current) => (current === id ? null : id))}
                      allocateResult={allocateResult}
                      onAllocated={(results) => {
                        setAllocateResult(results)
                        void queryClient.invalidateQueries({ queryKey: ["special-funds"] })
                        void queryClient.invalidateQueries({ queryKey: ["special-fund-nav-entries", id] })
                      }}
                      onNavRecorded={() => {
                        setNavFormOpenFor(null)
                        void queryClient.invalidateQueries({ queryKey: ["special-fund-nav-entries", id] })
                      }}
                    />
                  )}
                </div>
              )
            })}
          </div>
        ) : (
          <EmptyState title="No special funds" description="No external pooled funds have been registered yet." />
        )}
      </section>

      {showCreateFund && (
        <CreateFundDialog
          apiUrl={apiUrl}
          token={token}
          onClose={() => setShowCreateFund(false)}
          onCreated={() => { setShowCreateFund(false); void queryClient.invalidateQueries({ queryKey: ["special-funds"] }) }}
        />
      )}
      {showCreateSubscription && (
        <CreateSubscriptionDialog
          apiUrl={apiUrl}
          token={token}
          fundId={showCreateSubscription}
          onClose={() => setShowCreateSubscription(null)}
          onCreated={() => { setShowCreateSubscription(null); void queryClient.invalidateQueries({ queryKey: ["special-funds"] }) }}
        />
      )}

      <style jsx>{`
        .fund-list > div { border-bottom: 1px solid #edf0f2; }
        .fund-list > div:last-child { border-bottom: none; }
        .fund-row { display: grid; grid-template-columns: 22px minmax(180px, 1.8fr) repeat(2, minmax(120px, 1fr)) 130px; align-items: center; gap: 18px; padding: 14px 18px; cursor: pointer; }
        .fund-row:hover { background: #fafbfb; }
        .expand-icon { color: #8b969d; display: flex; }
        .fund-info { display: flex; flex-direction: column; gap: 3px; }
        .fund-info strong { font-size: 12px; color: #172c3d; }
        .fund-info span { font-size: 10px; color: #8b969d; }
        .fund-metric { display: flex; flex-direction: column; gap: 2px; }
        .metric-label { font-size: 9px; text-transform: uppercase; letter-spacing: 0.04em; color: #99a4aa; }
        .fund-metric strong { font-size: 11.5px; color: #293c49; }
      `}</style>
    </section>
  )
}

function FundDetail({
  apiUrl,
  token,
  fundId,
  fundCurrency,
  subscriptions,
  onAddSubscription,
  navFormOpen,
  onToggleNavForm,
  allocateResult,
  onAllocated,
  onNavRecorded,
}: {
  apiUrl: string
  token: string | null
  fundId: string
  fundCurrency: string
  subscriptions: Record<string, unknown>[]
  onAddSubscription: () => void
  navFormOpen: boolean
  onToggleNavForm: () => void
  allocateResult: Record<string, unknown>[] | null
  onAllocated: (results: Record<string, unknown>[]) => void
  onNavRecorded: () => void
}) {
  const navEntriesQuery = useQuery({
    queryKey: ["special-fund-nav-entries", fundId, apiUrl, token],
    queryFn: async () => (await apiRequest(apiUrl, `/api/specialfunds/${encodeURIComponent(fundId)}/nav-entries`, {}, token)).data,
    enabled: !!token,
    retry: false,
  })
  const navEntries = unwrapCollection(navEntriesQuery.data)
  const queryClient = useQueryClient()

  const allocateMutation = useMutation({
    mutationFn: async (entryId: string) => (await apiRequest(apiUrl, `/api/specialfunds/nav-entries/${encodeURIComponent(entryId)}/allocate`, { method: "POST" }, token)).data,
    onSuccess: (result) => {
      const payload = result as Record<string, unknown>
      onAllocated((payload.allocations as Record<string, unknown>[]) || [])
      void queryClient.invalidateQueries({ queryKey: ["special-fund-nav-entries", fundId] })
    },
  })

  return (
    <div className="fund-expanded" onClick={(event) => event.stopPropagation()}>
      <div className="fund-section">
        <div className="fund-section-header">
          <strong>Subscriptions</strong>
          <button className="secondary-button compact" onClick={onAddSubscription}><Plus size={13} />Add subscription</button>
        </div>
        {subscriptions.length ? (
          <table className="mini-table">
            <thead><tr><th>Subscription</th><th>Portfolio</th><th className="num-col">Cost basis</th><th>Subscribed</th><th>Status</th></tr></thead>
            <tbody>
              {subscriptions.map((sub, idx) => (
                <tr key={idx}>
                  <td>{displayValue(sub.subscription_number)}</td>
                  <td>{displayValue(getField(sub, "portfolio.portfolio_code"))}</td>
                  <td className="num-col">{formatAmount(sub.amount_subscribed)} {fundCurrency}</td>
                  <td>{displayValue(sub.subscription_date).slice(0, 10)}</td>
                  <td><span className={`status-chip ${String(sub.status).toUpperCase() === "ACTIVE" ? "status-active" : ""}`}>{displayValue(sub.status)}</span></td>
                </tr>
              ))}
            </tbody>
          </table>
        ) : (
          <EmptyState title="No subscriptions" description="No portfolio has subscribed into this fund yet." />
        )}
      </div>

      <div className="fund-section">
        <div className="fund-section-header">
          <strong>NAV entries</strong>
          <button className="secondary-button compact" onClick={onToggleNavForm}><Plus size={13} />Record NAV entry</button>
        </div>
        {navFormOpen && (
          <RecordNavEntryForm apiUrl={apiUrl} token={token} fundId={fundId} onRecorded={onNavRecorded} />
        )}
        {allocateResult && (
          <div className="output-notice" style={{ marginBottom: 12 }}>
            <div><strong>NAV entry allocated</strong></div>
            <div className="metrics-grid" style={{ marginTop: 8, marginBottom: 0 }}>
              {allocateResult.map((row, idx) => (
                <article className="metric-card" key={idx}>
                  <div className="metric-top"><span>Subscription share</span></div>
                  <strong>{formatAmount(row.gross_profit)}</strong>
                  <span className="metric-note">Net of WHT: {formatAmount(row.net_of_wht_profit)} · Custody fee: {formatAmount(row.custody_fee_total)}</span>
                </article>
              ))}
            </div>
          </div>
        )}
        {navEntriesQuery.isLoading ? (
          <div style={{ padding: 16, textAlign: "center" }}><LoaderCircle className="spin" size={18} /></div>
        ) : navEntries.length ? (
          <table className="mini-table">
            <thead><tr><th>Period</th><th className="num-col">NAV gain/(loss)</th><th>Notes</th><th>Status</th><th /></tr></thead>
            <tbody>
              {navEntries.map((entry, idx) => {
                const allocated = Boolean(getField(entry, "allocated_at"))
                const entryId = String(getField(entry, "id") || "")
                return (
                  <tr key={idx}>
                    <td>{displayValue(getField(entry, "period_start")).slice(0, 10)} – {displayValue(getField(entry, "period_end")).slice(0, 10)}</td>
                    <td className="num-col">{formatAmount(getField(entry, "nav_gain_loss"))}</td>
                    <td>{displayValue(getField(entry, "notes"))}</td>
                    <td><span className={`status-chip ${allocated ? "status-active" : ""}`}>{allocated ? "ALLOCATED" : "PENDING"}</span></td>
                    <td>
                      {!allocated && (
                        <button className="secondary-button compact" disabled={allocateMutation.isPending} onClick={() => allocateMutation.mutate(entryId)}>
                          {allocateMutation.isPending ? <LoaderCircle className="spin" size={13} /> : null}
                          Allocate
                        </button>
                      )}
                    </td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        ) : (
          <EmptyState title="No NAV entries" description="No monthly NAV gain/loss has been recorded for this fund yet." />
        )}
      </div>

      <style jsx>{`
        .fund-expanded { padding: 14px 18px 18px; background: #fbfcfc; border-top: 1px solid #edf0f2; display: flex; flex-direction: column; gap: 18px; }
        .fund-section-header { display: flex; align-items: center; justify-content: space-between; margin-bottom: 8px; }
        .fund-section-header strong { font-size: 11px; text-transform: uppercase; letter-spacing: 0.03em; color: #68767f; }
        .mini-table { width: 100%; border-collapse: collapse; font-size: 10.5px; }
        .mini-table th { text-align: left; padding: 6px 10px; color: #8b969d; font-weight: 650; font-size: 9px; text-transform: uppercase; border-bottom: 1px solid #e4e9ec; }
        .mini-table td { padding: 6px 10px; border-bottom: 1px solid #f1f3f4; color: #293c49; }
        .num-col { text-align: right; }
      `}</style>
    </div>
  )
}

function RecordNavEntryForm({ apiUrl, token, fundId, onRecorded }: { apiUrl: string; token: string | null; fundId: string; onRecorded: () => void }) {
  const [periodStart, setPeriodStart] = useState("")
  const [periodEnd, setPeriodEnd] = useState("")
  const [navGainLoss, setNavGainLoss] = useState("")
  const [notes, setNotes] = useState("")
  const [error, setError] = useState("")

  const mutation = useMutation({
    mutationFn: async () => (await apiRequest(apiUrl, `/api/specialfunds/${encodeURIComponent(fundId)}/nav-entries`, { method: "POST", body: JSON.stringify({ period_start: periodStart, period_end: periodEnd, nav_gain_loss: navGainLoss, notes }) }, token)).data,
    onSuccess: () => onRecorded(),
    onError: (err) => setError(readError(err)),
  })

  return (
    <div className="nav-form">
      <label className="field-label">Period start<input type="date" value={periodStart} onChange={(event) => setPeriodStart(event.target.value)} /></label>
      <label className="field-label">Period end<input type="date" value={periodEnd} onChange={(event) => setPeriodEnd(event.target.value)} /></label>
      <label className="field-label">NAV gain/(loss)<input value={navGainLoss} onChange={(event) => setNavGainLoss(event.target.value)} placeholder="e.g. 2575 or -400" /></label>
      <label className="field-label">Notes<input value={notes} onChange={(event) => setNotes(event.target.value)} placeholder="Optional" /></label>
      {error && <p className="field-hint" style={{ color: "#c0392b" }}>{error}</p>}
      <button
        className="primary-button compact"
        disabled={mutation.isPending}
        onClick={() => {
          if (!periodStart || !periodEnd || !navGainLoss) { setError("Period start, period end and NAV gain/loss are required."); return }
          setError("")
          mutation.mutate()
        }}
      >
        {mutation.isPending ? <LoaderCircle className="spin" size={14} /> : null}
        Save NAV entry
      </button>
      <style jsx>{`
        .nav-form { display: flex; flex-wrap: wrap; gap: 12px; align-items: flex-end; margin-bottom: 14px; padding: 12px; border: 1px solid #e4e9ec; border-radius: 8px; background: #fff; }
      `}</style>
    </div>
  )
}

function CreateFundDialog({ apiUrl, token, onClose, onCreated }: { apiUrl: string; token: string | null; onClose: () => void; onCreated: () => void }) {
  const [form, setForm] = useState({ fund_code: "", name: "", fund_manager: "", bank_id: "", currency: "USD" })
  const [error, setError] = useState("")
  const banksQuery = useQuery({ queryKey: ["banks-for-fund", apiUrl, token], queryFn: async () => (await apiRequest(apiUrl, "/api/getbanks", {}, token)).data, enabled: !!token, retry: false })
  const banks = unwrapCollection(banksQuery.data)

  const mutation = useMutation({
    mutationFn: async () => (await apiRequest(apiUrl, "/api/createspecialfund", { method: "POST", body: JSON.stringify(form) }, token)).data,
    onSuccess: () => onCreated(),
    onError: (err) => setError(readError(err)),
  })

  return (
    <div className="modal-backdrop" role="presentation" onMouseDown={(event) => { if (event.target === event.currentTarget) onClose() }}>
      <section className="modal-card" role="dialog" aria-modal="true" aria-labelledby="create-fund-title">
        <div className="modal-header">
          <div><span className="eyebrow">Investment management</span><h2 id="create-fund-title">New special fund</h2></div>
          <button className="icon-button" onClick={onClose} aria-label="Close dialog"><X size={18} /></button>
        </div>
        <p className="modal-description">Register the external pooled fund itself — any portfolio can then subscribe into it.</p>
        <label className="field-label">Fund code<input value={form.fund_code} onChange={(event) => setForm({ ...form, fund_code: event.target.value })} placeholder="e.g. MANSA-X" /></label>
        <label className="field-label">Fund name<input value={form.name} onChange={(event) => setForm({ ...form, name: event.target.value })} placeholder="e.g. Mansa X Shariah Special Fund" /></label>
        <label className="field-label">Fund manager<input value={form.fund_manager} onChange={(event) => setForm({ ...form, fund_manager: event.target.value })} placeholder="e.g. Standard Investment Bank" /></label>
        <label className="field-label">Custodian bank<select value={form.bank_id} onChange={(event) => setForm({ ...form, bank_id: event.target.value })}><option value="">Select bank</option>{banks.map((item, index) => { const row = item as Record<string, unknown>; const id = String(row.id || ""); return <option key={id || index} value={id}>{displayValue(row.name)}</option> })}</select></label>
        <label className="field-label">Currency<input value={form.currency} onChange={(event) => setForm({ ...form, currency: event.target.value })} placeholder="USD" /></label>
        {error && <p className="field-hint" style={{ color: "#c0392b" }}>{error}</p>}
        <div className="modal-footer">
          <button className="secondary-button" onClick={onClose}>Cancel</button>
          <button
            className="primary-button"
            disabled={mutation.isPending}
            onClick={() => {
              if (!form.fund_code || !form.name || !form.bank_id) { setError("Fund code, name and custodian bank are required."); return }
              setError("")
              mutation.mutate()
            }}
          >
            {mutation.isPending ? <LoaderCircle className="spin" size={16} /> : null}
            Create fund
          </button>
        </div>
      </section>
    </div>
  )
}

function CreateSubscriptionDialog({ apiUrl, token, fundId, onClose, onCreated }: { apiUrl: string; token: string | null; fundId: string; onClose: () => void; onCreated: () => void }) {
  const [form, setForm] = useState({
    subscription_number: "",
    portfolio_id: "",
    amount_subscribed: "",
    subscription_date: "",
    maturity_date: "",
    wht_rate_pct: "0",
    client_share_percentage: "70",
    sibk_share_percentage: "30",
  })
  const [error, setError] = useState("")
  const portfoliosQuery = useQuery({ queryKey: ["portfolios-for-subscription", apiUrl, token], queryFn: async () => (await apiRequest(apiUrl, "/api/getportfolios", {}, token)).data, enabled: !!token, retry: false })
  const portfolios = unwrapCollection(portfoliosQuery.data)

  const mutation = useMutation({
    mutationFn: async () => (await apiRequest(apiUrl, "/api/createspecialfundsubscription", { method: "POST", body: JSON.stringify({ ...form, special_fund_id: fundId }) }, token)).data,
    onSuccess: () => onCreated(),
    onError: (err) => setError(readError(err)),
  })

  return (
    <div className="modal-backdrop" role="presentation" onMouseDown={(event) => { if (event.target === event.currentTarget) onClose() }}>
      <section className="modal-card" role="dialog" aria-modal="true" aria-labelledby="create-subscription-title">
        <div className="modal-header">
          <div><span className="eyebrow">Investment management</span><h2 id="create-subscription-title">New fund subscription</h2></div>
          <button className="icon-button" onClick={onClose} aria-label="Close dialog"><X size={18} /></button>
        </div>
        <p className="modal-description">Record a portfolio's own cost-basis lot in this fund.</p>
        <label className="field-label">Portfolio<select value={form.portfolio_id} onChange={(event) => setForm({ ...form, portfolio_id: event.target.value })}><option value="">Select portfolio</option>{portfolios.map((item, index) => { const row = item as Record<string, unknown>; const id = String(row.id || ""); return <option key={id || index} value={id}>{displayValue(row.portfolio_code)} — {displayValue(row.name)}</option> })}</select></label>
        <label className="field-label">Subscription number<input value={form.subscription_number} onChange={(event) => setForm({ ...form, subscription_number: event.target.value })} placeholder="e.g. ABSA-F01" /></label>
        <label className="field-label">Amount subscribed (cost)<input value={form.amount_subscribed} onChange={(event) => setForm({ ...form, amount_subscribed: event.target.value })} placeholder="42000" /></label>
        <label className="field-label">Subscription date<input type="date" value={form.subscription_date} onChange={(event) => setForm({ ...form, subscription_date: event.target.value })} /></label>
        <label className="field-label">Maturity date<input type="date" value={form.maturity_date} onChange={(event) => setForm({ ...form, maturity_date: event.target.value })} placeholder="Leave blank for open-ended" /></label>
        <label className="field-label">Withholding tax %<input value={form.wht_rate_pct} onChange={(event) => setForm({ ...form, wht_rate_pct: event.target.value })} placeholder="0" /></label>
        <label className="field-label">Client share (%)<input value={form.client_share_percentage} onChange={(event) => setForm({ ...form, client_share_percentage: event.target.value })} placeholder="70" /></label>
        <label className="field-label">SIBK share (%)<input value={form.sibk_share_percentage} onChange={(event) => setForm({ ...form, sibk_share_percentage: event.target.value })} placeholder="30" /></label>
        {error && <p className="field-hint" style={{ color: "#c0392b" }}>{error}</p>}
        <div className="modal-footer">
          <button className="secondary-button" onClick={onClose}>Cancel</button>
          <button
            className="primary-button"
            disabled={mutation.isPending}
            onClick={() => {
              if (!form.portfolio_id || !form.subscription_number || !form.amount_subscribed || !form.subscription_date) { setError("Portfolio, subscription number, amount and subscription date are required."); return }
              const clientShare = Number(form.client_share_percentage)
              const sibkShare = Number(form.sibk_share_percentage)
              if (Number.isNaN(clientShare) || Number.isNaN(sibkShare) || clientShare + sibkShare !== 100) { setError("Client share and SIBK share must be numbers that sum to 100."); return }
              setError("")
              mutation.mutate()
            }}
          >
            {mutation.isPending ? <LoaderCircle className="spin" size={16} /> : null}
            Create subscription
          </button>
        </div>
      </section>
    </div>
  )
}
