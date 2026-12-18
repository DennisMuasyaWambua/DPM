'use client'

import { useMemo, useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { ChevronDown, ChevronRight, LoaderCircle, Plus, RefreshCw, TrendingUp, X } from "lucide-react"
import { apiRequest, displayValue, getField, unwrapCollection } from "@/lib/api/client"
import { EmptyState, ErrorState, KpiCard, formatAmount, getId, readError, todayISODate, toNumber } from "./report-helpers"

export function SukukPage({ apiUrl, token }: { apiUrl: string; token: string | null }) {
  const queryClient = useQueryClient()
  const [portfolioFilter, setPortfolioFilter] = useState("")
  const [custodianFilter, setCustodianFilter] = useState("")
  const [statusFilter, setStatusFilter] = useState("")
  const [currencyFilter, setCurrencyFilter] = useState("")
  const [expandedId, setExpandedId] = useState<string | null>(null)
  const [showCreate, setShowCreate] = useState(false)
  const [createError, setCreateError] = useState("")
  const [accruingId, setAccruingId] = useState<string | null>(null)
  const [accrueResult, setAccrueResult] = useState<Record<string, unknown> | null>(null)

  const sukuksQuery = useQuery({
    queryKey: ["sukuks", apiUrl, token],
    queryFn: async () => (await apiRequest(apiUrl, "/api/getsukuks", {}, token)).data,
    enabled: !!token,
    retry: false,
  })
  const sukuks = unwrapCollection(sukuksQuery.data)

  const portfolioOptions = useMemo(() => {
    const set = new Map<string, string>()
    sukuks.forEach((item) => {
      const id = String(getField(item, "portfolio_id") || "")
      if (id) set.set(id, String(getField(item, "portfolio.portfolio_code") || "") || id)
    })
    return Array.from(set.entries()).sort((a, b) => a[1].localeCompare(b[1]))
  }, [sukuks])
  const custodianOptions = useMemo(() => {
    const set = new Set<string>()
    sukuks.forEach((item) => { const name = String(getField(item, "bank.name") || "").trim(); if (name) set.add(name) })
    return Array.from(set).sort()
  }, [sukuks])
  const currencyOptions = useMemo(() => {
    const set = new Set<string>()
    sukuks.forEach((item) => { const c = String(getField(item, "currency") || "").trim(); if (c) set.add(c) })
    return Array.from(set).sort()
  }, [sukuks])
  const statusOptions = useMemo(() => {
    const set = new Set<string>()
    sukuks.forEach((item) => { const s = String(getField(item, "status") || "").trim(); if (s) set.add(s) })
    return Array.from(set).sort()
  }, [sukuks])

  const filtered = useMemo(() => {
    return sukuks.filter((item) => {
      if (portfolioFilter && String(getField(item, "portfolio_id") || "") !== portfolioFilter) return false
      if (custodianFilter && String(getField(item, "bank.name") || "") !== custodianFilter) return false
      if (statusFilter && String(getField(item, "status") || "") !== statusFilter) return false
      if (currencyFilter && String(getField(item, "currency") || "") !== currencyFilter) return false
      return true
    })
  }, [sukuks, portfolioFilter, custodianFilter, statusFilter, currencyFilter])

  const totalCleanCost = filtered.reduce((sum: number, item) => sum + toNumber(getField(item, "clean_cost")), 0)
  const totalFaceValue = filtered.reduce((sum: number, item) => sum + toNumber(getField(item, "face_value")), 0)

  const scheduleQuery = useQuery({
    queryKey: ["sukuk-schedule", apiUrl, token, expandedId],
    queryFn: async () => (await apiRequest(apiUrl, `/api/sukuks/${encodeURIComponent(expandedId!)}/schedule`, {}, token)).data,
    enabled: !!token && !!expandedId,
    retry: false,
  })
  const scheduleRows = ((scheduleQuery.data as Record<string, unknown> | undefined)?.schedule as Record<string, unknown>[] | null | undefined) || []

  const accrueMutation = useMutation({
    mutationFn: async (sukukId: string) => {
      const body = JSON.stringify({ accrual_date: todayISODate().split("-").reverse().join("-") })
      return (await apiRequest(apiUrl, `/api/sukuks/${encodeURIComponent(sukukId)}/accrue`, { method: "POST", body }, token)).data
    },
    onSuccess: (result) => {
      setAccrueResult(result as Record<string, unknown>)
      void queryClient.invalidateQueries({ queryKey: ["sukuk-schedule"] })
      void queryClient.invalidateQueries({ queryKey: ["sukuks"] })
    },
  })

  function toggleExpanded(id: string) {
    setExpandedId((current) => (current === id ? null : id))
    setAccrueResult(null)
  }

  return (
    <section>
      <div className="page-heading">
        <div>
          <div className="eyebrow">INVESTMENT MANAGEMENT</div>
          <h1>Sukuk holdings</h1>
          <p>Track Sukuk coupon accrual, premium/discount amortisation, and custody fees.</p>
        </div>
        <div className="heading-actions">
          <button className="primary-button" disabled={!token} onClick={() => { setShowCreate(true); setCreateError("") }}>
            <Plus size={16} />
            New Sukuk
          </button>
          <button className="secondary-button" disabled={!token} onClick={() => { if (token) void sukuksQuery.refetch() }}>
            <RefreshCw size={14} />
            Refresh
          </button>
        </div>
      </div>

      <div className="metrics-grid" style={{ marginBottom: 14 }}>
        <KpiCard label="Holdings (filtered)" value={String(filtered.length)} icon={<TrendingUp size={17} />} />
        <KpiCard label="Total face value" value={formatAmount(totalFaceValue)} />
        <KpiCard label="Total clean cost (carrying basis)" value={formatAmount(totalCleanCost)} />
      </div>

      <div className="filter-bar" style={{ marginBottom: 14 }}>
        <select className="filter-select" value={portfolioFilter} onChange={(event) => setPortfolioFilter(event.target.value)}>
          <option value="">All portfolios</option>
          {portfolioOptions.map(([id, code]) => <option key={id} value={id}>{code}</option>)}
        </select>
        <select className="filter-select" value={custodianFilter} onChange={(event) => setCustodianFilter(event.target.value)}>
          <option value="">All custodians</option>
          {custodianOptions.map((name) => <option key={name} value={name}>{name}</option>)}
        </select>
        <select className="filter-select" value={statusFilter} onChange={(event) => setStatusFilter(event.target.value)}>
          <option value="">All statuses</option>
          {statusOptions.map((s) => <option key={s} value={s}>{s}</option>)}
        </select>
        <select className="filter-select" value={currencyFilter} onChange={(event) => setCurrencyFilter(event.target.value)}>
          <option value="">All currencies</option>
          {currencyOptions.map((c) => <option key={c} value={c}>{c}</option>)}
        </select>
      </div>

      <section className="data-panel">
        <div className="panel-toolbar">
          <div className="panel-title">
            <strong>Sukuk register</strong>
            <span>{sukuksQuery.isLoading ? "Loading records" : `${filtered.length} of ${sukuks.length} holdings`}</span>
          </div>
        </div>

        {sukuksQuery.isLoading ? (
          <div className="detail-loading"><LoaderCircle className="spin" size={18} />Loading…</div>
        ) : sukuksQuery.error ? (
          <ErrorState message={readError(sukuksQuery.error)} onRetry={() => sukuksQuery.refetch()} apiUrl={apiUrl} />
        ) : filtered.length ? (
          <div className="sukuk-list">
            {filtered.map((item) => {
              const id = getId(item)
              const isExpanded = expandedId === id
              return (
                <div key={id}>
                  <div className="sukuk-row" onClick={() => toggleExpanded(id)}>
                    <span className="expand-icon">{isExpanded ? <ChevronDown size={18} /> : <ChevronRight size={18} />}</span>
                    <div className="sukuk-info">
                      <strong>{displayValue(getField(item, "sukuk_number"))}</strong>
                      <span>{displayValue(getField(item, "issuer"))} · {displayValue(getField(item, "bank.name"))} · {displayValue(getField(item, "portfolio.portfolio_code"))}</span>
                    </div>
                    <div className="sukuk-metric">
                      <span className="metric-label">Face value</span>
                      <strong>{formatAmount(getField(item, "face_value"))} {displayValue(getField(item, "currency"))}</strong>
                    </div>
                    <div className="sukuk-metric">
                      <span className="metric-label">Clean cost</span>
                      <strong>{formatAmount(getField(item, "clean_cost"))}</strong>
                    </div>
                    <div className="sukuk-metric">
                      <span className="metric-label">Coupon rate</span>
                      <strong>{(toNumber(getField(item, "coupon_rate")) * 100).toFixed(3)}%</strong>
                    </div>
                    <div className="sukuk-metric sukuk-metric-status">
                      <span className="metric-label">Status</span>
                      <span className={`status-chip ${String(getField(item, "status")).toUpperCase() === "ACTIVE" ? "status-active" : ""}`}>{displayValue(getField(item, "status"))}</span>
                    </div>
                    <div className="sukuk-action" onClick={(event) => event.stopPropagation()}>
                      <button
                        className="secondary-button compact"
                        disabled={accrueMutation.isPending && accruingId === id}
                        onClick={() => { setAccruingId(id); accrueMutation.mutate(id) }}
                      >
                        {accrueMutation.isPending && accruingId === id ? <LoaderCircle className="spin" size={13} /> : <RefreshCw size={13} />}
                        Run accrual
                      </button>
                    </div>
                  </div>

                  {isExpanded && (
                    <div className="sukuk-schedule" onClick={(event) => event.stopPropagation()}>
                      {accrueResult && accruingId === id && (
                        <div className="output-notice" style={{ marginBottom: 12 }}>
                          <div><strong>{String(accrueResult.message || "Accrual run complete")}</strong></div>
                          <span>{String(accrueResult.created ?? 0)} month(s) posted</span>
                        </div>
                      )}
                      {scheduleQuery.isLoading ? (
                        <div style={{ padding: 16, textAlign: "center" }}><LoaderCircle className="spin" size={18} /> Loading schedule…</div>
                      ) : scheduleQuery.error ? (
                        <ErrorState message={readError(scheduleQuery.error)} onRetry={() => scheduleQuery.refetch()} apiUrl={apiUrl} />
                      ) : scheduleRows.length ? (
                        <div className="schedule-table-scroll">
                          <table className="schedule-table">
                            <thead>
                              <tr>
                                <th>Period</th>
                                <th className="num-col">Coupon days</th>
                                <th className="num-col">Coupon earned</th>
                                <th className="num-col">Premium amortised</th>
                                <th className="num-col">Gross profit</th>
                                <th className="num-col">WHT</th>
                                <th className="num-col">Custody fee</th>
                                <th className="num-col">Net of WHT</th>
                                <th className="num-col">Carrying value</th>
                                <th>Status</th>
                              </tr>
                            </thead>
                            <tbody>
                              {scheduleRows.map((row, idx) => (
                                <tr key={idx}>
                                  <td>{displayValue(row.label)}</td>
                                  <td className="num-col">{String(row.coupon_day_count ?? "")}</td>
                                  <td className="num-col">{formatAmount(row.coupon_earned)}</td>
                                  <td className="num-col">{formatAmount(row.premium_amortised)}</td>
                                  <td className="num-col">{formatAmount(row.gross_profit)}</td>
                                  <td className="num-col">{formatAmount(row.wht_amount)}</td>
                                  <td className="num-col">{formatAmount(row.custody_fee_total)}</td>
                                  <td className="num-col">{formatAmount(row.net_of_wht_profit)}</td>
                                  <td className="num-col">{formatAmount(row.closing_carrying_value)}</td>
                                  <td><span className={`status-chip ${row.posted ? "status-active" : ""}`}>{row.posted ? "POSTED" : "PROJECTED"}</span></td>
                                </tr>
                              ))}
                            </tbody>
                          </table>
                        </div>
                      ) : (
                        <EmptyState title="No schedule available" description="This holding has no projected months yet." />
                      )}
                    </div>
                  )}
                </div>
              )
            })}
          </div>
        ) : (
          <EmptyState title="No Sukuk holdings" description={sukuks.length ? "No holdings match your filters." : "No Sukuk holdings have been booked yet."} />
        )}
      </section>

      {showCreate && (
        <CreateSukukDialog
          apiUrl={apiUrl}
          token={token}
          error={createError}
          setError={setCreateError}
          onClose={() => setShowCreate(false)}
          onCreated={() => { setShowCreate(false); void queryClient.invalidateQueries({ queryKey: ["sukuks"] }) }}
        />
      )}

      <style jsx>{`
        .sukuk-list > div { border-bottom: 1px solid #edf0f2; }
        .sukuk-list > div:last-child { border-bottom: none; }
        .sukuk-row { display: grid; grid-template-columns: 22px minmax(160px, 1.6fr) repeat(3, minmax(100px, 1fr)) 130px auto; align-items: center; gap: 18px; padding: 14px 18px; cursor: pointer; transition: background-color 0.12s ease; }
        .sukuk-row:hover { background: #fafbfb; }
        .expand-icon { color: #8b969d; display: flex; }
        .sukuk-info { display: flex; flex-direction: column; gap: 3px; }
        .sukuk-info strong { font-size: 12px; color: #172c3d; }
        .sukuk-info span { font-size: 10px; color: #8b969d; }
        .sukuk-metric { display: flex; flex-direction: column; gap: 2px; }
        .metric-label { font-size: 9px; text-transform: uppercase; letter-spacing: 0.04em; color: #99a4aa; }
        .sukuk-metric strong { font-size: 11.5px; color: #293c49; }
        .sukuk-metric-status { align-items: flex-start; }
        .sukuk-schedule { padding: 14px 18px 18px; background: #fbfcfc; border-top: 1px solid #edf0f2; }
        .schedule-table-scroll { overflow-x: auto; }
        .schedule-table { width: 100%; border-collapse: collapse; font-size: 10.5px; white-space: nowrap; }
        .schedule-table th { text-align: left; padding: 6px 10px; color: #8b969d; font-weight: 650; font-size: 9px; text-transform: uppercase; border-bottom: 1px solid #e4e9ec; }
        .schedule-table td { padding: 6px 10px; border-bottom: 1px solid #f1f3f4; color: #293c49; }
        .num-col { text-align: right; }
      `}</style>
    </section>
  )
}

function CreateSukukDialog({
  apiUrl,
  token,
  error,
  setError,
  onClose,
  onCreated,
}: {
  apiUrl: string
  token: string | null
  error: string
  setError: (value: string) => void
  onClose: () => void
  onCreated: () => void
}) {
  const [form, setForm] = useState({
    portfolio_id: "",
    bank_id: "",
    sukuk_number: "",
    issuer: "",
    isin: "",
    currency: "USD",
    face_value: "",
    clean_price_pct: "100",
    accrued_profit_bought: "0",
    coupon_rate: "",
    coupon_frequency: "SEMI_ANNUAL",
    day_count_basis: "30_360",
    settlement_date: "",
    maturity_date: "",
    wht_rate_pct: "0",
    client_share_percentage: "70",
    sibk_share_percentage: "30",
  })
  const portfoliosQuery = useQuery({ queryKey: ["portfolios-for-sukuk", apiUrl, token], queryFn: async () => (await apiRequest(apiUrl, "/api/getportfolios", {}, token)).data, enabled: !!token, retry: false })
  const banksQuery = useQuery({ queryKey: ["banks-for-sukuk", apiUrl, token], queryFn: async () => (await apiRequest(apiUrl, "/api/getbanks", {}, token)).data, enabled: !!token, retry: false })
  const portfolios = unwrapCollection(portfoliosQuery.data)
  const banks = unwrapCollection(banksQuery.data)

  const createMutation = useMutation({
    mutationFn: async () => (await apiRequest(apiUrl, "/api/createsukuk", { method: "POST", body: JSON.stringify(form) }, token)).data,
    onSuccess: () => onCreated(),
    onError: (err) => setError(readError(err)),
  })

  function submit() {
    if (!form.portfolio_id || !form.bank_id || !form.sukuk_number || !form.issuer || !form.face_value || !form.coupon_rate || !form.settlement_date || !form.maturity_date) {
      setError("Portfolio, custodian, Sukuk number, issuer, face value, coupon rate, settlement date and maturity date are required.")
      return
    }
    const clientShare = Number(form.client_share_percentage)
    const sibkShare = Number(form.sibk_share_percentage)
    if (Number.isNaN(clientShare) || Number.isNaN(sibkShare) || clientShare + sibkShare !== 100) {
      setError("Client share and SIBK share must be numbers that sum to 100.")
      return
    }
    setError("")
    createMutation.mutate()
  }

  return (
    <div className="modal-backdrop" role="presentation" onMouseDown={(event) => { if (event.target === event.currentTarget) onClose() }}>
      <section className="modal-card" role="dialog" aria-modal="true" aria-labelledby="create-sukuk-title">
        <div className="modal-header">
          <div><span className="eyebrow">Investment management</span><h2 id="create-sukuk-title">New Sukuk holding</h2></div>
          <button className="icon-button" onClick={onClose} aria-label="Close dialog"><X size={18} /></button>
        </div>
        <p className="modal-description">Book a new Sukuk holding. Issuer and ISIN are free text — any issuer from any country.</p>
        <label className="field-label">Portfolio<select value={form.portfolio_id} onChange={(event) => setForm({ ...form, portfolio_id: event.target.value })}><option value="">Select portfolio</option>{portfolios.map((item, index) => { const row = item as Record<string, unknown>; const id = String(row.id || ""); return <option key={id || index} value={id}>{displayValue(row.portfolio_code)} — {displayValue(row.name)}</option> })}</select></label>
        <label className="field-label">Custodian bank<select value={form.bank_id} onChange={(event) => setForm({ ...form, bank_id: event.target.value })}><option value="">Select bank</option>{banks.map((item, index) => { const row = item as Record<string, unknown>; const id = String(row.id || ""); return <option key={id || index} value={id}>{displayValue(row.name)}</option> })}</select></label>
        <label className="field-label">Sukuk number<input value={form.sukuk_number} onChange={(event) => setForm({ ...form, sukuk_number: event.target.value })} placeholder="e.g. SKK-001" /></label>
        <label className="field-label">Issuer<input value={form.issuer} onChange={(event) => setForm({ ...form, issuer: event.target.value })} placeholder="e.g. Republic of Turkiye" /></label>
        <label className="field-label">ISIN<input value={form.isin} onChange={(event) => setForm({ ...form, isin: event.target.value })} placeholder="Optional" /></label>
        <label className="field-label">Currency<input value={form.currency} onChange={(event) => setForm({ ...form, currency: event.target.value })} placeholder="USD" /></label>
        <label className="field-label">Face value<input value={form.face_value} onChange={(event) => setForm({ ...form, face_value: event.target.value })} placeholder="500000" /></label>
        <label className="field-label">Clean price (% of face)<input value={form.clean_price_pct} onChange={(event) => setForm({ ...form, clean_price_pct: event.target.value })} placeholder="101.85" /></label>
        <label className="field-label">Accrued profit bought at settlement<input value={form.accrued_profit_bought} onChange={(event) => setForm({ ...form, accrued_profit_bought: event.target.value })} placeholder="0" /></label>
        <label className="field-label">Coupon rate % p.a.<input value={form.coupon_rate} onChange={(event) => setForm({ ...form, coupon_rate: event.target.value })} placeholder="6.375" /></label>
        <label className="field-label">Coupon frequency<select value={form.coupon_frequency} onChange={(event) => setForm({ ...form, coupon_frequency: event.target.value })}><option value="SEMI_ANNUAL">Semi-annual</option><option value="ANNUAL">Annual</option><option value="QUARTERLY">Quarterly</option></select></label>
        <label className="field-label">Settlement date<input type="date" value={form.settlement_date} onChange={(event) => setForm({ ...form, settlement_date: event.target.value })} /></label>
        <label className="field-label">Maturity date<input type="date" value={form.maturity_date} onChange={(event) => setForm({ ...form, maturity_date: event.target.value })} /></label>
        <label className="field-label">Withholding tax %<input value={form.wht_rate_pct} onChange={(event) => setForm({ ...form, wht_rate_pct: event.target.value })} placeholder="0" /></label>
        <label className="field-label">Client share (%)<input value={form.client_share_percentage} onChange={(event) => setForm({ ...form, client_share_percentage: event.target.value })} placeholder="70" /></label>
        <label className="field-label">SIBK share (%)<input value={form.sibk_share_percentage} onChange={(event) => setForm({ ...form, sibk_share_percentage: event.target.value })} placeholder="30" /></label>
        {error && <p className="field-hint" style={{ color: "#c0392b" }}>{error}</p>}
        <div className="modal-footer">
          <button className="secondary-button" onClick={onClose}>Cancel</button>
          <button className="primary-button" disabled={createMutation.isPending} onClick={submit}>
            {createMutation.isPending ? <LoaderCircle className="spin" size={16} /> : null}
            {createMutation.isPending ? "Submitting" : "Book Sukuk"}
          </button>
        </div>
      </section>
    </div>
  )
}
