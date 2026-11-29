import { defineConfig, devices } from '@playwright/test'

export default defineConfig({
  testDir: './e2e',
  fullyParallel: false,
  workers: 1,
  reporter: 'list',
  use: {
    baseURL: 'http://127.0.0.1:18090',
    ...devices['iPhone SE'],
    viewport: { width: 375, height: 740 },
    browserName: 'chromium',
    locale: 'ru-RU',
    trace: 'retain-on-failure'
  },
  webServer: {
    command: './e2e/serve.sh',
    url: 'http://127.0.0.1:18090/api/health',
    reuseExistingServer: false,
    timeout: 30_000
  }
})
