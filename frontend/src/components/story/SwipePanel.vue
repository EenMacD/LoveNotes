<template>
  <div 
    ref="panelRef"
    class="story-floating-panel"
    :class="{ 'is-open': isOpen }"
    @touchstart="handleTouchStart"
    @touchmove="handleTouchMove"
    @touchend="handleTouchEnd"
  >
    <div ref="handleRef" class="story-panel-handle"></div>
    <div ref="contentRef" class="story-panel-content">
      <slot></slot>
    </div>
  </div>
</template>

<script setup>
import { ref, watch } from 'vue'

const props = defineProps({
  isOpen: {
    type: Boolean,
    default: false
  },
  swipeThreshold: {
    type: Number,
    default: 100
  }
})

const emit = defineEmits(['close', 'open'])

const panelRef = ref(null)
const handleRef = ref(null)
const contentRef = ref(null)
const startY = ref(0)
const currentY = ref(0)
const isDragging = ref(false)
const initialTransform = ref(0)
const canDrag = ref(false)

const handleTouchStart = (e) => {
  if (!props.isOpen) return

  const target = e.touches[0]?.target
  const handle = handleRef.value
  const content = contentRef.value
  const contentAtTop = content ? content.scrollTop <= 0 : false

  // Allow dragging if starting on handle or content is scrolled to top
  canDrag.value = (handle && handle.contains(target)) || contentAtTop
  if (!canDrag.value) return

  startY.value = e.touches[0].clientY
  isDragging.value = true

  // Get current transform value
  const panel = panelRef.value
  const computedStyle = window.getComputedStyle(panel)
  const matrix = computedStyle.transform
  if (matrix !== 'none') {
    const values = matrix.split('(')[1].split(')')[0].split(',')
    initialTransform.value = parseFloat(values[5]) || 0
  } else {
    initialTransform.value = 0
  }
}

const handleTouchMove = (e) => {
  if (!isDragging.value || !props.isOpen || !canDrag.value) return

  currentY.value = e.touches[0].clientY
  const deltaY = currentY.value - startY.value

  // Only allow downward swipes
  if (deltaY > 0) {
    // Prevent native scrolling while actively dragging to close
    e.preventDefault()
    const panel = panelRef.value
    const translateY = Math.min(deltaY, window.innerHeight)
    panel.style.transform = `translateY(${translateY}px)`
  }
}

const handleTouchEnd = () => {
  if (!isDragging.value || !props.isOpen) return

  isDragging.value = false
  const deltaY = currentY.value - startY.value
  const panel = panelRef.value

  if (canDrag.value && deltaY > props.swipeThreshold) {
    // Close the panel
    emit('close')
  }
  // Reset transform and drag state
  panel.style.transform = ''
  canDrag.value = false
}

// Reset transform when panel state changes
watch(() => props.isOpen, (newValue) => {
  const panel = panelRef.value
  if (panel) {
    panel.style.transform = ''
  }
})
</script>
