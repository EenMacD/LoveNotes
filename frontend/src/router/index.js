import { createRouter, createWebHistory } from 'vue-router'
import Home from '@/views/Home.vue'
import BarcodeScanner from '@/views/BarcodeScanner.vue'
import CardDesigner from '@/views/CardDesigner.vue'
import CardViewer from '@/views/CardViewer.vue'
import MintSuccess from '@/views/MintSuccess.vue'
import MintPreview from '@/views/MintPreview.vue'

const routes = [
  {
    path: '/',
    name: 'Home',
    component: Home
  },
  {
    path: '/mint/preview/:barcode',
    name: 'MintPreview',
    component: MintPreview,
    props: true
  },
  {
    path: '/scan',
    name: 'BarcodeScanner',
    component: BarcodeScanner
  },
  {
    path: '/design/:barcode',
    name: 'CardDesigner',
    component: CardDesigner,
    props: true
  },
  {
    path: '/view/:barcode',
    name: 'CardViewer',
    component: CardViewer,
    props: true
  },
  {
    path: '/mint/success/:barcode',
    name: 'MintSuccess',
    component: MintSuccess,
    props: true
  },
  {
    path: '/:pathMatch(.*)*',
    redirect: '/'
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

export default router



