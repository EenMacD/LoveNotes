<template>
  <div v-if="activeElement" class="space-y-4">
    <!-- Text Properties -->
    <div v-if="isTextElement" class="space-y-3">
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">Text</label>
        <textarea
          v-model="textContent"
          @input="updateText"
          class="input-field resize-none"
          rows="3"
          placeholder="Enter your text..."
        />
      </div>
      
      <div class="grid grid-cols-2 gap-3">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">Font Size</label>
          <input
            v-model.number="fontSize"
            @input="updateTextStyle"
            type="number"
            min="8"
            max="120"
            class="input-field"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">Font Family</label>
          <select
            v-model="fontFamily"
            @change="updateTextStyle"
            class="input-field"
          >
            <option value="Inter">Inter</option>
            <option value="Playfair Display">Playfair Display</option>
            <option value="Georgia">Georgia</option>
            <option value="Arial">Arial</option>
            <option value="Helvetica">Helvetica</option>
            <option value="Times New Roman">Times New Roman</option>
          </select>
        </div>
      </div>
      
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">Text Color</label>
        <input
          v-model="textColor"
          @change="updateTextStyle"
          type="color"
          class="w-full h-10 rounded border border-gray-300"
        />
      </div>
      
      <div class="flex space-x-2">
        <button
          @click="toggleBold"
          :class="['flex-1 py-2 px-3 rounded border text-sm font-medium transition-colors', 
                   isBold ? 'bg-primary-100 border-primary-300 text-primary-700' : 'bg-gray-50 border-gray-300 text-gray-700']"
        >
          <strong>B</strong>
        </button>
        <button
          @click="toggleItalic"
          :class="['flex-1 py-2 px-3 rounded border text-sm font-medium transition-colors',
                   isItalic ? 'bg-primary-100 border-primary-300 text-primary-700' : 'bg-gray-50 border-gray-300 text-gray-700']"
        >
          <em>I</em>
        </button>
        <button
          @click="toggleUnderline"
          :class="['flex-1 py-2 px-3 rounded border text-sm font-medium transition-colors',
                   isUnderline ? 'bg-primary-100 border-primary-300 text-primary-700' : 'bg-gray-50 border-gray-300 text-gray-700']"
        >
          <u>U</u>
        </button>
      </div>
      
      <div class="flex space-x-2">
        <button
          @click="setTextAlign('left')"
          :class="['flex-1 py-2 px-3 rounded border text-sm transition-colors',
                   textAlign === 'left' ? 'bg-primary-100 border-primary-300 text-primary-700' : 'bg-gray-50 border-gray-300 text-gray-700']"
        >
          ⬅
        </button>
        <button
          @click="setTextAlign('center')"
          :class="['flex-1 py-2 px-3 rounded border text-sm transition-colors',
                   textAlign === 'center' ? 'bg-primary-100 border-primary-300 text-primary-700' : 'bg-gray-50 border-gray-300 text-gray-700']"
        >
          ↔
        </button>
        <button
          @click="setTextAlign('right')"
          :class="['flex-1 py-2 px-3 rounded border text-sm transition-colors',
                   textAlign === 'right' ? 'bg-primary-100 border-primary-300 text-primary-700' : 'bg-gray-50 border-gray-300 text-gray-700']"
        >
          ➡
        </button>
      </div>
    </div>

    <!-- Shape Properties -->
    <div v-if="isShapeElement" class="space-y-3">
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">Fill Color</label>
        <input
          v-model="fillColor"
          @change="updateShapeStyle"
          type="color"
          class="w-full h-10 rounded border border-gray-300"
        />
      </div>
      
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">Stroke Color</label>
        <input
          v-model="strokeColor"
          @change="updateShapeStyle"
          type="color"
          class="w-full h-10 rounded border border-gray-300"
        />
      </div>
      
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">Stroke Width</label>
        <input
          v-model.number="strokeWidth"
          @input="updateShapeStyle"
          type="number"
          min="0"
          max="20"
          class="input-field"
        />
      </div>
    </div>

    <!-- Common Properties -->
    <div class="border-t pt-3 space-y-3">
      <h4 class="text-sm font-medium text-gray-900">Position & Size</h4>
      
      <div class="grid grid-cols-2 gap-3">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">X</label>
          <input
            v-model.number="positionX"
            @input="updatePosition"
            type="number"
            class="input-field"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">Y</label>
          <input
            v-model.number="positionY"
            @input="updatePosition"
            type="number"
            class="input-field"
          />
        </div>
      </div>
      
      <div class="grid grid-cols-2 gap-3">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">Width</label>
          <input
            v-model.number="elementWidth"
            @input="updateSize"
            type="number"
            min="1"
            class="input-field"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-1">Height</label>
          <input
            v-model.number="elementHeight"
            @input="updateSize"
            type="number"
            min="1"
            class="input-field"
          />
        </div>
      </div>
      
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">Opacity</label>
        <input
          v-model.number="opacity"
          @input="updateOpacity"
          type="range"
          min="0"
          max="1"
          step="0.1"
          class="w-full"
        />
        <div class="text-xs text-gray-500 text-center mt-1">{{ Math.round(opacity * 100) }}%</div>
      </div>
    </div>

    <!-- Actions -->
    <div class="border-t pt-3 space-y-2">
      <div class="grid grid-cols-2 gap-2">
        <button @click="bringToFront" class="btn-secondary text-sm">
          Bring Front
        </button>
        <button @click="sendToBack" class="btn-secondary text-sm">
          Send Back
        </button>
      </div>
      <button @click="deleteElement" class="btn-secondary text-sm w-full text-red-600 hover:bg-red-50">
        Delete Element
      </button>
    </div>
  </div>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { useDesignStore } from '@/stores'

