// Reader preferences (node names, IPs, ...) live in a browser cookie only:
// nothing is stored on the server and no account is needed.
import type { TutorialVariable, VariableType } from './api/client'

export const PREFS_COOKIE = 'tutorial_prefs'
const MAX_AGE_SECONDS = 365 * 24 * 3600

// Value patterns per variable type. Keep in sync with
// backend/internal/tutorials/variables.go. They are strict on purpose: values
// are pasted into shell commands, so shell metacharacters are never accepted.
const octet = '(25[0-5]|2[0-4]\\d|1?\\d?\\d)'
const ipv4 = `(${octet}\\.){3}${octet}`
const patterns: Record<VariableType, RegExp> = {
  hostname: /^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$/,
  ip: new RegExp(`^${ipv4}$`),
  cidr: new RegExp(`^${ipv4}/(\\d|[12]\\d|3[0-2])$`),
  port: /^([1-9]\d{0,3}|[1-5]\d{4}|6[0-4]\d{3}|65[0-4]\d{2}|655[0-2]\d|6553[0-5])$/,
  username: /^[a-z_][a-z0-9_-]{0,31}$/,
  text: /^[A-Za-z0-9._:/@+=-]{1,64}$/,
}

export const typeHints: Record<VariableType, string> = {
  hostname: 'lowercase letters, digits and dashes (e.g. docker1)',
  ip: 'an IPv4 address (e.g. 192.168.100.3)',
  cidr: 'an IPv4 range (e.g. 192.168.100.0/24)',
  port: 'a port number between 1 and 65535',
  username: 'a Linux user name (lowercase letters, digits, _ and -)',
  text: 'letters, digits and . _ : / @ + = -',
}

export function isValid(type: VariableType, value: string): boolean {
  return patterns[type].test(value)
}

/** Read the stored overrides. Anything malformed is ignored. */
export function readCookie(): Record<string, string> {
  const entry = document.cookie.split('; ').find((c) => c.startsWith(PREFS_COOKIE + '='))
  if (!entry) return {}
  try {
    const parsed: unknown = JSON.parse(decodeURIComponent(entry.slice(PREFS_COOKIE.length + 1)))
    if (typeof parsed !== 'object' || parsed === null || Array.isArray(parsed)) return {}
    const out: Record<string, string> = {}
    for (const [k, v] of Object.entries(parsed)) if (typeof v === 'string') out[k] = v
    return out
  } catch {
    return {}
  }
}

export function writeCookie(values: Record<string, string>) {
  const secure = location.protocol === 'https:' ? '; Secure' : ''
  document.cookie =
    `${PREFS_COOKIE}=${encodeURIComponent(JSON.stringify(values))}` +
    `; Path=/; Max-Age=${MAX_AGE_SECONDS}; SameSite=Lax${secure}`
}

/** Final value of every variable: a valid stored override, otherwise the default. */
export function resolveValues(
  variables: TutorialVariable[],
  overrides: Record<string, string>,
): Record<string, string> {
  const out: Record<string, string> = {}
  for (const v of variables) {
    const o = overrides[v.key]
    out[v.key] = o !== undefined && isValid(v.type, o) ? o : v.default
  }
  return out
}
