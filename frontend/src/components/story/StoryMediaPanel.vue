<template>
  <SwipePanel :is-open="isOpen" @close="$emit('close')">
    <div class="space-y-6">
      <!-- Header -->
      <div class="flex items-center justify-between">
        <h3 class="text-lg font-semibold text-gray-900">Add Media</h3>
        <button @click="$emit('close')" class="text-gray-500 hover:text-gray-700">
          <XMarkIcon class="w-6 h-6" />
        </button>
      </div>

      <!-- Upload Options -->
      <div class="story-tool-grid">
        <button
          @click="uploadImage"
          class="story-tool-item"
        >
          <PhotoIcon class="w-8 h-8 text-gray-600 mb-2" />
          <span class="text-xs font-medium text-gray-700">Photo</span>
        </button>
        
        <button
          @click="uploadVideo"
          class="story-tool-item"
        >
          <VideoCameraIcon class="w-8 h-8 text-gray-600 mb-2" />
          <span class="text-xs font-medium text-gray-700">Video</span>
        </button>
        
        <button
          @click="openStickers"
          class="story-tool-item"
        >
          <FaceSmileIcon class="w-8 h-8 text-gray-600 mb-2" />
          <span class="text-xs font-medium text-gray-700">Stickers</span>
        </button>
        
        <button
          @click="openShapes"
          class="story-tool-item"
        >
          <Square3Stack3DIcon class="w-8 h-8 text-gray-600 mb-2" />
          <span class="text-xs font-medium text-gray-700">Shapes</span>
        </button>
      </div>

      <!-- Stickers (if sticker mode is active) -->
      <div v-if="showStickers">
        <h4 class="text-sm font-medium text-gray-700 mb-3">Stickers</h4>
        <div class="grid grid-cols-6 gap-3">
          <button
            v-for="sticker in stickers"
            :key="sticker.emoji"
            @click="addSticker(sticker)"
            class="aspect-square bg-gray-100 rounded-lg flex items-center justify-center text-2xl hover:bg-gray-200 transition-colors"
          >
            {{ sticker.emoji }}
          </button>
        </div>
      </div>

      <!-- Shapes (if shape mode is active) -->
      <div v-if="showShapes">
        <h4 class="text-sm font-medium text-gray-700 mb-3">Shapes</h4>
        <div class="grid grid-cols-4 gap-3">
          <button
            v-for="shape in shapes"
            :key="shape.type"
            @click="addShape(shape)"
            class="story-tool-item"
          >
            <component :is="shape.icon" class="w-6 h-6 text-gray-600 mb-1" />
            <span class="text-xs font-medium text-gray-700">{{ shape.name }}</span>
          </button>
        </div>
      </div>

      <!-- Recent Media -->
      <div v-if="recentMedia.length > 0">
        <h4 class="text-sm font-medium text-gray-700 mb-3">Recent</h4>
        <div class="grid grid-cols-3 gap-2">
          <button
            v-for="media in recentMedia"
            :key="media.id"
            @click="addMediaToCanvas(media)"
            class="aspect-square bg-gray-100 rounded-lg overflow-hidden"
          >
            <img 
              :src="media.thumbnail" 
              :alt="media.name"
              class="w-full h-full object-cover"
            />
          </button>
        </div>
      </div>
    </div>

    <!-- Hidden file inputs -->
    <input
      ref="imageInput"
      type="file"
      accept="image/*"
      @change="handleImageUpload"
      class="hidden"
    />
    <input
      ref="videoInput"
      type="file"
      accept="video/*"
      @change="handleVideoUpload"
      class="hidden"
    />
  </SwipePanel>
</template>

<script setup>
import { ref } from 'vue'
import { 
  XMarkIcon, 
  PhotoIcon, 
  VideoCameraIcon, 
  FaceSmileIcon,
  Square3Stack3DIcon,
  RectangleGroupIcon,
  EllipsisHorizontalIcon,
  StarIcon,
  HeartIcon
} from '@heroicons/vue/24/outline'
import SwipePanel from './SwipePanel.vue'

const props = defineProps({
  isOpen: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['close', 'addMedia', 'addSticker', 'addShape'])

const imageInput = ref(null)
const videoInput = ref(null)
const showStickers = ref(false)
const showShapes = ref(false)
const recentMedia = ref([])

const stickers = [
  { emoji: '😀', name: 'Happy' },
  { emoji: '😍', name: 'Love' },
  { emoji: '🤔', name: 'Think' },
  { emoji: '😂', name: 'Laugh' },
  { emoji: '🔥', name: 'Fire' },
  { emoji: '💯', name: 'Perfect' },
  { emoji: '✨', name: 'Sparkles' },
  { emoji: '❤️', name: 'Heart' },
  { emoji: '👑', name: 'Crown' },
  { emoji: '🎉', name: 'Party' },
  { emoji: '🌟', name: 'Star' },
  { emoji: '💎', name: 'Diamond' }
]

const shapes = [
  { type: 'rectangle', name: 'Rectangle', icon: RectangleGroupIcon },
  { type: 'circle', name: 'Circle', icon: EllipsisHorizontalIcon },
  { type: 'star', name: 'Star', icon: StarIcon },
  { type: 'heart', name: 'Heart', icon: HeartIcon }
]

const uploadImage = () => {
  imageInput.value?.click()
}

const uploadVideo = () => {
  videoInput.value?.click()
}

const openStickers = () => {
  showStickers.value = !showStickers.value
  showShapes.value = false
}

const openShapes = () => {
  showShapes.value = !showShapes.value
  showStickers.value = false
}

const handleImageUpload = async (event) => {
  const file = event.target.files[0]
  if (!file) return

  try {
    const imageUrl = URL.createObjectURL(file)
    emit('addMedia', {
      type: 'image',
      file: file,
      url: imageUrl,
      name: file.name
    })
    
    // Add to recent media
    recentMedia.value.unshift({
      id: Date.now(),
      type: 'image',
      thumbnail: imageUrl,
      name: file.name,
      file: file
    })
    
    // Keep only last 6 items
    if (recentMedia.value.length > 6) {
      recentMedia.value = recentMedia.value.slice(0, 6)
    }
    
    event.target.value = ''
    emit('close')
  } catch (error) {
    console.error('Failed to upload image:', error)
  }
}

const handleVideoUpload = async (event) => {
  const file = event.target.files[0]
  if (!file) return

  try {
    const videoUrl = URL.createObjectURL(file)
    emit('addMedia', {
      type: 'video',
      file: file,
      url: videoUrl,
      name: file.name
    })
    
    event.target.value = ''
    emit('close')
  } catch (error) {
    console.error('Failed to upload video:', error)
  }
}

const addSticker = (sticker) => {
  emit('addSticker', {
    emoji: sticker.emoji,
    name: sticker.name
  })
  emit('close')
}

const addShape = (shape) => {
  emit('addShape', {
    type: shape.type,
    name: shape.name
  })
  emit('close')
}

const addMediaToCanvas = (media) => {
  emit('addMedia', media)
  emit('close')
}
</script>