const designStore = useDesignStore()

// Reactive properties
const textContent = ref('')
const fontSize = ref(16)
const fontFamily = ref('Inter')
const textColor = ref('#000000')
const fillColor = ref('#3b82f6')
const strokeColor = ref('#1e40af')
const strokeWidth = ref(1)
const positionX = ref(0)
const positionY = ref(0)
const elementWidth = ref(100)
const elementHeight = ref(100)
const opacity = ref(1)
const textAlign = ref('left')
const isBold = ref(false)
const isItalic = ref(false)
const isUnderline = ref(false)

// Computed properties
const activeElement = computed(() => designStore.activeElement)
const canvas = computed(() => designStore.canvas)

const isTextElement = computed(() => 
  activeElement.value?.type === 'text' || activeElement.value?.type === 'i-text'
)

const isShapeElement = computed(() => 
  activeElement.value?.type === 'rect' || activeElement.value?.type === 'circle'
)

// Watch for active element changes
watch(activeElement, (newElement) => {
  if (newElement) {
    loadElementProperties(newElement)
  }
}, { immediate: true })

const loadElementProperties = (element) => {
  // Common properties
  positionX.value = Math.round(element.left || 0)
  positionY.value = Math.round(element.top || 0)
  elementWidth.value = Math.round(element.width || 100)
  elementHeight.value = Math.round(element.height || 100)
  opacity.value = element.opacity || 1

  // Text properties
  if (isTextElement.value) {
    textContent.value = element.text || ''
    fontSize.value = element.fontSize || 16
    fontFamily.value = element.fontFamily || 'Inter'
    textColor.value = element.fill || '#000000'
    textAlign.value = element.textAlign || 'left'
    isBold.value = element.fontWeight === 'bold'
    isItalic.value = element.fontStyle === 'italic'
    isUnderline.value = element.underline || false
  }

  // Shape properties
  if (isShapeElement.value) {
    fillColor.value = element.fill || '#3b82f6'
    strokeColor.value = element.stroke || '#1e40af'
    strokeWidth.value = element.strokeWidth || 1
  }
}

const getActiveCanvasObject = () => {
  if (!canvas.value) return null
  return canvas.value.getActiveObject()
}

