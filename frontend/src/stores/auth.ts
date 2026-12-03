import { defineStore } from 'pinia'
import { api, setUnauthorizedHandler, type User } from '../api/client'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    user: null as User | null,
    // True once we asked the backend whether a session cookie is valid.
    ready: false,
  }),
  getters: {
    isLoggedIn: (s) => s.user !== null,
  },
  actions: {
    /** Restore the session from the cookie (called once at startup). */
    async init() {
      setUnauthorizedHandler(() => {
        this.user = null
      })
      try {
        this.user = await api.get<User>('/auth/me')
      } catch {
        this.user = null
      } finally {
        this.ready = true
      }
    },
    async login(email: string, password: string) {
      this.user = await api.post<User>('/auth/login', { email, password })
    },
    async register(email: string, password: string) {
      this.user = await api.post<User>('/auth/register', { email, password })
    },
    async logout() {
      await api.post('/auth/logout')
      this.user = null
    },
  },
})
