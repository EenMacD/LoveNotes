<template>
  <div class="story-container">
    <!-- Story Canvas Wrapper -->
    <div class="story-canvas-wrapper">
      <div class="story-canvas" :style="designBackgroundStyle" ref="canvasContainer">
        <canvas
          ref="canvasElement"
          :width="designStore.designData.dimensions.width"
          :height="designStore.designData.dimensions.height"
          class="block w-full h-full"
          @touchstart="handleCanvasTouch"
          @touchmove="handleCanvasTouch"
          @touchend="handleCanvasTouch"
        ></canvas>
        
        <!-- Canvas overlay for gestures -->
        <div class="story-canvas-overlay"></div>
        

        <!-- Fabric renders a delete control on selection; no DOM overlay needed -->
      </div>
    </div>

    <!-- Top Bar -->
    <div class="story-top-bar">
      <div class="flex items-center justify-between">
        <button @click="handleBack" class="story-tool-button">
          <ArrowLeftIcon class="w-5 h-5" />
        </button>

        <div class="flex items-center space-x-2">
          <QrCodeIcon class="w-4 h-4 text-white/70" />
          <span class="text-sm text-white/70">{{ barcode }}</span>
      </div>

      <div class="flex items-center space-x-2">
          <button @click="designStore.undo" :disabled="!designStore.canUndo" class="story-tool-button">
            <ArrowUturnLeftIcon class="w-5 h-5" />
        </button>
          <button @click="designStore.redo" :disabled="!designStore.canRedo" class="story-tool-button">
            <ArrowUturnRightIcon class="w-5 h-5" />
        </button>
      </div>
      </div>
    </div>

    <!-- Bottom Toolbar -->
    <div class="story-bottom-toolbar">
      <div class="flex items-center justify-between">
        <!-- Left tools -->
        <div class="flex items-center space-x-3">
          <button @click="openTextPanel" class="story-tool-button">
            <DocumentTextIcon class="w-6 h-6" />
              </button>
          <button @click="openBackgroundPanel" class="story-tool-button">
            <SwatchIcon class="w-6 h-6" />
              </button>
          <button @click="openMediaPanel" class="story-tool-button">
            <PhotoIcon class="w-6 h-6" />
              </button>
          </div>

        <!-- Center - Save indicator -->
        <div v-if="saving" class="flex items-center space-x-2 text-white/70">
          <div class="w-4 h-4 border-2 border-white/30 border-t-white rounded-full animate-spin"></div>
          <span class="text-sm">Saving...</span>
        </div>

        <!-- Right - Mint button -->
        <button 
          @click="showMintModal = true" 
          :disabled="!designStore.hasElements"
          class="px-6 py-2 bg-white/20 backdrop-blur-sm rounded-full text-white font-medium border border-white/30 disabled:opacity-50"
        >
          <SparklesIcon class="w-5 h-5 inline mr-2" />
          Mint
        </button>
      </div>

      <!-- Swipe indicator -->
      <div v-if="!hasOpenPanels" class="swipe-indicator">
        Swipe up for tools
      </div>
    </div>

    <!-- Text Panel -->
    <StoryTextPanel 
      :is-open="activePanel === 'text'"
      @close="closeAllPanels"
      @addText="handleAddText"
    />

    <!-- Background Panel -->
    <StoryBackgroundPanel 
      :is-open="activePanel === 'background'"
      :current-background="currentBackground"
      @close="closeAllPanels"
      @setBackground="handleSetBackground"
    />

    <!-- Media Panel -->
    <StoryMediaPanel 
      :is-open="activePanel === 'media'"
      @close="closeAllPanels"
      @addMedia="handleAddMedia"
      @addSticker="handleAddSticker"
      @addShape="handleAddShape"
    />

    <!-- Text Editor Overlay moved inside story-canvas -->

    <!-- Mint Modal -->
    <MintModal 
      v-if="showMintModal"
      @close="showMintModal = false"
      @preview="handlePreview"
    />

    <!-- File Upload Input -->
    <input
      ref="fileInput"
      type="file"
      accept="image/*"
      @change="handleImageUpload"
      class="hidden"
    />
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted, watch, computed, nextTick } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useAppStore, useDesignStore } from '@/stores'
import { designAPI, mediaAPI, barcodeAPI } from '@/utils/api'
import { fabric } from 'fabric'
import {
  ArrowLeftIcon,
  QrCodeIcon,
  ArrowUturnLeftIcon,
  ArrowUturnRightIcon,
  SparklesIcon,
  DocumentTextIcon,
  PhotoIcon,
  SwatchIcon
} from '@heroicons/vue/24/outline'

