<template>
  <div class="min-h-screen bg-gradient-to-br from-primary-50 to-secondary-50">
    <!-- Navigation -->
    <nav class="bg-white shadow-sm">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="flex justify-between h-16">
          <div class="flex items-center">
            <h1 class="text-xl font-bold text-gradient">Love Notes</h1>
          </div>
          <div class="flex items-center space-x-4">
            <button @click="$router.push('/scan')" class="btn-primary">
              Get Started
            </button>
          </div>
        </div>
      </div>
    </nav>

    <!-- Hero Section -->
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-20">
      <div class="text-center">
        <h1 class="text-4xl md:text-6xl font-bold text-gray-900 mb-6">
          Create Beautiful
          <span class="text-gradient block">Gift Cards</span>
        </h1>
        <p class="text-xl text-gray-600 mb-10 max-w-3xl mx-auto">
          Design personalized gift cards with our intuitive editor. 
          Scan a barcode to get started and create something special for your loved ones.
        </p>
        <div class="flex flex-col sm:flex-row gap-4 justify-center">
          <button @click="$router.push('/scan')" class="btn-primary text-lg px-8 py-3">
            <QrCodeIcon class="w-5 h-5 mr-2 inline" />
            Scan Barcode
          </button>
          <button @click="scrollToFeatures" class="btn-secondary text-lg px-8 py-3">
            Learn More
          </button>
        </div>
      </div>
    </div>

    <!-- Features Section -->
    <div ref="featuresSection" class="bg-white py-20">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="text-center mb-16">
          <h2 class="text-3xl md:text-4xl font-bold text-gray-900 mb-4">
            How It Works
          </h2>
          <p class="text-lg text-gray-600 max-w-2xl mx-auto">
            Creating and sharing your personalized gift cards is simple
          </p>
        </div>

        <div class="grid md:grid-cols-3 gap-8">
          <!-- Step 1 -->
          <div class="text-center">
            <div class="bg-primary-100 w-16 h-16 rounded-full flex items-center justify-center mx-auto mb-6">
              <QrCodeIcon class="w-8 h-8 text-primary-600" />
            </div>
            <h3 class="text-xl font-semibold text-gray-900 mb-4">1. Scan Barcode</h3>
            <p class="text-gray-600">
              Start by scanning the special barcode that came with your gift card package
            </p>
          </div>

          <!-- Step 2 -->
          <div class="text-center">
            <div class="bg-secondary-100 w-16 h-16 rounded-full flex items-center justify-center mx-auto mb-6">
              <PaintBrushIcon class="w-8 h-8 text-secondary-600" />
            </div>
            <h3 class="text-xl font-semibold text-gray-900 mb-4">2. Design Your Card</h3>
            <p class="text-gray-600">
              Use our intuitive editor to add text, images, and beautiful backgrounds
            </p>
          </div>

          <!-- Step 3 -->
          <div class="text-center">
            <div class="bg-green-100 w-16 h-16 rounded-full flex items-center justify-center mx-auto mb-6">
              <HeartIcon class="w-8 h-8 text-green-600" />
            </div>
            <h3 class="text-xl font-semibold text-gray-900 mb-4">3. Share & Enjoy</h3>
            <p class="text-gray-600">
              Mint your card and share the barcode with your recipient to view and download
            </p>
          </div>
        </div>
      </div>
    </div>

    <!-- Features Grid -->
    <div class="bg-gray-50 py-20">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="grid md:grid-cols-2 gap-12 items-center">
          <div>
            <h2 class="text-3xl font-bold text-gray-900 mb-6">
              Professional Design Tools
            </h2>
            <div class="space-y-4">
              <div class="flex items-start">
                <CheckIcon class="w-6 h-6 text-green-500 mr-3 mt-0.5" />
                <div>
                  <h3 class="font-semibold text-gray-900">Drag & Drop Editor</h3>
                  <p class="text-gray-600">Intuitive canvas-based editor similar to professional design tools</p>
                </div>
              </div>
              <div class="flex items-start">
                <CheckIcon class="w-6 h-6 text-green-500 mr-3 mt-0.5" />
                <div>
                  <h3 class="font-semibold text-gray-900">Custom Text & Fonts</h3>
                  <p class="text-gray-600">Add personalized messages with beautiful typography</p>
                </div>
              </div>
              <div class="flex items-start">
                <CheckIcon class="w-6 h-6 text-green-500 mr-3 mt-0.5" />
                <div>
                  <h3 class="font-semibold text-gray-900">Image Uploads</h3>
                  <p class="text-gray-600">Upload your own photos and graphics</p>
                </div>
              </div>
              <div class="flex items-start">
                <CheckIcon class="w-6 h-6 text-green-500 mr-3 mt-0.5" />
                <div>
                  <h3 class="font-semibold text-gray-900">Beautiful Backgrounds</h3>
                  <p class="text-gray-600">Choose from gradients, colors, and patterns</p>
                </div>
              </div>
            </div>
          </div>
          <div class="bg-white rounded-2xl shadow-xl p-8">
            <div class="bg-gradient-to-br from-primary-400 to-secondary-400 rounded-lg h-64 flex items-center justify-center">
              <div class="text-white text-center">
                <HeartIcon class="w-16 h-16 mx-auto mb-4" />
                <h3 class="text-xl font-semibold">Preview</h3>
                <p class="text-sm opacity-90">Your beautiful card design</p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- CTA Section -->
    <div class="bg-gradient-to-r from-primary-600 to-secondary-600 py-20">
      <div class="max-w-4xl mx-auto text-center px-4 sm:px-6 lg:px-8">
        <h2 class="text-3xl md:text-4xl font-bold text-white mb-6">
          Ready to Create Something Beautiful?
        </h2>
        <p class="text-xl text-primary-100 mb-8">
          Get started with your gift card design in just a few clicks
        </p>
        <button @click="$router.push('/scan')" class="bg-white text-primary-600 font-semibold px-8 py-3 rounded-lg hover:bg-gray-50 transition-colors duration-200">
          <QrCodeIcon class="w-5 h-5 mr-2 inline" />
          Scan Your Barcode
        </button>
      </div>
    </div>

    <!-- Footer -->
    <footer class="bg-gray-900 text-white py-12">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 text-center">
        <h3 class="text-lg font-semibold mb-4">Love Notes</h3>
        <p class="text-gray-400">Creating beautiful moments, one card at a time.</p>
      </div>
    </footer>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { QrCodeIcon, PaintBrushIcon, HeartIcon, CheckIcon } from '@heroicons/vue/24/outline'

const featuresSection = ref(null)

const scrollToFeatures = () => {
  featuresSection.value?.scrollIntoView({ behavior: 'smooth' })
}
</script>




