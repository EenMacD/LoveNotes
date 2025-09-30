<template>
  <SwipePanel :is-open="isOpen" @close="$emit('close')">
    <div class="space-y-6">
      <!-- Header -->
      <div class="flex items-center justify-between">
        <h3 class="text-lg font-semibold text-gray-900">Add Text</h3>
        <button @click="$emit('close')" class="text-gray-500 hover:text-gray-700">
          <XMarkIcon class="w-6 h-6" />
        </button>
      </div>

      <!-- Text Styles -->
      <div>
        <h4 class="text-sm font-medium text-gray-700 mb-3">Text Styles</h4>
        <div class="story-text-styles">
          <button
            v-for="style in textStyles"
            :key="style.name"
            @click="addTextWithStyle(style)"
            class="story-text-style"
            :style="{
              fontSize: style.fontSize + 'px',
              fontWeight: style.fontWeight,
              fontFamily: style.fontFamily,
              background: style.background,
              color: style.color
            }"
          >
            {{ style.preview }}
          </button>
        </div>
      </div>

      <!-- Font Families -->
      <div>
        <h4 class="text-sm font-medium text-gray-700 mb-3">Fonts</h4>
        <div class="grid grid-cols-1 gap-2">
          <button
            v-for="font in fontFamilies"
            :key="font.name"
            @click="currentFont = font.value"
            class="p-3 text-left rounded-lg border transition-all duration-200"
            :class="currentFont === font.value 
              ? 'border-blue-500 bg-blue-50' 
              : 'border-gray-200 hover:border-gray-300'"
            :style="{ fontFamily: font.value }"
          >
            {{ font.name }}
          </button>
        </div>
      </div>

      <!-- Colors -->
      <div>
        <h4 class="text-sm font-medium text-gray-700 mb-3">Text Colors</h4>
        <div class="story-color-palette">
          <button
            v-for="color in textColors"
            :key="color"
            @click="currentColor = color"
            class="story-color-swatch"
            :style="{ backgroundColor: color }"
            :class="currentColor === color ? 'ring-2 ring-blue-500 ring-offset-2' : ''"
          ></button>
        </div>
      </div>

      <!-- Add Custom Text Button -->
      <button
        @click="addCustomText"
        class="w-full py-4 bg-blue-600 text-white rounded-xl font-medium active:bg-blue-700 transition-colors"
      >
        Add Custom Text
      </button>
    </div>
  </SwipePanel>
</template>

<script setup>
import { ref } from 'vue'
import { XMarkIcon } from '@heroicons/vue/24/outline'
import SwipePanel from './SwipePanel.vue'

const props = defineProps({
  isOpen: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['close', 'addText'])

const currentFont = ref('Inter')
const currentColor = ref('#000000')

const textStyles = [
  {
    name: 'Classic',
    fontSize: 20,
    fontWeight: '400',
    fontFamily: 'Inter',
    color: '#000000',
    background: 'transparent',
    preview: 'Classic'
  },
  {
    name: 'Bold',
    fontSize: 24,
    fontWeight: '700',
    fontFamily: 'Inter',
    color: '#000000',
    background: 'transparent',
    preview: 'Bold'
  },
  {
    name: 'Neon',
    fontSize: 22,
    fontWeight: '600',
    fontFamily: 'Inter',
    color: '#000000',
    background: 'linear-gradient(45deg, #ff6b6b, #4ecdc4)',
    preview: 'Neon'
  },
  {
    name: 'Shadow',
    fontSize: 20,
    fontWeight: '500',
    fontFamily: 'Inter',
    color: '#ffffff',
    background: 'rgba(0, 0, 0, 0.7)',
    preview: 'Shadow'
  },
  {
    name: 'Outline',
    fontSize: 20,
    fontWeight: '600',
    fontFamily: 'Inter',
    color: 'transparent',
    background: 'transparent',
    preview: 'Outline'
  },
  {
    name: 'Typewriter',
    fontSize: 18,
    fontWeight: '400',
    fontFamily: 'Courier New',
    color: '#000000',
    background: 'transparent',
    preview: 'Typewriter'
  }
]

const fontFamilies = [
  { name: 'Inter', value: 'Inter' },
  { name: 'Helvetica', value: 'Helvetica Neue' },
  { name: 'Georgia', value: 'Georgia' },
  { name: 'Times', value: 'Times New Roman' },
  { name: 'Courier', value: 'Courier New' },
  { name: 'Comic Sans', value: 'Comic Sans MS' }
]

const textColors = [
  '#000000', '#ffffff', '#ef4444', '#f97316',
  '#f59e0b', '#eab308', '#84cc16', '#22c55e',
  '#10b981', '#14b8a6', '#06b6d4', '#0ea5e9',
  '#3b82f6', '#6366f1', '#8b5cf6', '#a855f7',
  '#d946ef', '#ec4899', '#f43f5e', '#64748b'
]

const addTextWithStyle = (style) => {
  emit('addText', {
    text: 'Tap to edit',
    style: {
      fontFamily: style.fontFamily,
      fontSize: style.fontSize,
      fontWeight: style.fontWeight,
      fill: style.color,
      backgroundColor: style.background
    }
  })
  emit('close')
}

const addCustomText = () => {
  emit('addText', {
    text: 'Tap to edit',
    style: {
      fontFamily: currentFont.value,
      fontSize: 20,
      fontWeight: '400',
      fill: currentColor.value
    }
  })
  emit('close')
}
</script>