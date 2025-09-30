<template>
  <div class="fixed inset-0 bg-black bg-opacity-50 flex items-start justify-center z-50 overflow-y-auto py-6 sm:py-10">
    <div class="bg-white rounded-xl shadow-xl max-w-md w-full mx-4 max-h-[calc(100dvh-3rem)] sm:max-h-[calc(100dvh-5rem)] overflow-hidden flex flex-col">
      <!-- Header -->
      <div class="flex items-center justify-between p-6 border-b border-gray-200">
        <h2 class="text-xl font-semibold text-gray-900">Mint Your Card</h2>
        <button
          @click="$emit('close')"
          class="text-gray-400 hover:text-gray-600 transition-colors"
        >
          <XMarkIcon class="w-6 h-6" />
        </button>
      </div>

      <!-- Content -->
      <div class="p-6 overflow-y-auto flex-1 min-h-0" style="-webkit-overflow-scrolling: touch; touch-action: pan-y; overscroll-behavior: contain;">
        <!-- Heading + Intro -->
        <div class="text-center mb-6">
          <div class="w-16 h-16 bg-gradient-to-br from-primary-400 to-secondary-400 rounded-full flex items-center justify-center mx-auto mb-4">
            <SparklesIcon class="w-8 h-8 text-white" />
          </div>
          <h3 class="text-lg font-semibold text-gray-900 mb-2">Ready to Mint?</h3>
          <p class="text-gray-600">Finalise your design, then mint your card.</p>
        </div>

        <!-- Policies & Legal Terms (scroll to enable) -->
        <div class="mb-6">
          <h4 class="text-sm font-medium text-gray-900 mb-3">Policies & Legal Terms</h4>
          <div
            ref="termsRef"
            @scroll="onTermsScroll"
            class="bg-gray-50 rounded-lg border border-gray-200 p-4 max-h-48 overflow-y-auto"
          >
            <p class="text-xs text-gray-600 leading-relaxed mb-3">
              By continuing, you confirm you are the creator or have the rights to all content used in your card. You agree not to upload offensive, illegal, or infringing material, and you accept that minted cards cannot be edited.
            </p>
            <p class="text-xs text-gray-600 leading-relaxed mb-3">
              You understand that cards are hosted for viewing for up to 30 days and that recipients may download the card once. You are responsible for keeping your barcode secure. Our service may revoke access for abuse.
            </p>
            <p class="text-xs text-gray-600 leading-relaxed mb-3">
              Please review your design carefully. Proceeding will generate a final, uneditable version of your card.
            </p>
            <p class="text-xs text-gray-600 leading-relaxed">
              Scroll to the bottom to enable minting.
            </p>
          </div>
          <p class="mt-2 text-xs text-gray-500" :class="{ 'text-green-600': termsAcknowledged }">
            {{ termsAcknowledged ? 'Terms acknowledged' : 'Scroll through the terms to continue' }}
          </p>
        </div>

        <!-- Important note -->
        <div class="bg-amber-50 border border-amber-200 rounded-lg p-4">
          <div class="flex">
            <ExclamationTriangleIcon class="w-5 h-5 text-amber-400 mt-0.5 mr-3" />
            <p class="text-sm text-amber-800">
              Once minted, you cannot edit this card.
            </p>
          </div>
        </div>
      </div>

      <!-- Footer -->
      <div class="flex space-x-3 p-6 border-t border-gray-200">
        <button
          @click="$emit('close')"
          class="btn-secondary flex-1"
          :disabled="minting"
        >
          Cancel
        </button>
        <button
          @click="handlePreview"
          class="btn-primary flex-1"
          :disabled="!termsAcknowledged"
        >
          <span class="flex items-center justify-center">
            <EyeIcon class="w-4 h-4 mr-2" />
            Preview Card
          </span>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useAppStore, useDesignStore } from '@/stores'
import {
  XMarkIcon,
  SparklesIcon,
  DocumentIcon,
  CheckCircleIcon,
  ExclamationTriangleIcon,
  EyeIcon
} from '@heroicons/vue/24/outline'

// Emits
const emit = defineEmits(['close', 'preview'])

// Stores
const appStore = useAppStore()
const designStore = useDesignStore()

// State
const minting = ref(false)
const termsAcknowledged = ref(false)
const termsRef = ref(null)

const onTermsScroll = (e) => {
  const el = e?.target || termsRef.value
  if (!el) return
  const atBottom = el.scrollTop + el.clientHeight >= el.scrollHeight - 8
  if (atBottom) termsAcknowledged.value = true
}

const handlePreview = () => {
  if (!termsAcknowledged.value) return
  emit('preview')
}
</script>