// Component imports
import StoryTextPanel from '@/components/story/StoryTextPanel.vue'
import StoryBackgroundPanel from '@/components/story/StoryBackgroundPanel.vue'
import StoryMediaPanel from '@/components/story/StoryMediaPanel.vue'
import MintModal from '@/components/modals/MintModal.vue'

const router = useRouter()
const route = useRoute()
const appStore = useAppStore()
const designStore = useDesignStore()

// Props
const props = defineProps({
  barcode: {
    type: String,
    required: true
  }
})

// Refs
const canvasElement = ref(null)
const canvasContainer = ref(null)
const fileInput = ref(null)
const showMintModal = ref(false)
const saving = ref(false)
const activePanel = ref(null)
const currentBackground = ref({ type: 'color', value: '#ffffff' })

// Computed
const hasOpenPanels = computed(() => activePanel.value !== null)
// Mirror the selected background onto the design container to ensure full coverage
const designBackgroundStyle = computed(() => {
  const bg = currentBackground.value
  if (!bg) return {}
  if (bg.type === 'color') {
    return { backgroundColor: bg.value }
  }
  if (bg.type === 'gradient') {
    return { background: bg.value }
  }
  if (bg.type === 'image') {
    return {
      backgroundImage: `url(${bg.value})`,
      backgroundSize: 'cover',
      backgroundPosition: 'center',
      backgroundRepeat: 'no-repeat'
    }
  }
  return {}
})

let canvas = null
let autoSaveInterval = null
let pinchStartDistance = 0
let isPinching = false
let pinchStartZoom = 1
let baseScale = 1

onMounted(async () => {
  await initializeCanvas()
  await loadDesign()
  fitCanvasToContainer()
  startAutoSave()
  setupMobileEventListeners()
  window.addEventListener('resize', fitCanvasToContainer)
})

onUnmounted(() => {
  if (autoSaveInterval) {
    clearInterval(autoSaveInterval)
  }
  if (canvas) {
    canvas.dispose()
  }
  removeMobileEventListeners()
  window.removeEventListener('resize', fitCanvasToContainer)
})

const initializeCanvas = async () => {
  if (!canvasElement.value) return

  // Set story dimensions (exact 9:16 aspect ratio)
  const storyWidth = 390
  const storyHeight = Math.round(storyWidth * 16 / 9) // ~693 to match CSS 9:16 container

  canvas = new fabric.Canvas(canvasElement.value, {
    backgroundColor: '#ffffff',
    selection: true,
    preserveObjectStacking: true,
    width: storyWidth,
    height: storyHeight
  })

  // Ensure initial white via Fabric setter as well
  try { canvas.setBackgroundColor('#ffffff', canvas.renderAll.bind(canvas)) } catch {}

  // Global Fabric defaults for tight, elegant selection boxes
  // Make selection/bounds hug elements like Instagram editors
  fabric.Object.prototype.padding = 0
  fabric.Object.prototype.strokeUniform = true
  fabric.Object.prototype.objectCaching = false
  fabric.Object.prototype.borderScaleFactor = 1
  fabric.Object.prototype.transparentCorners = false
  fabric.Object.prototype.cornerStyle = 'circle'
  fabric.Object.prototype.cornerColor = 'rgba(255,255,255,0.95)'
  fabric.Object.prototype.cornerStrokeColor = '#60a5fa' // tailwind blue-400
  fabric.Object.prototype.cornerSize = 16
  fabric.Object.prototype.touchCornerSize = 28
  fabric.Object.prototype.cornerPadding = 6
  fabric.Object.prototype.borderColor = '#60a5fa'

  // Canvas selection styling
  canvas.selectionColor = 'rgba(96,165,250,0.08)'
  canvas.selectionBorderColor = '#60a5fa'
  canvas.selectionLineWidth = 1

  // Update design store dimensions
  designStore.updateDesign({
    dimensions: {
      width: storyWidth,
      height: storyHeight
    }
  })

  // Event listeners for mobile interactions
  canvas.on('selection:created', handleSelection)
  canvas.on('selection:updated', handleSelection)
  canvas.on('selection:cleared', () => {
    designStore.setActiveElement(null)
  })
  canvas.on('object:modified', handleObjectModified)
  canvas.on('object:added', () => updateDesignData())
  canvas.on('object:removed', () => updateDesignData())
  // Delete control is rendered by Fabric; no DOM positioning needed

  // Rely on Fabric's native IText editing (no custom dblclick)

  designStore.setCanvas(canvas)
  installDeleteControl()
}

