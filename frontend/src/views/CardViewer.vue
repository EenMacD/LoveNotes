<template>
  <div class="min-h-screen bg-gray-50">
    <!-- Header -->
    <div class="bg-white shadow-sm">
      <div class="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8 py-4">
        <div class="flex items-center justify-between">
          <div class="flex items-center space-x-3">
            <h1 class="text-xl font-semibold text-gray-900">Gift Card</h1>
            <span class="px-2 py-1 bg-green-100 text-green-800 text-xs font-medium rounded">
              Minted
            </span>
          </div>
          <button @click="$router.push('/')" class="btn-secondary">
            <HomeIcon class="w-4 h-4 mr-2" />
            Home
          </button>
        </div>
      </div>
    </div>

    <div class="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <!-- Loading State -->
      <div v-if="loading" class="flex items-center justify-center py-20">
        <div class="text-center">
          <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600 mx-auto mb-4"></div>
          <p class="text-gray-600">Loading your card...</p>
        </div>
      </div>

      <!-- Error State -->
      <div v-else-if="error" class="text-center py-20">
        <div class="bg-red-50 border border-red-200 rounded-lg p-8 max-w-md mx-auto">
          <ExclamationTriangleIcon class="w-12 h-12 text-red-400 mx-auto mb-4" />
          <h2 class="text-lg font-semibold text-red-800 mb-2">Card Not Found</h2>
          <p class="text-red-700 mb-6">{{ error }}</p>
          <button @click="$router.push('/scan')" class="btn-primary">
            Scan Another Code
          </button>
        </div>
      </div>

      <!-- Card Display -->
      <div v-else-if="cardData" class="space-y-8">
        <!-- Card Preview -->
        <div class="text-center">
          <div class="inline-block bg-white rounded-2xl shadow-xl p-8">
            <div 
              class="relative bg-gradient-to-br from-gray-50 to-gray-100 rounded-xl overflow-hidden"
              :style="{
                width: `${displayWidth}px`,
                height: `${displayHeight}px`,
                maxWidth: '100%'
              }"
            >
              <!-- Render Card Content -->
              <div
                v-if="cardData.preview_url"
                class="w-full h-full flex items-center justify-center"
              >
                <img
                  :src="cardData.preview_url"
                  :alt="'Gift card'"
                  class="max-w-full max-h-full object-contain rounded-lg"
                  @error="imageError = true"
                />
              </div>
              
              <!-- Fallback if image fails -->
              <div v-else-if="imageError || !cardData.preview_url" class="w-full h-full flex items-center justify-center">
                <div class="text-center text-gray-500">
                  <HeartIcon class="w-16 h-16 mx-auto mb-4" />
                  <p class="text-lg font-medium">Beautiful Gift Card</p>
                  <p class="text-sm">Created with Love</p>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Card Information -->
        <div class="bg-white rounded-xl shadow-sm p-6">
          <div class="grid md:grid-cols-3 gap-6">
            <div class="text-center">
              <CalendarIcon class="w-8 h-8 text-gray-400 mx-auto mb-2" />
              <h3 class="text-sm font-medium text-gray-900">Created</h3>
              <p class="text-sm text-gray-600">{{ formatDate(cardData.created_at) }}</p>
            </div>
            <div class="text-center">
              <ClockIcon class="w-8 h-8 text-gray-400 mx-auto mb-2" />
              <h3 class="text-sm font-medium text-gray-900">Expires</h3>
              <p class="text-sm text-gray-600">{{ formatDate(cardData.expires_at) }}</p>
            </div>
            <div class="text-center">
              <ArrowDownTrayIcon class="w-8 h-8 text-gray-400 mx-auto mb-2" />
              <h3 class="text-sm font-medium text-gray-900">Downloads</h3>
              <p class="text-sm text-gray-600">
                {{ cardData.download_count }}/{{ cardData.max_downloads }}
              </p>
            </div>
          </div>
        </div>

        <!-- Download Section -->
        <div class="bg-white rounded-xl shadow-sm p-6">
          <div class="text-center">
            <h2 class="text-xl font-semibold text-gray-900 mb-4">Download Your Card</h2>
            
            <div v-if="canDownload" class="space-y-4">
              <p class="text-gray-600">
                Save this beautiful card to your device. You can download it 
                <strong>{{ remainingDownloads }}</strong> more time{{ remainingDownloads !== 1 ? 's' : '' }}.
              </p>
              
              <button
                @click="downloadCard"
                :disabled="downloading"
                class="btn-primary text-lg px-8 py-3"
              >
                <span v-if="downloading" class="flex items-center justify-center">
                  <div class="animate-spin rounded-full h-5 w-5 border-b-2 border-white mr-3"></div>
                  Preparing Download...
                </span>
                <span v-else class="flex items-center justify-center">
                  <ArrowDownTrayIcon class="w-5 h-5 mr-3" />
                  Download Card
                </span>
              </button>
              
              <p class="text-sm text-gray-500">
                High-quality PNG format • {{ Math.round(displayWidth * displayHeight / 1024) }}KB
              </p>
            </div>
            
            <div v-else class="py-8">
              <div class="bg-gray-100 rounded-lg p-8">
                <CheckCircleIcon class="w-12 h-12 text-green-500 mx-auto mb-4" />
                <h3 class="text-lg font-semibold text-gray-900 mb-2">Download Complete</h3>
                <p class="text-gray-600">
                  This card has already been downloaded the maximum number of times.
                  You can still view it here anytime before it expires.
                </p>
              </div>
            </div>
          </div>
        </div>

        <!-- Share Section -->
        <div class="bg-gradient-to-r from-primary-50 to-secondary-50 rounded-xl p-6">
          <div class="text-center">
            <h2 class="text-lg font-semibold text-gray-900 mb-3">Share This Moment</h2>
            <p class="text-gray-600 mb-4">
              This card will be available for viewing until {{ formatDate(cardData.expires_at) }}
            </p>
            
            <div class="flex justify-center space-x-4">
              <button @click="shareCard" class="btn-secondary">
                <ShareIcon class="w-4 h-4 mr-2" />
                Share Link
              </button>
              <button @click="copyBarcode" class="btn-secondary">
                <ClipboardIcon class="w-4 h-4 mr-2" />
                Copy Barcode
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Success Toast -->
    <div
      v-if="showToast"
      class="fixed bottom-4 right-4 bg-green-600 text-white px-6 py-3 rounded-lg shadow-lg transition-all duration-300"
    >
      <div class="flex items-center">
        <CheckCircleIcon class="w-5 h-5 mr-2" />
        {{ toastMessage }}
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useAppStore } from '@/stores'
import { cardAPI } from '@/utils/api'
import {
  HomeIcon,
  ExclamationTriangleIcon,
  HeartIcon,
  CalendarIcon,
  ClockIcon,
  ArrowDownTrayIcon,
  CheckCircleIcon,
  ShareIcon,
  ClipboardIcon
} from '@heroicons/vue/24/outline'

