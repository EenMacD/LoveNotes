<template>
  <div class="min-h-screen bg-gradient-to-br from-green-50 to-primary-50 flex items-center justify-center">
    <div class="max-w-md w-full mx-4">
      <!-- Success Card -->
      <div class="bg-white rounded-2xl shadow-xl p-8 text-center">
        <!-- Success Icon -->
        <div class="w-20 h-20 bg-green-100 rounded-full flex items-center justify-center mx-auto mb-6">
          <CheckCircleIcon class="w-12 h-12 text-green-600" />
        </div>

        <!-- Title -->
        <h1 class="text-2xl font-bold text-gray-900 mb-2">Card Minted Successfully!</h1>
        <p class="text-gray-600 mb-8">
          Your beautiful gift card is now ready to share. The recipient can scan the barcode to view and download it.
        </p>

        <!-- Barcode Display -->
        <div class="bg-gray-50 rounded-lg p-4 mb-6">
          <div class="flex items-center justify-center space-x-3">
            <QrCodeIcon class="w-6 h-6 text-gray-500" />
            <code class="text-lg font-mono font-semibold text-gray-900">{{ barcode }}</code>
            <button @click="copyBarcode" class="p-1 hover:bg-gray-200 rounded transition-colors">
              <ClipboardIcon class="w-5 h-5 text-gray-500" />
            </button>
          </div>
        </div>

        <!-- Features -->
        <div class="space-y-3 mb-8 text-left">
          <div class="flex items-start space-x-3">
            <div class="w-2 h-2 bg-green-500 rounded-full mt-2"></div>
            <div>
              <p class="text-sm font-medium text-gray-900">Ready to Share</p>
              <p class="text-xs text-gray-600">Give this barcode to your recipient</p>
            </div>
          </div>
          <div class="flex items-start space-x-3">
            <div class="w-2 h-2 bg-green-500 rounded-full mt-2"></div>
            <div>
              <p class="text-sm font-medium text-gray-900">One-Time Download</p>
              <p class="text-xs text-gray-600">Recipient can download the card once</p>
            </div>
          </div>
          <div class="flex items-start space-x-3">
            <div class="w-2 h-2 bg-green-500 rounded-full mt-2"></div>
            <div>
              <p class="text-sm font-medium text-gray-900">30-Day Hosting</p>
              <p class="text-xs text-gray-600">Available until {{ expiryDate }}</p>
            </div>
          </div>
        </div>

        <!-- Actions -->
        <div class="space-y-3">
          <button @click="viewCard" class="btn-primary w-full">
            <EyeIcon class="w-4 h-4 mr-2" />
            Preview Card
          </button>
          <div class="grid grid-cols-2 gap-3">
            <button @click="shareCard" class="btn-secondary">
              <ShareIcon class="w-4 h-4 mr-2" />
              Share
            </button>
            <button @click="createNew" class="btn-secondary">
              <PlusIcon class="w-4 h-4 mr-2" />
              Create New
            </button>
          </div>
        </div>
      </div>

      <!-- Tips -->
      <div class="mt-6 bg-white/80 backdrop-blur rounded-xl p-4">
        <h3 class="text-sm font-semibold text-gray-900 mb-2">💡 Tips for Sharing</h3>
        <ul class="text-xs text-gray-600 space-y-1">
          <li>• Print the barcode or share it digitally</li>
          <li>• Recipients can scan with any QR code reader</li>
          <li>• The card expires automatically after 30 days</li>
          <li>• Keep this page open to track downloads</li>
        </ul>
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

    <!-- Confetti Effect -->
    <div v-if="showConfetti" class="fixed inset-0 pointer-events-none">
      <div
        v-for="i in 50"
        :key="i"
        class="absolute animate-bounce"
        :style="{
          left: Math.random() * 100 + '%',
          top: Math.random() * 100 + '%',
          animationDelay: Math.random() * 2 + 's',
          animationDuration: (Math.random() * 1 + 1) + 's'
        }"
      >
        <div
          class="w-2 h-2 rounded"
          :style="{
            backgroundColor: confettiColors[Math.floor(Math.random() * confettiColors.length)]
          }"
        ></div>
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
  CheckCircleIcon,
  QrCodeIcon,
  ClipboardIcon,
  EyeIcon,
  ShareIcon,
  PlusIcon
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
const showToast = ref(false)
const toastMessage = ref('')
const showConfetti = ref(false)
const mintData = ref(null)

// Confetti colors
const confettiColors = [
  '#f59e0b', '#10b981', '#3b82f6', '#8b5cf6', '#ec4899', '#ef4444'
]

// Computed
const expiryDate = computed(() => {
  const date = new Date()
  date.setDate(date.getDate() + 30)
  return date.toLocaleDateString('en-US', {
    month: 'short',
    day: 'numeric',
    year: 'numeric'
  })
})

onMounted(async () => {
  // Show confetti effect
  showConfetti.value = true
  setTimeout(() => {
    showConfetti.value = false
  }, 3000)

  // Load mint data
  await loadMintData()
})

const loadMintData = async () => {
  try {
    const response = await cardAPI.get(props.barcode)
    // Keep a consistent shape for any future UI use
    mintData.value = response?.card || null
  } catch (error) {
    console.error('Failed to load mint data:', error)
  }
}

const copyBarcode = async () => {
  try {
    await navigator.clipboard.writeText(props.barcode)
    showToastMessage('Barcode copied to clipboard!')
  } catch (err) {
    // Fallback for older browsers
    const textArea = document.createElement('textarea')
    textArea.value = props.barcode
    document.body.appendChild(textArea)
    textArea.select()
    document.execCommand('copy')
    document.body.removeChild(textArea)
    showToastMessage('Barcode copied to clipboard!')
  }
}

const viewCard = () => {
  router.push(`/view/${props.barcode}`)
}

const shareCard = async () => {
  const url = `${window.location.origin}/view/${props.barcode}`
  
  if (navigator.share) {
    try {
      await navigator.share({
        title: 'Beautiful Gift Card',
        text: 'I created a special gift card for you! Scan the code to view it.',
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

const createNew = () => {
  router.push('/scan')
}

const copyToClipboard = async (text) => {
  try {
    await navigator.clipboard.writeText(text)
    showToastMessage('Link copied to clipboard!')
  } catch (err) {
    console.error('Failed to copy:', err)
  }
}

const showToastMessage = (message) => {
  toastMessage.value = message
  showToast.value = true
  setTimeout(() => {
    showToast.value = false
  }, 3000)
}
</script>