// (Reverted) No dynamic resize handler

// Fit Fabric canvas to the CSS container while keeping logical design units
const fitCanvasToContainer = () => {
  if (!canvas || !canvasContainer.value) return
  const el = canvasContainer.value
  const cw = el.clientWidth
  const ch = el.clientHeight
  if (!cw || !ch) return

  // Set the canvas element size to the container size (Fabric will handle retina scaling)
  canvas.setDimensions({ width: cw, height: ch })

  // Compute scale from design units to CSS pixels
  const designW = designStore.designData.dimensions.width
  const designH = designStore.designData.dimensions.height
  const scaleX = cw / designW
  const scaleY = ch / designH
  baseScale = Math.min(scaleX, scaleY)

  // Apply scale via viewport transform; keep origin at (0,0)
  canvas.setViewportTransform([baseScale, 0, 0, baseScale, 0, 0])
  canvas.calcOffset()
  canvas.requestRenderAll()
}

const handleSelection = (e) => {
  const activeObject = e.target
  if (activeObject) {
    designStore.setActiveElement({
      id: activeObject.id,
      type: activeObject.type,
      ...activeObject.toObject()
    })
  }
}

const handleObjectModified = () => {
  const activeObject = canvas.getActiveObject()
  if (activeObject) {
    // Recompute bounds to keep selection box tight
    activeObject.setCoords()
    designStore.updateElement(activeObject.id, activeObject.toObject())
    canvas.requestRenderAll()
  }
}

const updateDesignData = () => {
  if (!canvas) return

  const normalize = (obj) => {
    const type = obj.type === 'i-text' ? 'i-text' : obj.type
    const id = obj.id || String(Date.now())
    const position = { x: Math.round(obj.left || 0), y: Math.round(obj.top || 0) }

    // Compute size in design units (account for scaling)
    const scaledW = Math.round((obj.getScaledWidth?.() || obj.width || 0))
    const scaledH = Math.round((obj.getScaledHeight?.() || obj.height || 0))
    const size = type === 'circle'
      ? {
          width: Math.round((obj.radius || 0) * 2 * (obj.scaleX || 1)),
          height: Math.round((obj.radius || 0) * 2 * (obj.scaleY || 1))
        }
      : { width: scaledW, height: scaledH }

    const style = {}
    if (obj.fill) style.fill = obj.fill
    if (obj.stroke) style.stroke = obj.stroke
    if (obj.strokeWidth != null) style.strokeWidth = obj.strokeWidth
    if (type === 'text' || type === 'i-text') {
      if (obj.fontFamily) style.fontFamily = obj.fontFamily
      if (obj.fontSize != null) style.fontSize = obj.fontSize
      if (obj.fontWeight) style.fontWeight = obj.fontWeight
      if (obj.textAlign) style.textAlign = obj.textAlign
    }

    const content = {}
    if (type === 'text' || type === 'i-text') {
      const text = (obj.text || '').trim()
      if (!text) return null
      content.text = text
    } else if (type === 'image') {
      const src = obj.getSrc?.() || obj.src || obj._originalElement?.src
      if (!src) return null
      content.src = src
    }

    return { id, type, position, size, style, content, visible: obj.visible !== false }
  }

  const elements = []
  canvas.getObjects().forEach((obj) => {
    const el = normalize(obj)
    if (el) elements.push(el)
    else if (obj && ['text', 'i-text'].includes(obj.type)) {
      // drop empty text objects from canvas too
      canvas.remove(obj)
    }
  })

  designStore.updateDesign({
    elements,
    background: currentBackground.value
  })
}

// Mobile event handling
const setupMobileEventListeners = () => {
  // Prevent default touch behaviors
  document.addEventListener('touchstart', preventDefaultTouch, { passive: false })
  document.addEventListener('touchmove', preventDefaultTouch, { passive: false })
  
  // Add pinch zoom support
  canvasElement.value?.addEventListener('touchstart', handlePinchStart, { passive: false })
  canvasElement.value?.addEventListener('touchmove', handlePinchMove, { passive: false })
  canvasElement.value?.addEventListener('touchend', handlePinchEnd, { passive: false })
}

