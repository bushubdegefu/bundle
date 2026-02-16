import { toast } from 'sonner'

const API_BASE_URL = '/api/v1'

const defaultHeaders: Record<string,string> = {
  'Content-Type': 'application/json'
}

const getAuthHeaders = () => {
  const token = localStorage.getItem('app-token')
  return token ? { 'X-APP-TOKEN': token } : {}
}

const apiRequest = async (endpoint: string, options: RequestInit = {}) => {
  try {
    const url = `${API_BASE_URL}${endpoint}`
    const headers = { ...defaultHeaders, ...getAuthHeaders(), ...options.headers }
    const res = await fetch(url, { ...options, headers })
    const ct = res.headers.get('content-type')
    const isJson = ct && ct.includes('application/json')
    const data = isJson ? await res.json() : await res.text()
    if (!res.ok) {
      if (res.status === 401) {
        localStorage.removeItem('isAuthenticated')
        window.location.href = '/login'
        throw new Error('Session expired')
      }
      throw new Error(isJson ? (data?.details || data?.message || 'API error') : 'API error')
    }
    return data
  } catch (err: any) {
    console.error('API Error', err)
    toast.error(err.message || 'Server error')
    throw err
  }
}

export const api = {
  get: (endpoint: string, params: Record<string, any> = {}) => {
    const query = new URLSearchParams()
    Object.entries(params).forEach(([k,v])=>{ if (v!==undefined && v!==null) query.append(k, String(v)) })
    const url = query.toString() ? `${endpoint}?${query.toString()}` : endpoint
    return apiRequest(url, { method: 'GET' })
  },
  post: (endpoint: string, body?: any) => apiRequest(endpoint, { method: 'POST', body: JSON.stringify(body) }),
  patch: (endpoint: string, body?: any) => apiRequest(endpoint, { method: 'PATCH', body: JSON.stringify(body) }),
  delete: (endpoint: string) => apiRequest(endpoint, { method: 'DELETE' })
}

export default api
