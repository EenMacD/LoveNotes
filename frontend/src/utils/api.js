import axios from 'axios'

// Prefer Vite proxy in development so mobile devices on LAN work without IPs.
// In production builds, use VITE_API_BASE_URL or fall back to current host on :8082.
const isDev = import.meta.env.DEV
const API_ORIGIN = isDev
  ? ''
  : (import.meta.env.VITE_API_BASE_URL || (typeof window !== 'undefined'
      ? window.location.origin.replace(/:\\d+$/, ':8082')
      : 'http://localhost:8082'))

const baseURL = isDev ? '/api' : `${API_ORIGIN}/api`

// Create axios instance
const api = axios.create({
  baseURL,
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json'
  }
})

// Request interceptor
api.interceptors.request.use(
  (config) => {
    // Add auth token if available
    const token = localStorage.getItem('auth_token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

// Response interceptor
api.interceptors.response.use(
  (response) => {
    return response.data
  },
  (error) => {
    const message =
      error.response?.data?.message ||
      error.response?.data?.error ||
      error.message ||
      'An error occurred'
    return Promise.reject(new Error(message))
  }
)

// API methods
export const barcodeAPI = {
  validate: (code) => api.get(`/barcode/validate/${code}`),
  markUsed: (code) => api.post(`/barcode/mark-used/${code}`)
}

export const designAPI = {
  create: (barcodeId) => api.post('/design', { barcode_id: barcodeId }),
  get: (id) => api.get(`/design/${id}`),
  update: (id, data) => api.put(`/design/${id}`, data),
  delete: (id) => api.delete(`/design/${id}`)
}

export const mediaAPI = {
  upload: (file, onProgress) => {
    const formData = new FormData()
    formData.append('file', file)
    
    return api.post('/media/upload', formData, {
      headers: {
        'Content-Type': 'multipart/form-data'
      },
      onUploadProgress: (progressEvent) => {
        if (onProgress) {
          const progress = Math.round(
            (progressEvent.loaded * 100) / progressEvent.total
          )
          onProgress(progress)
        }
      }
    })
  },
  get: (id) => api.get(`/media/${id}`),
  delete: (id) => api.delete(`/media/${id}`)
}

export const mintAPI = {
  mint: (designId) => api.post(`/mint/${designId}`),
  getPreview: (designId) => api.get(`/mint/preview/${designId}`)
}

export const cardAPI = {
  get: (barcode) => api.get(`/card/${barcode}`),
  download: (barcode) => api.post(`/card/${barcode}/download`),
  checkDownloadStatus: (barcode) => api.get(`/card/${barcode}/download-status`)
}

export { api }