const removeMobileEventListeners = () => {
  document.removeEventListener('touchstart', preventDefaultTouch)
  document.removeEventListener('touchmove', preventDefaultTouch)
  
  canvasElement.value?.removeEventListener('touchstart', handlePinchStart)
  canvasElement.value?.removeEventListener('touchmove', handlePinchMove)
  canvasElement.value?.removeEventListener('touchend', handlePinchEnd)
}

const preventDefaultTouch = (e) => {
  // Prevent zoom and scroll on the canvas area
  // but allow taps on UI overlays (like delete button)
  if (e.target.closest('.story-canvas') && !e.target.closest('.story-ui')) {
    e.preventDefault()
  }
}

const handleCanvasTouch = (e) => {
  // Handle touch events on canvas
  e.preventDefault()
}

const handlePinchStart = (e) => {
  if (e.touches.length === 2) {
    isPinching = true
    pinchStartZoom = canvas.getZoom() || baseScale
    const touch1 = e.touches[0]
    const touch2 = e.touches[1]
    pinchStartDistance = Math.sqrt(
      Math.pow(touch2.clientX - touch1.clientX, 2) +
      Math.pow(touch2.clientY - touch1.clientY, 2)
    )
  }
}

const handlePinchMove = (e) => {
  if (isPinching && e.touches.length === 2) {
    const touch1 = e.touches[0]
    const touch2 = e.touches[1]
    const currentDistance = Math.sqrt(
      Math.pow(touch2.clientX - touch1.clientX, 2) +
      Math.pow(touch2.clientY - touch1.clientY, 2)
    )
    
    const relative = currentDistance / pinchStartDistance
    const nextZoom = Math.min(Math.max(pinchStartZoom * relative, baseScale * 0.5), baseScale * 3)
    canvas.setZoom(nextZoom)
    canvas.renderAll()
  }
}

const handlePinchEnd = (e) => {
  if (e.touches.length < 2) {
    isPinching = false
  }
}

// Removed custom double-click and overlay editing; use Fabric built-in

// Panel management
const openTextPanel = () => {
  activePanel.value = 'text'
}

const openBackgroundPanel = () => {
  activePanel.value = 'background'
}

const openMediaPanel = () => {
  activePanel.value = 'media'
}

const closeAllPanels = () => {
  activePanel.value = null
}

// Text handling
const handleAddText = (textData) => {
  const text = new fabric.IText(textData.text, {
    id: Date.now().toString(),
    left: canvas.width / 2,
    top: canvas.height / 2,
    originX: 'center',
    originY: 'center',
    textAlign: 'center',
    padding: 0,
    strokeUniform: true,
    objectCaching: false,
    ...textData.style
  })
  
  canvas.add(text)
  canvas.setActiveObject(text)
  text.setCoords()
  canvas.requestRenderAll()
  designStore.saveToHistory()
  // Subtle pop-in animation
  try {
    text.set({ scaleX: 0.92, scaleY: 0.92, opacity: 0.9 })
    text.animate('scaleX', 1, { duration: 160, onChange: canvas.renderAll.bind(canvas) })
    text.animate('scaleY', 1, { duration: 160, onChange: canvas.renderAll.bind(canvas) })
    text.animate('opacity', 1, { duration: 160, onChange: canvas.renderAll.bind(canvas) })
  } catch {}
}

// Background handling
const handleSetBackground = (background) => {
  console.log('[Designer] handleSetBackground', background)
  currentBackground.value = background
  
  if (background.type === 'color') {
    // Clear any background image when switching to color
    canvas.setBackgroundImage(null, () => {
      canvas.setBackgroundColor(background.value, canvas.renderAll.bind(canvas))
    })
  } else if (background.type === 'gradient') {
    // Convert CSS gradient string to a Fabric gradient
    const grad = makeLinearGradientFromCss(background.value)
    console.log('[Designer] gradient parsed', !!grad)
    // Clear any background image when switching to gradient
    canvas.setBackgroundImage(null, () => {
      canvas.setBackgroundColor(grad || '#ffffff', canvas.renderAll.bind(canvas))
    })
  } else if (background.type === 'image') {
    // Handle background image, scaled to cover and centered
    fabric.Image.fromURL(background.value, (img) => {
      const designW = designStore.designData.dimensions.width
      const designH = designStore.designData.dimensions.height
      const scale = Math.max(designW / img.width, designH / img.height)
      const scaledW = img.width * scale
      const scaledH = img.height * scale
      const left = (designW - scaledW) / 2
      const top = (designH - scaledH) / 2
      canvas.setBackgroundImage(img, canvas.renderAll.bind(canvas), {
        scaleX: scale,
        scaleY: scale,
        left,
        top,
        originX: 'left',
        originY: 'top'
      })
    }, { crossOrigin: 'anonymous' })
  }
  
  updateDesignData()
}

