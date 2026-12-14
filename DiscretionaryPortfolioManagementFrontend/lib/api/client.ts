export const DEFAULT_API_BASE_URL = process.env.NEXT_PUBLIC_API_BASE_URL || "http://localhost:8000"

export type ApiResult<T = unknown> = {
  data: T
  status: number
}

export class ApiError extends Error {
  status: number
  payload: unknown

  constructor(message: string, status: number, payload: unknown) {
    super(message)
    this.name = "ApiError"
    this.status = status
    this.payload = payload
  }
}

export function normalizeBaseUrl(value: string) {
  return value.trim().replace(/\/+$/, "")
}

export async function apiRequest<T = unknown>(
  baseUrl: string,
  path: string,
  options: RequestInit = {},
  token?: string | null,
): Promise<ApiResult<T>> {
  const headers = new Headers(options.headers)
  if (token) headers.set("Authorization", `Bearer ${token}`)
  if (options.body && !(options.body instanceof FormData) && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json")
  }

  let response: Response
  try {
    response = await fetch(`${normalizeBaseUrl(baseUrl)}${path.startsWith("/") ? path : `/${path}`}`, {
      ...options,
      headers,
      cache: "no-store",
    })
  } catch {
    throw new ApiError("Could not reach the API. Check the API URL and that the backend is running.", 0, null)
  }

  const contentType = response.headers.get("content-type") || ""
  const payload = contentType.includes("json") ? await response.json().catch(() => null) : await response.text().catch(() => "")
  if (!response.ok) {
    const message = typeof payload === "object" && payload !== null
      ? String((payload as Record<string, unknown>).error || (payload as Record<string, unknown>).message || response.statusText)
      : String(payload || response.statusText)
    throw new ApiError(message, response.status, payload)
  }
  return { data: payload as T, status: response.status }
}

export function unwrapCollection(value: unknown): unknown[] {
  if (Array.isArray(value)) return value
  if (!value || typeof value !== "object") return []
  const record = value as Record<string, unknown>
  for (const key of ["data", "items", "results", "clients", "portfolios", "banks", "fixed_deposits", "accruals", "journal_entries", "journal_lines", "accounts", "chart_of_accounts", "charges"]) {
    if (Array.isArray(record[key])) return record[key] as unknown[]
  }
  const nested = Object.values(record).find(Array.isArray)
  return (nested as unknown[] | undefined) || []
}

export function getField(row: unknown, path: string): unknown {
  if (!row || typeof row !== "object") return undefined
  let current: unknown = row
  for (const segment of path.split(".")) {
    if (!current || typeof current !== "object") return undefined
    current = (current as Record<string, unknown>)[segment]
  }
  return current
}

export function displayValue(value: unknown): string {
  if (value === null || value === undefined || value === "") return "—"
  if (typeof value === "boolean") return value ? "Yes" : "No"
  if (typeof value === "object") return JSON.stringify(value)
  return String(value)
}
