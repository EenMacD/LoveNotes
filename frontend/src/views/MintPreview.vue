<template>
  <div class="min-h-screen bg-gradient-to-br from-gray-50 to-primary-50 flex flex-col">
    <div class="max-w-md w-full mx-auto flex-1 flex flex-col px-4 py-6">
      <!-- Header -->
      <div class="mb-4 flex items-center justify-between">
        <div class="flex items-center space-x-2 text-gray-600">
          <QrCodeIcon class="w-4 h-4" />
          <span class="text-sm">{{ barcode }}</span>
        </div>
        <button @click="goBack" class="btn-secondary py-1 px-3 text-sm">Back</button>
      </div>

      <!-- Preview Area -->
      <div class="bg-white rounded-2xl shadow-xl p-4 flex-1 flex flex-col">
        <h1 class="text-lg font-semibold text-gray-900 mb-3">Preview Card</h1>
        <div class="relative flex-1 rounded-lg border border-gray-200 bg-gray-50 flex items-center justify-center overflow-hidden">
          <div v-if="loading" class="text-gray-400 text-sm flex items-center">
            <div class="animate-spin rounded-full h-4 w-4 border-2 border-gray-300 border-t-gray-500 mr-2"></div>
            Loading preview...
          </div>
          <template v-else>
            <img
              v-if="currentPreview"
              :src="currentPreview"
              alt="Card preview"
              class="max-w-full max-h-full object-contain"
            />
            <div v-else class="text-gray-400 text-center">
              <DocumentIcon class="w-12 h-12 mx-auto mb-2" />
              <p class="text-sm">No preview available</p>
            </div>

            <!-- Navigation (only if multiple pages) -->
            <button
              v-if="hasMultiplePages"
              @click="prevPage"
              class="absolute left-2 top-1/2 -translate-y-1/2 bg-white/80 hover:bg-white text-gray-700 rounded-full w-9 h-9 flex items-center justify-center shadow"
              aria-label="Previous page"
            >
              <ChevronLeftIcon class="w-5 h-5" />
            </button>
            <button
              v-if="hasMultiplePages"
              @click="nextPage"
              class="absolute right-2 top-1/2 -translate-y-1/2 bg-white/80 hover:bg-white text-gray-700 rounded-full w-9 h-9 flex items-center justify-center shadow"
              aria-label="Next page"
            >
              <ChevronRightIcon class="w-5 h-5" />
            </button>
            <div v-if="hasMultiplePages" class="absolute bottom-2 left-1/2 -translate-x-1/2 text-xs text-gray-600 bg-white/80 px-2 py-0.5 rounded">
              Page {{ currentPage + 1 }} of {{ pages.length }}
            </div>
          </template>
        </div>
      </div>
    </div>

    <!-- Sticky Footer -->
    <div class="bg-white border-t border-gray-200 px-4 py-4">
      <div class="max-w-md mx-auto">
        <div class="grid grid-cols-1 gap-3">
          <button
            @click="mintCard"
            class="btn-primary w-full"
            :disabled="minting || loading || alreadyMinted"
          >
            <span v-if="minting" class="flex items-center justify-center">
              <div class="animate-spin rounded-full h-4 w-4 border-b-2 border-white mr-2"></div>
              Minting...
            </span>
            <span v-else class="flex items-center justify-center">
              <SparklesIcon class="w-4 h-4 mr-2" />
              Mint Your Card
            </span>
          </button>
          <button
            v-if="currentPreview"
            @click="downloadCurrent"
            class="btn-secondary w-full"
          >
            Download Preview (PNG)
          </button>
        </div>
        <p v-if="alreadyMinted" class="mt-2 text-xs text-amber-600 text-center">
          This card is already minted.
        </p>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAppStore, useDesignStore } from '@/stores'
import { mintAPI, designAPI } from '@/utils/api'
import {
  SparklesIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  DocumentIcon,
  QrCodeIcon
} from '@heroicons/vue/24/outline'

const route = useRoute()
const router = useRouter()
const appStore = useAppStore()
const designStore = useDesignStore()

