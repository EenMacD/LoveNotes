import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { api } from '@/utils/api'

export const useAppStore = defineStore('app', () => {
  // State
  const loading = ref(false)
  const error = ref(null)
  const currentBarcode = ref(null)
  const currentDesign = ref(null)
  const isMinted = ref(false)
  const previewDataUrl = ref(null)
  const previewDataInline = ref(null)

  // Getters
  const isLoading = computed(() => loading.value)
  const hasError = computed(() => !!error.value)
  const isDesignMode = computed(() => currentBarcode.value && !isMinted.value)

  // Actions
  const setLoading = (value) => {
    loading.value = value
  }

  const setError = (message) => {
    error.value = message
    setTimeout(() => {
      error.value = null
    }, 5000)
  }

  const clearError = () => {
    error.value = null
  }

  const setBarcodeContext = (barcode) => {
    currentBarcode.value = barcode
  }

  const setDesign = (design) => {
    currentDesign.value = design
  }

  const setMinted = (value) => {
    isMinted.value = value
  }

  const reset = () => {
    currentBarcode.value = null
    currentDesign.value = null
    isMinted.value = false
    error.value = null
    loading.value = false
    previewDataUrl.value = null
    previewDataInline.value = null
    try { sessionStorage.removeItem('preview_inline') } catch {}
  }

  const setPreviewDataUrl = (dataUrl) => {
    try {
      const prev = previewDataUrl.value
      if (prev && typeof prev === 'string' && prev.startsWith('blob:')) {
        URL.revokeObjectURL(prev)
      }
    } catch {}
    previewDataUrl.value = dataUrl || null
  }

  const clearPreviewDataUrl = () => {
    try {
      const prev = previewDataUrl.value
      if (prev && typeof prev === 'string' && prev.startsWith('blob:')) {
        URL.revokeObjectURL(prev)
      }
    } catch {}
    previewDataUrl.value = null
  }

  const setPreviewInlineDataUrl = (dataUrl) => {
    // Store a data:image/... base64 URL for backend mint upload
    previewDataInline.value = typeof dataUrl === 'string' && dataUrl.startsWith('data:image')
      ? dataUrl
      : null
    // Persist across reloads for a smoother preview flow
    try {
      if (previewDataInline.value) sessionStorage.setItem('preview_inline', previewDataInline.value)
      else sessionStorage.removeItem('preview_inline')
    } catch {}
  }

  return {
    // State
    loading,
    error,
    currentBarcode,
    currentDesign,
    isMinted,
    previewDataUrl,
    previewDataInline,
    // Getters
    isLoading,
    hasError,
    isDesignMode,
    // Actions
    setLoading,
    setError,
    clearError,
    setBarcodeContext,
    setDesign,
    setMinted,
    setPreviewDataUrl,
    clearPreviewDataUrl,
    setPreviewInlineDataUrl,
    reset
  }
})

export const useDesignStore = defineStore('design', () => {
  // State
  const canvas = ref(null)
  const designData = ref({
    id: null,
    barcode: null,
    elements: [],
    background: {
      type: 'color',
      value: '#ffffff'
    },
    dimensions: {
      width: 400,
      height: 600
    },
    metadata: {
      created: null,
      updated: null,
      minted: false
    }
  })
  const activeElement = ref(null)
  const history = ref([])
  const historyIndex = ref(-1)

  // Getters
  const canUndo = computed(() => historyIndex.value > 0)
  const canRedo = computed(() => historyIndex.value < history.value.length - 1)
  const hasElements = computed(() => Array.isArray(designData.value.elements) && designData.value.elements.length > 0)

  // Actions
  const setCanvas = (canvasInstance) => {
    canvas.value = canvasInstance
  }

  const updateDesign = (updates) => {
    designData.value = { ...designData.value, ...updates }
    saveToHistory()
  }

  const addElement = (element) => {
    designData.value.elements.push({
      id: Date.now().toString(),
      ...element,
      position: { x: 50, y: 50 },
      ...element
    })
    saveToHistory()
  }

  const updateElement = (id, updates) => {
    const index = designData.value.elements.findIndex(el => el.id === id)
    if (index !== -1) {
      designData.value.elements[index] = { 
        ...designData.value.elements[index], 
        ...updates 
      }
      saveToHistory()
    }
  }

  const removeElement = (id) => {
    designData.value.elements = designData.value.elements.filter(el => el.id !== id)
    if (activeElement.value?.id === id) {
      activeElement.value = null
    }
    saveToHistory()
  }

  const setActiveElement = (element) => {
    activeElement.value = element
  }

  const saveToHistory = () => {
    const snapshot = JSON.parse(JSON.stringify(designData.value))
    history.value = history.value.slice(0, historyIndex.value + 1)
    history.value.push(snapshot)
    historyIndex.value = history.value.length - 1
  }

  const undo = () => {
    if (canUndo.value) {
      historyIndex.value--
      designData.value = JSON.parse(JSON.stringify(history.value[historyIndex.value]))
    }
  }

  const redo = () => {
    if (canRedo.value) {
      historyIndex.value++
      designData.value = JSON.parse(JSON.stringify(history.value[historyIndex.value]))
    }
  }

  const loadDesign = (design) => {
    // Normalize incoming design to avoid null/undefined pitfalls
    designData.value = {
      ...design,
      elements: Array.isArray(design?.elements) ? design.elements : [],
      background: design?.background ?? { type: 'color', value: '#ffffff' },
      dimensions: design?.dimensions ?? { width: 400, height: 600 },
      metadata: design?.metadata ?? { created: null, updated: null, minted: false }
    }
    history.value = [JSON.parse(JSON.stringify(design))]
    historyIndex.value = 0
    activeElement.value = null
  }

  const exportDesign = () => {
    return JSON.parse(JSON.stringify(designData.value))
  }

  const reset = () => {
    designData.value = {
      id: null,
      barcode: null,
      elements: [],
      background: {
        type: 'color',
        value: '#ffffff'
      },
      dimensions: {
        width: 400,
        height: 600
      },
      metadata: {
        created: null,
        updated: null,
        minted: false
      }
    }
    activeElement.value = null
    history.value = []
    historyIndex.value = -1
    canvas.value = null
  }

  return {
    // State
    canvas,
    designData,
    activeElement,
    history,
    historyIndex,
    // Getters
    canUndo,
    canRedo,
    hasElements,
    // Actions
    setCanvas,
    updateDesign,
    addElement,
    updateElement,
    removeElement,
    setActiveElement,
    saveToHistory,
    undo,
    redo,
    loadDesign,
    exportDesign,
    reset
  }
})
