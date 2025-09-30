<template>
  <SwipePanel :is-open="isOpen" @close="$emit('close')">
    <div class="space-y-6">
      <!-- Header -->
      <div class="flex items-center justify-between">
        <h3 class="text-lg font-semibold text-gray-900">Background</h3>
        <button @click="$emit('close')" class="text-gray-500 hover:text-gray-700">
          <XMarkIcon class="w-6 h-6" />
        </button>
      </div>

      <!-- Solid Colors -->
      <div>
        <h4 class="text-sm font-medium text-gray-700 mb-3">Solid Colors</h4>
        <div class="story-color-palette">
          <button
            v-for="color in solidColors"
            :key="color"
            @click="setBackground('color', color)"
            class="story-color-swatch"
            :style="{ backgroundColor: color }"
            :class="currentBackground.type === 'color' && currentBackground.value === color 
              ? 'ring-2 ring-blue-500 ring-offset-2' : ''"
          ></button>
        </div>
      </div>

      <!-- Gradients -->
      <div>
        <h4 class="text-sm font-medium text-gray-700 mb-3">Gradients</h4>
        <div class="grid grid-cols-2 gap-3">
          <button
            v-for="gradient in gradients"
            :key="gradient.name"
            @click="setBackground('gradient', gradient.value)"
            class="aspect-video rounded-lg border-2 transition-all duration-200"
            :style="{ background: gradient.value }"
            :class="currentBackground.type === 'gradient' && currentBackground.value === gradient.value 
              ? 'border-blue-500 ring-2 ring-blue-200' : 'border-gray-200'"
          >
            <span class="sr-only">{{ gradient.name }}</span>
          </button>
        </div>
      </div>

      <!-- Custom Color Picker -->
      <div>
        <h4 class="text-sm font-medium text-gray-700 mb-3">Custom Color</h4>
        <div class="flex items-center space-x-3">
          <input
            v-model="customColor"
            type="color"
            class="w-12 h-12 rounded-lg border border-gray-300 cursor-pointer"
            @change="setBackground('color', customColor)"
          />
          <button
            @click="setBackground('color', customColor)"
            class="flex-1 py-3 bg-gray-100 rounded-lg font-medium text-gray-700 active:bg-gray-200 transition-colors"
          >
            Use Custom Color
          </button>
        </div>
      </div>

      <!-- Image Upload -->
      <div>
        <h4 class="text-sm font-medium text-gray-700 mb-3">Image Background</h4>
        <button
          @click="uploadBackgroundImage"
          class="w-full py-4 bg-blue-600 text-white rounded-xl font-medium active:bg-blue-700 transition-colors flex items-center justify-center space-x-2"
        >
          <PhotoIcon class="w-5 h-5" />
          <span>Upload Image</span>
        </button>
      </div>

      <!-- Remove Background -->
      <button
        @click="setBackground('color', '#ffffff')"
        class="w-full py-3 bg-gray-100 text-gray-700 rounded-xl font-medium active:bg-gray-200 transition-colors"
      >
        Remove Background
      </button>
    </div>

    <!-- Hidden file input -->
    <input
      ref="fileInput"
      type="file"
      accept="image/*"
      @change="handleImageUpload"
      class="hidden"
    />
  </SwipePanel>
</template>

<script setup>
import { ref } from 'vue'
import { XMarkIcon, PhotoIcon } from '@heroicons/vue/24/outline'
import SwipePanel from './SwipePanel.vue'

const props = defineProps({
  isOpen: {
    type: Boolean,
    default: false
  },
  currentBackground: {
    type: Object,
    default: () => ({ type: 'color', value: '#ffffff' })
  }
})

const emit = defineEmits(['close', 'setBackground'])

const fileInput = ref(null)
const customColor = ref('#ffffff')

const solidColors = [
  '#ffffff', '#f8fafc', '#f1f5f9', '#e2e8f0',
  '#000000', '#1e293b', '#334155', '#475569',
  '#ef4444', '#f97316', '#f59e0b', '#eab308',
  '#84cc16', '#22c55e', '#10b981', '#14b8a6',
  '#06b6d4', '#0ea5e9', '#3b82f6', '#6366f1',
  '#8b5cf6', '#a855f7', '#d946ef', '#ec4899'
]

const gradients = [
  {
    name: 'Sunset',
    value: 'linear-gradient(45deg, #ff6b6b, #ffa726)'
  },
  {
    name: 'Ocean',
    value: 'linear-gradient(45deg, #42a5f5, #26c6da)'
  },
  {
    name: 'Forest',
    value: 'linear-gradient(45deg, #66bb6a, #8bc34a)'
  },
  {
    name: 'Lavender',
    value: 'linear-gradient(45deg, #ab47bc, #7e57c2)'
  },
  {
    name: 'Fire',
    value: 'linear-gradient(45deg, #ff5722, #ff9800)'
  },
  {
    name: 'Sky',
    value: 'linear-gradient(45deg, #03a9f4, #00bcd4)'
  },
  {
    name: 'Rose',
    value: 'linear-gradient(45deg, #e91e63, #f06292)'
  },
  {
    name: 'Mint',
    value: 'linear-gradient(45deg, #4caf50, #81c784)'
  }
]

const setBackground = (type, value) => {
  emit('setBackground', { type, value })
  if (type === 'color') {
    customColor.value = value
  }
}

const uploadBackgroundImage = () => {
  fileInput.value?.click()
}

const handleImageUpload = async (event) => {
  const file = event.target.files[0]
  if (!file) return

  try {
    // Create object URL for immediate preview
    const imageUrl = URL.createObjectURL(file)
    emit('setBackground', { 
      type: 'image', 
      value: imageUrl,
      file: file
    })
    
    // Reset file input
    event.target.value = ''
  } catch (error) {
    console.error('Failed to process background image:', error)
  }
}
</script>