const props = defineProps({
  barcode: {
    type: String,
    required: true
  }
})

const barcode = props.barcode
const minting = ref(false)
const loading = ref(true)
const pages = ref([])
const currentPage = ref(0)

const alreadyMinted = computed(() => appStore.isMinted || !!designStore.designData?.metadata?.minted)
const hasMultiplePages = computed(() => pages.value.length > 1)
const currentPreview = computed(() => pages.value[currentPage.value] || null)

const designId = computed(() => route.query.designId || designStore.designData?.id)

const preload = (url) => new Promise((resolve) => {
  if (!url) return resolve(false)
  const img = new Image()
  img.onload = () => resolve(true)
  img.onerror = () => resolve(false)
  img.src = url
})

const loadPreview = async () => {
  try {
    // If we already have a client preview visible, don’t block UI with spinner
    if (!pages.value.length) loading.value = true
    const id = designId.value
    if (!id) throw new Error('Missing design ID')
    const res = await mintAPI.getPreview(id)
    const arr = Array.isArray(res?.pages) && res.pages.length > 0
      ? res.pages
      : (res?.preview_url ? [res.preview_url] : [])
    // Only replace existing preview if the server returned an image that actually loads
    if (arr && arr.length > 0) {
      const ok = await preload(arr[0])
      if (ok) {
        pages.value = arr
        currentPage.value = 0
      }
    }
  } catch (err) {
    console.error('Failed to load preview:', err)
    // Keep existing client-side preview if present; otherwise set from store
    if (!pages.value.length && appStore.previewDataUrl) {
      pages.value = [appStore.previewDataUrl]
      currentPage.value = 0
    } else if (!pages.value.length) {
      appStore.setError('Failed to load preview')
      pages.value = []
    }
  } finally {
    loading.value = false
  }
}

const ensureDesignLoaded = async () => {
  if (designId.value) return
  try {
    const resp = await designAPI.get(barcode)
    if (resp?.design?.id) {
      designStore.loadDesign(resp.design)
    }
  } catch (_) {
    // ignore; handled by callers
  }
}

const nextPage = () => {
  if (!hasMultiplePages.value) return
  currentPage.value = (currentPage.value + 1) % pages.value.length
}

const prevPage = () => {
  if (!hasMultiplePages.value) return
  currentPage.value = (currentPage.value - 1 + pages.value.length) % pages.value.length
}

const mintCard = async () => {
  if (minting.value || alreadyMinted.value) return
  try {
    minting.value = true
    const id = designId.value
    if (!id) throw new Error('Missing design ID')
    await mintAPI.mint(id)
    appStore.setMinted(true)
    const data = designStore.exportDesign()
    designStore.updateDesign({
      metadata: {
        ...data.metadata,
        minted: true
      }
    })
    router.push(`/mint/success/${barcode}`)
  } catch (err) {
    console.error('Failed to mint card:', err)
    appStore.setError('Failed to mint card: ' + err.message)
  } finally {
    minting.value = false
  }
}

const goBack = () => {
  // Return to designer for this barcode
  router.push(`/design/${barcode}`)
}

onMounted(async () => {
  await ensureDesignLoaded()
  // Immediately show client-side preview if we have it, for instant UX
  if (appStore.previewDataUrl) {
    pages.value = [appStore.previewDataUrl]
    currentPage.value = 0
    loading.value = false
  }
  // Attempt server preview in background; UI will update if it succeeds
  try {
    await loadPreview()
  } catch (_) { /* handled in loader */ }
})

onUnmounted(() => {
  // Revoke blob URL to free memory
  const url = appStore.previewDataUrl
  try {
    if (url && typeof url === 'string' && url.startsWith('blob:')) {
      URL.revokeObjectURL(url)
    }
  } catch {}
  appStore.clearPreviewDataUrl()
})

const downloadCurrent = () => {
  const url = currentPreview.value
  if (!url) return
  const a = document.createElement('a')
  a.href = url
  a.download = `card-${barcode}-page-${currentPage.value + 1}.png`
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
}
</script>
