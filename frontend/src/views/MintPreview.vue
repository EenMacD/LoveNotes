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
          <img
            v-if="currentPreview"
            :src="currentPreview"
            alt="Card preview"
            class="max-w-full max-h-full object-contain"
          />
          <div v-else class="text-gray-400 text-center">
            <DocumentIcon class="w-12 h-12 mx-auto mb-2" />
            <p class="text-sm">No preview available. Go back and generate a preview.</p>
          </div>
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
import { SparklesIcon, DocumentIcon, QrCodeIcon } from '@heroicons/vue/24/outline'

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
const loading = ref(false)

const alreadyMinted = computed(() => appStore.isMinted || !!designStore.designData?.metadata?.minted)
const currentPreview = computed(() => appStore.previewDataUrl || appStore.previewDataInline || null)

const designId = computed(() => route.query.designId || designStore.designData?.id)

// No server preview; use client-rendered preview restored from session if needed
const restorePreviewFromSession = async () => {
  try {
    if (!appStore.previewDataUrl) {
      const dataUrl = sessionStorage.getItem('preview_inline')
      if (dataUrl && typeof dataUrl === 'string' && dataUrl.startsWith('data:image')) {
        const blob = await (await fetch(dataUrl)).blob()
        const url = URL.createObjectURL(blob)
        appStore.setPreviewDataUrl(url)
        if (!appStore.previewDataInline) appStore.setPreviewInlineDataUrl(dataUrl)
      }
    }
  } catch {}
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

// No pagination in simplified flow

const mintCard = async () => {
  if (minting.value || alreadyMinted.value) return
  try {
    minting.value = true
    let id = designId.value
    // Ensure we have a design ID; try to load it on-demand if missing
    if (!id) {
      await ensureDesignLoaded()
      id = designId.value
    }
    if (!id) throw new Error('Missing design ID')
    const payload = appStore.previewDataInline ? { client_preview: appStore.previewDataInline } : {}
    await mintAPI.mint(id, payload)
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
  await restorePreviewFromSession()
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
  a.download = `card-${barcode}.png`
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
}
</script>
