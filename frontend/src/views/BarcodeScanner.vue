<template>
  <div class="min-h-screen bg-gray-50">
    <!-- Header -->
    <div class="bg-white shadow-sm">
      <div class="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8 py-4">
        <div class="flex items-center justify-between">
          <button @click="$router.push('/')" class="flex items-center text-gray-600 hover:text-gray-900">
            <ArrowLeftIcon class="w-5 h-5 mr-2" />
            Back to Home
          </button>
          <h1 class="text-xl font-semibold text-gray-900">Scan Barcode</h1>
          <div class="w-20"></div> <!-- Spacer for centering -->
        </div>
      </div>
    </div>

    <div class="max-w-4xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <!-- Instructions -->
      <div class="text-center mb-8">
        <QrCodeIcon class="w-16 h-16 text-primary-600 mx-auto mb-4" />
        <h2 class="text-2xl font-bold text-gray-900 mb-4">Scan Your Gift Card Barcode</h2>
        <p class="text-gray-600 max-w-2xl mx-auto">
          Position the barcode within the frame below. The scanner will automatically detect and process your barcode.
        </p>
      </div>

      <!-- Scanner Interface -->
      <div class="max-w-md mx-auto">
        <!-- Camera View -->
        <div v-if="!manualMode" class="card">
          <div class="relative bg-gray-900 rounded-lg overflow-hidden" style="aspect-ratio: 1;">
            <video
              ref="videoElement"
              class="w-full h-full object-cover"
              autoplay
              muted
              playsinline
            ></video>
            
            <!-- Overlay Frame -->
            <div class="absolute inset-0 flex items-center justify-center">
              <div class="w-64 h-40 border-2 border-primary-400 rounded-lg relative">
                <div class="absolute top-0 left-0 w-6 h-6 border-t-4 border-l-4 border-primary-400"></div>
                <div class="absolute top-0 right-0 w-6 h-6 border-t-4 border-r-4 border-primary-400"></div>
                <div class="absolute bottom-0 left-0 w-6 h-6 border-b-4 border-l-4 border-primary-400"></div>
                <div class="absolute bottom-0 right-0 w-6 h-6 border-b-4 border-r-4 border-primary-400"></div>
              </div>
            </div>

            <!-- Loading indicator -->
            <div v-if="scanning" class="absolute inset-0 bg-black bg-opacity-50 flex items-center justify-center">
              <div class="text-white text-center">
                <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-white mx-auto mb-2"></div>
                <p>Scanning...</p>
              </div>
            </div>
          </div>

          <!-- Camera Controls -->
          <div class="flex justify-center mt-4 space-x-4">
            <button 
              @click="toggleManualMode"
              class="btn-secondary"
            >
              Enter Manually
            </button>
            <button 
              v-if="!cameraActive"
              @click="startCamera"
              class="btn-primary"
            >
              <CameraIcon class="w-4 h-4 mr-2" />
              Start Camera
            </button>
            <button 
              v-else
              @click="stopCamera"
              class="btn-secondary"
            >
              <XMarkIcon class="w-4 h-4 mr-2" />
              Stop Camera
            </button>
          </div>
        </div>

        <!-- Manual Input Mode -->
        <div v-else class="card">
          <div class="text-center mb-6">
            <DocumentTextIcon class="w-12 h-12 text-gray-400 mx-auto mb-3" />
            <h3 class="text-lg font-semibold text-gray-900 mb-2">Manual Entry</h3>
            <p class="text-gray-600">Enter your barcode manually if scanning isn't working</p>
          </div>

          <form @submit.prevent="handleManualSubmit">
            <div class="mb-4">
              <label for="barcode" class="block text-sm font-medium text-gray-700 mb-2">
                Barcode Number
              </label>
              <input
                id="barcode"
                v-model="manualBarcode"
                type="text"
                placeholder="Enter barcode number..."
                class="input-field"
                :disabled="processing"
              />
            </div>
            <div class="flex space-x-3">
              <button
                type="button"
                @click="toggleManualMode"
                class="btn-secondary flex-1"
                :disabled="processing"
              >
                <CameraIcon class="w-4 h-4 mr-2" />
                Use Camera
              </button>
              <button
                type="submit"
                class="btn-primary flex-1"
                :disabled="!manualBarcode.trim() || processing"
              >
                <span v-if="processing" class="flex items-center justify-center">
                  <div class="animate-spin rounded-full h-4 w-4 border-b-2 border-white mr-2"></div>
                  Processing...
                </span>
                <span v-else>Continue</span>
              </button>
            </div>
          </form>
        </div>

        <!-- Error Display -->
        <div v-if="error" class="mt-4 p-4 bg-red-50 border border-red-200 rounded-lg">
          <div class="flex">
            <ExclamationTriangleIcon class="w-5 h-5 text-red-400 mr-2 mt-0.5" />
            <div>
              <h3 class="text-sm font-medium text-red-800">Error</h3>
              <p class="text-sm text-red-700 mt-1">{{ error }}</p>
            </div>
          </div>
        </div>

        <!-- Recent Scans -->
        <div v-if="recentScans.length > 0" class="mt-8">
          <h3 class="text-lg font-semibold text-gray-900 mb-4">Recent Scans</h3>
          <div class="space-y-2">
            <button
              v-for="scan in recentScans"
              :key="scan.code"
              @click="processBarcode(scan.code)"
              class="w-full p-3 text-left bg-gray-50 hover:bg-gray-100 rounded-lg transition-colors duration-200"
            >
              <div class="flex items-center justify-between">
                <div>
                  <p class="font-medium text-gray-900">{{ scan.code }}</p>
                  <p class="text-sm text-gray-500">{{ formatDate(scan.timestamp) }}</p>
                </div>
                <ArrowRightIcon class="w-4 h-4 text-gray-400" />
              </div>
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAppStore } from '@/stores'
import { barcodeAPI } from '@/utils/api'
import QrScanner from 'qr-scanner'
import {
  QrCodeIcon,
  CameraIcon,
  DocumentTextIcon,
  XMarkIcon,
  ArrowLeftIcon,
  ArrowRightIcon,
  ExclamationTriangleIcon
} from '@heroicons/vue/24/outline'