// Helper: create a Fabric linear gradient from a CSS string like
// "linear-gradient(45deg, #ff6b6b, #ffa726)"
const makeLinearGradientFromCss = (css) => {
  try {
    if (!canvas || !css) return null
    // Extract two color tokens; allow optional stops like "#fff 0%"
    const m = css.match(/linear-gradient\([^,]+,\s*([^,\)]+),\s*([^\)]+)\)/i)
    const c1 = m?.[1]?.trim()
    const c2 = m?.[2]?.trim()
    if (!c1 || !c2) return null

    const stripStop = (c) => c.replace(/\s+\d+%$/, '').trim()

    return new fabric.Gradient({
      type: 'linear',
      gradientUnits: 'pixels',
      coords: { 
        x1: 0, 
        y1: 0, 
        x2: designStore.designData.dimensions.width, 
        y2: designStore.designData.dimensions.height 
      },
      colorStops: [
        { offset: 0, color: stripStop(c1) },
        { offset: 1, color: stripStop(c2) }
      ]
    })
  } catch {
    return null
  }
}

// Media handling
const handleAddMedia = async (mediaData) => {
  try {
    let mediaUrl = mediaData.url
    
    // If it's a file, upload it first
    if (mediaData.file) {
      const response = await mediaAPI.upload(mediaData.file)
      mediaUrl = response.url
    }
    
    const img = await loadFabricImage(mediaUrl, {
      id: Date.now().toString(),
      left: canvas.width / 2,
      top: canvas.height / 2,
      originX: 'center',
      originY: 'center',
      padding: 0,
      strokeUniform: true,
      objectCaching: false,
      scaleX: 0.5,
      scaleY: 0.5
    })
    
    canvas.add(img)
    canvas.setActiveObject(img)
    img.setCoords()
    canvas.requestRenderAll()
    designStore.saveToHistory()
    try {
      img.set({ scaleX: img.scaleX * 0.92, scaleY: img.scaleY * 0.92, opacity: 0.9 })
      img.animate('scaleX', img.scaleX / 0.92, { duration: 160, onChange: canvas.renderAll.bind(canvas) })
      img.animate('scaleY', img.scaleY / 0.92, { duration: 160, onChange: canvas.renderAll.bind(canvas) })
      img.animate('opacity', 1, { duration: 160, onChange: canvas.renderAll.bind(canvas) })
    } catch {}
  } catch (error) {
    console.error('Failed to add media:', error)
    appStore.setError('Failed to add media')
  }
}

const handleAddSticker = (stickerData) => {
  const sticker = new fabric.Text(stickerData.emoji, {
    id: Date.now().toString(),
    left: canvas.width / 2,
    top: canvas.height / 2,
    originX: 'center',
    originY: 'center',
    fontSize: 60,
    fontFamily: 'Apple Color Emoji, Segoe UI Emoji'
  })
  
  canvas.add(sticker)
  canvas.setActiveObject(sticker)
  designStore.saveToHistory()
  try {
    sticker.set({ scaleX: 0.92, scaleY: 0.92, opacity: 0.9 })
    sticker.animate('scaleX', 1, { duration: 160, onChange: canvas.renderAll.bind(canvas) })
    sticker.animate('scaleY', 1, { duration: 160, onChange: canvas.renderAll.bind(canvas) })
    sticker.animate('opacity', 1, { duration: 160, onChange: canvas.renderAll.bind(canvas) })
  } catch {}
}

