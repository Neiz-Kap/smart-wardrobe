// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
  modules: [
    '@nuxt/eslint',
    '@nuxt/ui',
    '@vite-pwa/nuxt'
  ],

  ssr: false,

  devtools: {
    enabled: false
  },

  css: ['~/assets/css/main.css'],

  ui: {
    fonts: false,
    eslint: {
      rules: {
        'no-unknown-classes': 'error',
        'no-conflicting-classes': 'error',
        'no-palette-colors': 'error'
      }
    }
  },

  compatibilityDate: '2026-06-30',

  nitro: {
    prerender: {
      crawlLinks: false,
      routes: ['/']
    },
    devProxy: {
      '/api': { target: 'http://localhost:8080/api', changeOrigin: true }
    }
  },

  eslint: {
    config: {
      stylistic: {
        commaDangle: 'never',
        braceStyle: '1tbs'
      }
    }
  },

  icon: {
    provider: 'none',
    serverBundle: false,
    fallbackToApi: false,
    clientBundle: {
      scan: true,
      sizeLimitKb: 512
    }
  },

  pwa: {
    registerType: 'autoUpdate',
    // The SPA shell is written by `nuxt generate` after the service worker
    // is built, so it is added explicitly with a per-build revision.
    additionalManifestEntries: [{ url: '200.html', revision: String(Date.now()) }],
    manifest: {
      name: 'Умная стирка',
      short_name: 'Стирка',
      description: 'Гардероб и планировщик стирки для домохозяйства',
      lang: 'ru',
      start_url: '/',
      scope: '/',
      display: 'standalone',
      orientation: 'portrait',
      theme_color: '#0ea5e9',
      background_color: '#ffffff',
      icons: [
        { src: '/pwa-192x192.png', sizes: '192x192', type: 'image/png' },
        { src: '/pwa-512x512.png', sizes: '512x512', type: 'image/png' },
        { src: '/maskable-512x512.png', sizes: '512x512', type: 'image/png', purpose: 'maskable' }
      ]
    },
    generateSW: {
      // App shell: every built asset; the API is always fetched from the network.
      globPatterns: ['**/*.{js,css,png,svg,ico}'],
      // @vite-pwa/nuxt strips .html from precache URLs: the shell is cached as /200.
      navigateFallback: '/200',
      navigateFallbackDenylist: [/^\/api\//],
      cleanupOutdatedCaches: true
    },
    client: {
      installPrompt: false
    }
  }
})