const updateText = () => {
  const obj = getActiveCanvasObject()
  if (obj && isTextElement.value) {
    obj.set('text', textContent.value)
    canvas.value.renderAll()
    designStore.updateElement(obj.id, { text: textContent.value })
  }
}

const updateTextStyle = () => {
  const obj = getActiveCanvasObject()
  if (obj && isTextElement.value) {
    obj.set({
      fontSize: fontSize.value,
      fontFamily: fontFamily.value,
      fill: textColor.value
    })
    canvas.value.renderAll()
    designStore.updateElement(obj.id, {
      fontSize: fontSize.value,
      fontFamily: fontFamily.value,
      fill: textColor.value
    })
  }
}

const toggleBold = () => {
  isBold.value = !isBold.value
  const obj = getActiveCanvasObject()
  if (obj && isTextElement.value) {
    const weight = isBold.value ? 'bold' : 'normal'
    obj.set('fontWeight', weight)
    canvas.value.renderAll()
    designStore.updateElement(obj.id, { fontWeight: weight })
  }
}

const toggleItalic = () => {
  isItalic.value = !isItalic.value
  const obj = getActiveCanvasObject()
  if (obj && isTextElement.value) {
    const style = isItalic.value ? 'italic' : 'normal'
    obj.set('fontStyle', style)
    canvas.value.renderAll()
    designStore.updateElement(obj.id, { fontStyle: style })
  }
}

const toggleUnderline = () => {
  isUnderline.value = !isUnderline.value
  const obj = getActiveCanvasObject()
  if (obj && isTextElement.value) {
    obj.set('underline', isUnderline.value)
    canvas.value.renderAll()
    designStore.updateElement(obj.id, { underline: isUnderline.value })
  }
}

const setTextAlign = (align) => {
  textAlign.value = align
  const obj = getActiveCanvasObject()
  if (obj && isTextElement.value) {
    obj.set('textAlign', align)
    canvas.value.renderAll()
    designStore.updateElement(obj.id, { textAlign: align })
  }
}

const updateShapeStyle = () => {
  const obj = getActiveCanvasObject()
  if (obj && isShapeElement.value) {
    obj.set({
      fill: fillColor.value,
      stroke: strokeColor.value,
      strokeWidth: strokeWidth.value
    })
    canvas.value.renderAll()
    designStore.updateElement(obj.id, {
      fill: fillColor.value,
      stroke: strokeColor.value,
      strokeWidth: strokeWidth.value
    })
  }
}

const updatePosition = () => {
  const obj = getActiveCanvasObject()
  if (obj) {
    obj.set({
      left: positionX.value,
      top: positionY.value
    })
    canvas.value.renderAll()
    designStore.updateElement(obj.id, {
      left: positionX.value,
      top: positionY.value
    })
  }
}

const updateSize = () => {
  const obj = getActiveCanvasObject()
  if (obj) {
    if (isTextElement.value) {
      // For text, we update fontSize instead of width/height
      obj.set('fontSize', Math.max(8, elementWidth.value / 5))
    } else {
      obj.set({
        width: elementWidth.value,
        height: elementHeight.value
      })
    }
    canvas.value.renderAll()
    designStore.updateElement(obj.id, obj.toObject())
  }
}

const updateOpacity = () => {
  const obj = getActiveCanvasObject()
  if (obj) {
    obj.set('opacity', opacity.value)
    canvas.value.renderAll()
    designStore.updateElement(obj.id, { opacity: opacity.value })
  }
}

const bringToFront = () => {
  const obj = getActiveCanvasObject()
  if (obj) {
    canvas.value.bringToFront(obj)
    canvas.value.renderAll()
  }
}

const sendToBack = () => {
  const obj = getActiveCanvasObject()
  if (obj) {
    canvas.value.sendToBack(obj)
    canvas.value.renderAll()
  }
}

const deleteElement = () => {
  const obj = getActiveCanvasObject()
  if (obj && confirm('Are you sure you want to delete this element?')) {
    canvas.value.remove(obj)
    designStore.removeElement(obj.id)
    designStore.setActiveElement(null)
  }
}
</script>