const handleAddShape = (shapeData) => {
  let shape
  
  switch (shapeData.type) {
    case 'rectangle':
      shape = new fabric.Rect({
        id: Date.now().toString(),
        left: canvas.width / 2 - 50,
        top: canvas.height / 2 - 50,
        width: 100,
        height: 100,
        padding: 0,
        strokeUniform: true,
        objectCaching: false,
        fill: '#3b82f6',
        stroke: '#1e40af',
        strokeWidth: 2
      })
      break
    case 'circle':
      shape = new fabric.Circle({
        id: Date.now().toString(),
        left: canvas.width / 2 - 50,
        top: canvas.height / 2 - 50,
        radius: 50,
        padding: 0,
        strokeUniform: true,
        objectCaching: false,
        fill: '#10b981',
        stroke: '#047857',
        strokeWidth: 2
      })
      break
    default:
      return
  }
  
  canvas.add(shape)
  canvas.setActiveObject(shape)
  shape.setCoords()
  canvas.requestRenderAll()
  designStore.saveToHistory()
  try {
    shape.set({ scaleX: 0.92, scaleY: 0.92, opacity: 0.9 })
    shape.animate('scaleX', 1, { duration: 160, onChange: canvas.renderAll.bind(canvas) })
    shape.animate('scaleY', 1, { duration: 160, onChange: canvas.renderAll.bind(canvas) })
    shape.animate('opacity', 1, { duration: 160, onChange: canvas.renderAll.bind(canvas) })
  } catch {}
}

// Revert to simple delete control (red X) only
const installDeleteControl = () => {
  const deleteIconRender = (ctx, left, top) => {
    // Keep icon a constant on-screen size regardless of zoom
    const zoom = canvas?.getZoom ? canvas.getZoom() || 1 : 1
    const size = 24
    const half = size / 2
    ctx.save()
    ctx.translate(left, top)
    ctx.scale(1 / zoom, 1 / zoom)
    // Circle background
    ctx.beginPath()
    ctx.arc(0, 0, half, 0, Math.PI * 2)
    ctx.fillStyle = '#dc2626' // red-600
    ctx.fill()
    // White X
    ctx.strokeStyle = '#ffffff'
    ctx.lineWidth = 2
    ctx.beginPath()
    ctx.moveTo(-7, -7)
    ctx.lineTo(7, 7)
    ctx.moveTo(-7, 7)
    ctx.lineTo(7, -7)
    ctx.stroke()
    ctx.restore()
  }

  const deleteHandler = (_eventData, transform) => {
    const target = transform.target
    if (!target) return false
    if (target.type === 'activeSelection' && target._objects) {
      // Remove all selected objects
      target._objects.slice().forEach(obj => {
        canvas.remove(obj)
        designStore.removeElement(obj.id)
      })
      canvas.discardActiveObject()
    } else {
      canvas.remove(target)
      designStore.removeElement(target.id)
    }
    designStore.setActiveElement(null)
    canvas.requestRenderAll()
    updateDesignData()
    return true
  }

  const deleteControl = new fabric.Control({
    x: 0.5, // top-right corner
    y: -0.5,
    // Nudge outwards so it sits just above/outside the bounds
    offsetX: 10,
    offsetY: -10,
    cursorStyle: 'pointer',
    mouseUpHandler: deleteHandler,
    render: deleteIconRender,
    cornerSize: 28
  })

  // Apply to all objects by default
  fabric.Object.prototype.controls.deleteControl = deleteControl
}

const loadDesign = async () => {
  try {
    appStore.setLoading(true)
    // If barcode is already minted, redirect to viewer immediately
    try {
      const v = await barcodeAPI.validate(props.barcode)
      if (v?.minted) {
        router.push(`/view/${props.barcode}`)
        return
      }
    } catch (_) { /* ignore validation errors here */ }
    // Try to load existing design by ID or barcode (backend handles both)
    const response = await designAPI.get(props.barcode)
    if (response?.design) {
      designStore.loadDesign(response.design)
      await renderDesignOnCanvas(response.design)
      return
    }
    // If no design in response, create one
    await createNewDesign()
  } catch (error) {
    // 404 when no design exists yet is an expected first-run case; create a new one silently
    const msg = (error && error.message) ? String(error.message) : ''
    if (msg.toLowerCase().includes('design not found')) {
      await createNewDesign()
    } else {
      console.error('Design load error:', error)
      appStore.setError('Failed to load design')
    }
  } finally {
    appStore.setLoading(false)
  }
}

