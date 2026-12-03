import { defineStore } from 'pinia'
import { api } from '../api/client'
import { readCookie, writeCookie } from '../preferences'
import { useAuthStore } from './auth'

type SaveStatus = 'idle' | 'saving' | 'saved' | 'error'

// Remote writes are batched so typing in a field does not send a request per keystroke.
const FLUSH_DELAY_MS = 500
let timer: ReturnType<typeof setTimeout> | undefined
let pendingSet: Record<string, string> = {}
let pendingDelete = new Set<string>()

/**
 * Reader preferences.
 * - Anonymous readers: stored in a browser cookie only.
 * - Logged-in readers: also saved to their account (PostgreSQL), so they follow
 *   them across browsers. The cookie stays as a local copy.
 */
export const usePreferencesStore = defineStore('preferences', {
  state: () => ({
    // Only the values the reader changed; everything else uses the defaults.
    overrides: readCookie() as Record<string, string>,
    status: 'idle' as SaveStatus,
    error: '',
  }),
  actions: {
    /**
     * Called when a user is logged in. Merges cookie and account:
     * the account wins on conflicts, and values set while anonymous that the
     * account does not have yet are uploaded.
     */
    async sync() {
      const auth = useAuthStore()
      if (!auth.isLoggedIn) return
      try {
        const remote = await api.get<Record<string, string>>('/preferences')
        const local = this.overrides
        const missing = Object.fromEntries(Object.entries(local).filter(([k]) => !(k in remote)))
        if (Object.keys(missing).length > 0) await api.put('/preferences', { values: missing })
        this.overrides = { ...local, ...remote }
        writeCookie(this.overrides)
        this.status = 'saved'
        this.error = ''
      } catch (e) {
        this.fail(e)
      }
    },

    set(key: string, value: string) {
      this.overrides = { ...this.overrides, [key]: value }
      writeCookie(this.overrides)
      pendingSet[key] = value
      pendingDelete.delete(key)
      this.scheduleFlush()
    },

    reset(key: string) {
      const { [key]: _removed, ...rest } = this.overrides
      this.overrides = rest
      writeCookie(this.overrides)
      delete pendingSet[key]
      pendingDelete.add(key)
      this.scheduleFlush()
    },

    async resetAll() {
      this.overrides = {}
      writeCookie(this.overrides)
      clearTimeout(timer)
      pendingSet = {}
      pendingDelete = new Set()
      if (!useAuthStore().isLoggedIn) return
      this.status = 'saving'
      try {
        await api.delete('/preferences')
        this.status = 'saved'
        this.error = ''
      } catch (e) {
        this.fail(e)
      }
    },

    scheduleFlush() {
      if (!useAuthStore().isLoggedIn) {
        // Nothing to send: the cookie is the only copy.
        pendingSet = {}
        pendingDelete = new Set()
        return
      }
      this.status = 'saving'
      clearTimeout(timer)
      timer = setTimeout(() => void this.flush(), FLUSH_DELAY_MS)
    },

    async flush() {
      const toSet = pendingSet
      const toDelete = [...pendingDelete]
      pendingSet = {}
      pendingDelete = new Set()
      try {
        for (const key of toDelete) await api.delete(`/preferences/${encodeURIComponent(key)}`)
        if (Object.keys(toSet).length > 0) await api.put('/preferences', { values: toSet })
        this.status = 'saved'
        this.error = ''
      } catch (e) {
        this.fail(e)
      }
    },

    fail(e: unknown) {
      this.status = 'error'
      this.error = e instanceof Error ? e.message : 'Could not save preferences'
    },
  },
})
