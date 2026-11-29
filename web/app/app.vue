<script setup lang="ts">
useHead({
  meta: [
    { name: 'viewport', content: 'width=device-width, initial-scale=1, viewport-fit=cover' },
    { name: 'theme-color', content: '#0ea5e9' }
  ],
  link: [
    { rel: 'icon', href: '/favicon.ico' },
    { rel: 'apple-touch-icon', href: '/apple-touch-icon.png' }
  ],
  htmlAttrs: { lang: 'ru' }
})

useSeoMeta({
  title: 'Умная стирка',
  description: 'Гардероб и планировщик стирки для домохозяйства'
})
</script>

<template>
  <NuxtPwaManifest />
  <UApp :toaster="{ position: 'top-center', duration: 2500 }">
    <NuxtLayout>
      <NuxtPage />
    </NuxtLayout>
  </UApp>
</template>
