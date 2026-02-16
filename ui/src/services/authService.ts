import { api } from './client'
import { toast } from 'sonner'

export const authService = {
  login: async (credentials: any) => {
    try {
      const res = await api.post('/blue_admin/login', credentials)
      if (res && res.data) {
        localStorage.setItem('isAuthenticated', 'true')
        localStorage.setItem('app-token', res.data.access_token)
        localStorage.setItem('refresh-token', res.data.refresh_token)
        localStorage.setItem('user', JSON.stringify(res.data.user || {}))
        return { success: true }
      }
      throw new Error('Invalid login response')
    } catch (err: any) {
      toast.error(err.message || 'Login failed')
      throw err
    }
  },
  logout: () => {
    localStorage.removeItem('isAuthenticated')
    localStorage.removeItem('app-token')
    localStorage.removeItem('refresh-token')
    localStorage.removeItem('user')
    return { success: true }
  },
  getToken: () => localStorage.getItem('app-token'),
  getCurrentUser: () => {
    const u = localStorage.getItem('user')
    return u ? JSON.parse(u) : null
  }
}

export default authService