const createNewDesign = async () => {
  try {
    const response = await designAPI.create(props.barcode)
    designStore.updateDesign({
      id: response.design_id,
      barcode: props.barcode,
      metadata: {
        created: new Date().toISOString(),
        updated: new Date().toISOString(),
        minted: false
      }
    })
  } catch (error) {
    const msg = (error && error.message) ? String(error.message).toLowerCase() : ''
    if (msg.includes('already minted') || msg.includes('minted')) {
      router.push(`/view/${props.barcode}`)
      return
    }
    console.error('Failed to create design:', error)
    appStore.setError('Failed to create design')
  }
}

const renderDesignOnCanvas = async (design) => {
  canvas.clear()
  
  // Set background
    if (design.background) {
      currentBackground.value = design.background
      if (design.background.type === 'color') {
        canvas.setBackgroundImage(null, () => {
          canvas.setBackgroundColor(design.background.value, canvas.renderAll.bind(canvas))
        })
      } else if (design.background.type === 'gradient') {
        const grad = makeLinearGradientFromCss(design.background.value)
        canvas.setBackgroundImage(null, () => {
          canvas.setBackgroundColor(grad || '#ffffff', canvas.renderAll.bind(canvas))
        })
      } else if (design.background.type === 'image') {
        try {
          const src = design.background.value
          fabric.Image.fromURL(src, (img) => {
          const designW = designStore.designData.dimensions.width
          const designH = designStore.designData.dimensions.height
          const scale = Math.max(designW / img.width, designH / img.height)
          const scaledW = img.width * scale
          const scaledH = img.height * scale
          const left = (designW - scaledW) / 2
          const top = (designH - scaledH) / 2
          canvas.setBackgroundImage(img, canvas.renderAll.bind(canvas), {
            scaleX: scale,
            scaleY: scale,
            left,
            top,
            originX: 'left',
            originY: 'top'
          })
        }, { crossOrigin: 'anonymous' })
        } catch (e) {
          console.error('Failed to load background image:', e)
        }
      }
    }
  
  for (const element of design.elements || []) {
    let fabricObject = null

    switch (element.type) {
      case 'text':
      case 'i-text': {
        const txt = element.content?.text || ''
        if (!txt) { continue }
        fabricObject = new fabric.IText(txt, {
          id: element.id,
          left: element.position?.x ?? 50,
          top: element.position?.y ?? 50,
          originX: 'left',
          originY: 'top',
          fill: element.style?.fill,
          fontFamily: element.style?.fontFamily,
          fontSize: element.style?.fontSize,
          fontWeight: element.style?.fontWeight,
          textAlign: element.style?.textAlign,
          stroke: element.style?.stroke,
          strokeWidth: element.style?.strokeWidth,
          padding: 0,
          strokeUniform: true,
          objectCaching: false,
        })
        break
      }
      case 'image': {
        const src = element.content?.src || element.src
        if (!src) { continue }
        try {
          const img = await loadFabricImage(src, {
            id: element.id,
            padding: 0,
            strokeUniform: true,
            objectCaching: false,
          })
          // Position and scale to match stored size
          img.set({
            left: element.position?.x ?? img.left,
            top: element.position?.y ?? img.top,
            originX: 'left',
            originY: 'top'
          })
          if (element.size?.width && element.size?.height && img.width && img.height) {
            img.set({
              scaleX: element.size.width / img.width,
              scaleY: element.size.height / img.height,
            })
          }
          fabricObject = img
        } catch (error) {
          console.error('Failed to load image:', error)
          continue
        }
        break
      }
      case 'rect': {
        fabricObject = new fabric.Rect({
          id: element.id,
          left: element.position?.x ?? 50,
          top: element.position?.y ?? 50,
          width: element.size?.width ?? 100,
          height: element.size?.height ?? 100,
          fill: element.style?.fill,
          stroke: element.style?.stroke,
          strokeWidth: element.style?.strokeWidth,
          padding: 0,
          strokeUniform: true,
          objectCaching: false,
        })
        break
      }
      case 'circle': {
        const diameter = Math.min(element.size?.width ?? 100, element.size?.height ?? 100)
        fabricObject = new fabric.Circle({
          id: element.id,
          left: element.position?.x ?? 50,
          top: element.position?.y ?? 50,
          radius: diameter / 2,
          fill: element.style?.fill,
          stroke: element.style?.stroke,
          strokeWidth: element.style?.strokeWidth,
          padding: 0,
          strokeUniform: true,
          objectCaching: false,
        })
        break
      }
      default:
        continue
    }

    if (fabricObject) {
      canvas.add(fabricObject)
      fabricObject.setCoords()
    }
  }
  
  canvas.renderAll()
}

