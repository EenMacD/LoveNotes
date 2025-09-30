<template>
  <div class="space-y-2">
    <div
      v-for="(element, index) in layers"
      :key="element.id"
      class="flex items-center p-2 rounded border transition-colors cursor-pointer"
      :class="[
        activeElement?.id === element.id 
          ? 'border-primary-300 bg-primary-50' 
          : 'border-gray-200 bg-gray-50 hover:bg-gray-100'
      ]"
      @click="selectElement(element)"
    >
      <div class="flex items-center space-x-2 flex-1">
        <!-- Element Icon -->
        <div class="w-6 h-6 flex items-center justify-center">
          <DocumentTextIcon v-if="element.type === 'text' || element.type === 'i-text'" class="w-4 h-4 text-gray-600" />
          <PhotoIcon v-else-if="element.type === 'image'" class="w-4 h-4 text-gray-600" />
          <RectangleGroupIcon v-else-if="element.type === 'rect'" class="w-4 h-4 text-gray-600" />
          <div v-else-if="element.type === 'circle'" class="w-3 h-3 rounded-full bg-gray-600"></div>
          <QuestionMarkCircleIcon v-else class="w-4 h-4 text-gray-400" />
        </div>

        <!-- Element Info -->
        <div class="flex-1 min-w-0">
          <div class="text-sm font-medium text-gray-900 truncate">
            {{ getElementName(element) }}
          </div>
          <div class="text-xs text-gray-500">
            {{ element.type }}
          </div>
        </div>

        <!-- Visibility Toggle -->
        <button
          @click.stop="toggleVisibility(element)"
          class="p-1 rounded hover:bg-gray-200 transition-colors"
          :title="element.visible === false ? 'Show' : 'Hide'"
        >
          <EyeIcon v-if="element.visible !== false" class="w-4 h-4 text-gray-600" />
          <EyeSlashIcon v-else class="w-4 h-4 text-gray-400" />
        </button>

        <!-- Layer Actions -->
        <div class="flex space-x-1">
          <button
            @click.stop="moveUp(index)"
            :disabled="index === 0"
            class="p-1 rounded hover:bg-gray-200 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
            title="Move up"
          >
            <ChevronUpIcon class="w-3 h-3 text-gray-600" />
          </button>
          <button
            @click.stop="moveDown(index)"
            :disabled="index === layers.length - 1"
            class="p-1 rounded hover:bg-gray-200 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
            title="Move down"
          >
            <ChevronDownIcon class="w-3 h-3 text-gray-600" />
          </button>
        </div>
      </div>
    </div>

    <div v-if="layers.length === 0" class="text-center py-6 text-gray-500">
      <RectangleGroupIcon class="w-8 h-8 mx-auto mb-2 text-gray-300" />
      <p class="text-sm">No elements yet</p>
      <p class="text-xs">Add text, images, or shapes to get started</p>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useDesignStore } from '@/stores'
import {
  DocumentTextIcon,
  PhotoIcon,
  RectangleGroupIcon,
  QuestionMarkCircleIcon,
  EyeIcon,
  EyeSlashIcon,
  ChevronUpIcon,
  ChevronDownIcon
} from '@heroicons/vue/24/outline'

const designStore = useDesignStore()

// Computed properties
const layers = computed(() => {
  // Reverse to show top layers first (fabric.js objects are in drawing order)
  return [...designStore.designData.elements].reverse()
})

const activeElement = computed(() => designStore.activeElement)
const canvas = computed(() => designStore.canvas)

// Methods
const getElementName = (element) => {
  switch (element.type) {
    case 'text':
    case 'i-text':
      return element.text ? 
        (element.text.length > 20 ? element.text.substring(0, 20) + '...' : element.text) :
        'Text Element'
    case 'image':
      return 'Image'
    case 'rect':
      return 'Rectangle'
    case 'circle':
      return 'Circle'
    default:
      return 'Element'
  }
}

const selectElement = (element) => {
  if (!canvas.value) return
  
  const canvasObjects = canvas.value.getObjects()
  const canvasObject = canvasObjects.find(obj => obj.id === element.id)
  
  if (canvasObject) {
    canvas.value.setActiveObject(canvasObject)
    canvas.value.renderAll()
  }
}

const toggleVisibility = (element) => {
  if (!canvas.value) return
  
  const canvasObjects = canvas.value.getObjects()
  const canvasObject = canvasObjects.find(obj => obj.id === element.id)
  
  if (canvasObject) {
    const newVisible = canvasObject.visible === false
    canvasObject.set('visible', newVisible)
    canvas.value.renderAll()
    
    designStore.updateElement(element.id, { visible: newVisible })
  }
}

const moveUp = (index) => {
  if (!canvas.value || index === 0) return
  
  // In layers array, index 0 is the top layer
  // In fabric.js canvas, higher index is on top
  const reversedIndex = layers.value.length - 1 - index
  const canvasObjects = canvas.value.getObjects()
  
  if (reversedIndex < canvasObjects.length - 1) {
    const element = layers.value[index]
    const canvasObject = canvasObjects.find(obj => obj.id === element.id)
    
    if (canvasObject) {
      canvas.value.bringForward(canvasObject)
      canvas.value.renderAll()
      updateElementsOrder()
    }
  }
}

const moveDown = (index) => {
  if (!canvas.value || index === layers.value.length - 1) return
  
  const reversedIndex = layers.value.length - 1 - index
  const canvasObjects = canvas.value.getObjects()
  
  if (reversedIndex > 0) {
    const element = layers.value[index]
    const canvasObject = canvasObjects.find(obj => obj.id === element.id)
    
    if (canvasObject) {
      canvas.value.sendBackwards(canvasObject)
      canvas.value.renderAll()
      updateElementsOrder()
    }
  }
}

const updateElementsOrder = () => {
  if (!canvas.value) return
  
  const canvasObjects = canvas.value.getObjects()
  const orderedElements = canvasObjects.map(obj => ({
    id: obj.id,
    type: obj.type,
    ...obj.toObject()
  }))
  
  designStore.updateDesign({ elements: orderedElements })
}
</script>