const router = useRouter()
const appStore = useAppStore()

// Refs
const videoElement = ref(null)
const manualBarcode = ref('')
const manualMode = ref(false)
const cameraActive = ref(false)
const scanning = ref(false)
const processing = ref(false)
const error = ref(null)
const recentScans = ref([])

// QR Scanner instance
let qrScanner = null

onMounted(() => {
  loadRecentScans()
  if (!manualMode.value) {
    startCamera()
  }
})

onUnmounted(() => {
  stopCamera()
})

const loadRecentScans = () => {
  const saved = localStorage.getItem('recent_scans')
  if (saved) {
    recentScans.value = JSON.parse(saved).slice(0, 3) // Keep only last 3
  }
}

const saveRecentScan = (code) => {
  const scan = { code, timestamp: Date.now() }
  const filtered = recentScans.value.filter(s => s.code !== code)
  recentScans.value = [scan, ...filtered].slice(0, 3)
  localStorage.setItem('recent_scans', JSON.stringify(recentScans.value))
}

const startCamera = async () => {
  try {
    error.value = null
    scanning.value = true
    
    if (!videoElement.value) {
      throw new Error('Video element not found')
    }

    // Create QR Scanner
    qrScanner = new QrScanner(
      videoElement.value,
      (result) => {
        processBarcode(result.data)
      },
      {
        highlightScanRegion: false,
        highlightCodeOutline: false,
      }
    )

    await qrScanner.start()
    cameraActive.value = true
    scanning.value = false
  } catch (err) {
    console.error('Camera error:', err)
    error.value = 'Failed to access camera. Please check permissions or try manual entry.'
    scanning.value = false
    cameraActive.value = false
  }
}

const stopCamera = () => {
  if (qrScanner) {
    qrScanner.destroy()
    qrScanner = null
  }
  cameraActive.value = false
  scanning.value = false
}

const toggleManualMode = () => {
  manualMode.value = !manualMode.value
  if (manualMode.value) {
    stopCamera()
  } else {
    startCamera()
  }
  error.value = null
}

const handleManualSubmit = () => {
  if (manualBarcode.value.trim()) {
    processBarcode(manualBarcode.value.trim())
  }
}

const processBarcode = async (code) => {
  if (processing.value) return
  
  try {
    processing.value = true
    error.value = null
    
    // Validate barcode format (basic validation)
    if (!code || code.length < 8) {
      throw new Error('Invalid barcode format')
    }

    appStore.setLoading(true)
    
    // Validate barcode with backend
    const response = await barcodeAPI.validate(code)
    
    if (response.valid) {
      // Save to recent scans
      saveRecentScan(code)
      
      // Set context and redirect
      appStore.setBarcodeContext(code)
      
      if (response.minted) {
        // Already minted - go to viewer
        router.push(`/view/${code}`)
      } else {
        // Not minted - go to designer
        router.push(`/design/${code}`)
      }
    } else {
      throw new Error(response.message || 'Invalid or expired barcode')
    }
  } catch (err) {
    console.error('Barcode processing error:', err)
    error.value = err.message || 'Failed to process barcode'
  } finally {
    processing.value = false
    appStore.setLoading(false)
  }
}

const formatDate = (timestamp) => {
  return new Date(timestamp).toLocaleDateString('en-US', {
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit'
  })
}
</script>