const router = useRouter()
const appStore = useAppStore()

// Props
const props = defineProps({
  barcode: {
    type: String,
    required: true
  }
})

// State
const loading = ref(true)
const error = ref(null)
const cardData = ref(null)
const downloading = ref(false)
const imageError = ref(false)
const showToast = ref(false)
const toastMessage = ref('')

// Computed
const displayWidth = computed(() => {
  if (!cardData.value) return 400
  const baseWidth = 300
  const aspectRatio = cardData.value.dimensions?.width / cardData.value.dimensions?.height || 2/3
  return Math.min(baseWidth, window.innerWidth - 100)
})

const displayHeight = computed(() => {
  if (!cardData.value) return 600
  const aspectRatio = cardData.value.dimensions?.width / cardData.value.dimensions?.height || 2/3
  return displayWidth.value / aspectRatio
})

const canDownload = computed(() => {
  if (!cardData.value) return false
  return cardData.value.download_count < cardData.value.max_downloads
})

const remainingDownloads = computed(() => {
  if (!cardData.value) return 0
  return cardData.value.max_downloads - cardData.value.download_count
})

onMounted(() => {
  loadCard()
})

const loadCard = async () => {
  try {
    loading.value = true
    error.value = null
    
    const response = await cardAPI.get(props.barcode)
    
    if (response.card) {
      cardData.value = response.card
    } else {
      throw new Error('Card not found or has expired')
    }
  } catch (err) {
    console.error('Failed to load card:', err)
    error.value = err.message || 'Failed to load card'
  } finally {
    loading.value = false
  }
}

const downloadCard = async () => {
  if (downloading.value || !canDownload.value) return
  
  try {
    downloading.value = true
    
    const response = await cardAPI.download(props.barcode)
    
    if (response.download_url) {
      // Create download link
      const link = document.createElement('a')
      link.href = response.download_url
      link.download = `gift-card-${props.barcode}.png`
      document.body.appendChild(link)
      link.click()
      document.body.removeChild(link)
      
      // Update download count
      cardData.value.download_count += 1
      
      showToastMessage('Card downloaded successfully!')
    } else {
      throw new Error('Download URL not available')
    }
  } catch (err) {
    console.error('Failed to download card:', err)
    appStore.setError('Failed to download card: ' + err.message)
  } finally {
    downloading.value = false
  }
}

const shareCard = async () => {
  const url = window.location.href
  
  if (navigator.share) {
    try {
      await navigator.share({
        title: 'Beautiful Gift Card',
        text: 'Check out this beautiful gift card created just for you!',
        url: url
      })
    } catch (err) {
      if (err.name !== 'AbortError') {
        copyToClipboard(url)
      }
    }
  } else {
    copyToClipboard(url)
  }
}

const copyBarcode = () => {
  copyToClipboard(props.barcode)
}

const copyToClipboard = async (text) => {
  try {
    await navigator.clipboard.writeText(text)
    showToastMessage('Copied to clipboard!')
  } catch (err) {
    // Fallback for older browsers
    const textArea = document.createElement('textarea')
    textArea.value = text
    document.body.appendChild(textArea)
    textArea.select()
    document.execCommand('copy')
    document.body.removeChild(textArea)
    showToastMessage('Copied to clipboard!')
  }
}

const showToastMessage = (message) => {
  toastMessage.value = message
  showToast.value = true
  setTimeout(() => {
    showToast.value = false
  }, 3000)
}

const formatDate = (dateString) => {
  return new Date(dateString).toLocaleDateString('en-US', {
    year: 'numeric',
    month: 'long',
    day: 'numeric'
  })
}
</script>