const loadFabricImage = (src, options) => {
  return new Promise((resolve, reject) => {
    fabric.Image.fromURL(src, (img) => {
      if (img) {
        img.set({
          ...options,
          id: options.id
        })
        resolve(img)
      } else {
        reject(new Error('Failed to load image'))
      }
    }, { crossOrigin: 'anonymous' })
  })
}

// Handle file uploads
const handleImageUpload = async (event) => {
  const file = event.target.files[0]
  if (!file) return
  
  await handleAddMedia({ file, type: 'image' })
    event.target.value = ''
}

const saveDesign = async () => {
  if (saving.value) return
  
  try {
    saving.value = true
    updateDesignData()
    
    const designData = designStore.exportDesign()
    await designAPI.update(designData.id, designData)
    
    console.log('Design saved successfully')
  } catch (error) {
    console.error('Failed to save design:', error)
    appStore.setError('Failed to save design')
  } finally {
    saving.value = false
  }
}

const startAutoSave = () => {
  autoSaveInterval = setInterval(() => {
    if (designStore.hasElements) {
      saveDesign()
    }
  }, 30000) // Auto-save every 30 seconds
}

const handleMint = async () => {
  try {
    await saveDesign()
    showMintModal.value = false
    
    // Navigate to mint success page
    router.push(`/mint/success/${props.barcode}`)
  } catch (error) {
    console.error('Failed to mint card:', error)
    appStore.setError('Failed to mint card')
  }
}

const handlePreview = async () => {
  try {
    await saveDesign()
    showMintModal.value = false
    // Generate a high-res client-side preview as a data URL for fallback/display
    await nextTick()
    try {
      if (canvas) {
        // Ensure baseScale is valid
        if (!baseScale || !isFinite(baseScale) || baseScale <= 0) {
          fitCanvasToContainer()
        }
        const exportScale = 3 // 3x crispness
        // Neutralize viewport to export in design units
        const vt = canvas.viewportTransform
        try {
          canvas.setViewportTransform([1, 0, 0, 1, 0, 0])
          const dataUrl = canvas.toDataURL({ format: 'png', multiplier: exportScale })
          if (dataUrl && dataUrl.startsWith('data:image')) {
            const blob = await (await fetch(dataUrl)).blob()
            const url = URL.createObjectURL(blob)
            appStore.setPreviewDataUrl(url)
            appStore.setPreviewInlineDataUrl(dataUrl)
          } else {
            throw new Error('Empty data URL')
          }
        } finally {
          // Restore viewport
          if (vt) canvas.setViewportTransform(vt)
        }
      }
    } catch (e) {
      console.error('Canvas export failed, trying offscreen fallback', e)
      try {
        // Fallback: offscreen StaticCanvas JSON render
        const json = canvas?.toJSON()
        const designW = designStore.designData.dimensions.width
        const designH = designStore.designData.dimensions.height
        const off = new fabric.StaticCanvas(null, { width: designW, height: designH })
        off.setViewportTransform([1, 0, 0, 1, 0, 0])
        const reviver = (_o, obj) => { if (obj && obj.type === 'image') obj.set({ crossOrigin: 'anonymous' }) }
        await new Promise((resolve) => off.loadFromJSON(json || {}, resolve, reviver))
        off.renderAll()
        const dataUrl = off.toDataURL({ format: 'png', multiplier: 3 })
        const blob = await (await fetch(dataUrl)).blob()
        off.dispose()
        const url = URL.createObjectURL(blob)
        appStore.setPreviewDataUrl(url)
        appStore.setPreviewInlineDataUrl(dataUrl)
      } catch (e2) {
        console.error('Offscreen export also failed', e2)
      }
    }
    const designId = designStore.designData?.id
    const query = designId ? `?designId=${encodeURIComponent(designId)}` : ''
    router.push(`/mint/preview/${props.barcode}${query}`)
  } catch (error) {
    console.error('Failed to open preview:', error)
    appStore.setError('Failed to open preview')
  }
}

const handleBack = () => {
  if (designStore.hasElements) {
    if (confirm('You have unsaved changes. Are you sure you want to leave?')) {
      router.push('/scan')
    }
  } else {
    router.push('/scan')
  }
}

// Note: Zoom is applied directly via canvas.setZoom in pinch handlers
</script>
