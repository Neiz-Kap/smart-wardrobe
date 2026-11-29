import { expect, test } from '@playwright/test'

test('installable PWA with an offline app shell', async ({ page, context, request }) => {
  // Manifest: Russian name, standalone display and 192/512 icons that exist.
  await page.goto('/welcome')
  const href = await page.locator('link[rel="manifest"]').getAttribute('href')
  expect(href).toBeTruthy()
  const manifestRes = await request.get(href!)
  expect(manifestRes.headers()['content-type']).toContain('application/manifest+json')
  const manifest = await manifestRes.json()
  expect(manifest).toMatchObject({ name: 'Умная стирка', lang: 'ru', display: 'standalone', start_url: '/' })
  for (const size of ['192x192', '512x512']) {
    const icon = manifest.icons.find((i: { sizes: string }) => i.sizes === size)
    expect(icon, `icon ${size}`).toBeTruthy()
    const res = await request.get(icon.src)
    expect(res.ok()).toBe(true)
    expect(res.headers()['content-type']).toBe('image/png')
  }

  // Service worker takes control and precaches the shell.
  await page.evaluate(async () => {
    await navigator.serviceWorker.ready
  })
  await page.reload()
  await expect.poll(() => page.evaluate(() => !!navigator.serviceWorker.controller)).toBe(true)

  // Offline: the shell still opens from the cache.
  await context.setOffline(true)
  await page.goto('/')
  await expect(page.getByText('Нет связи с сервером')).toBeVisible()
  await expect(page.getByRole('navigation', { name: 'Основная навигация' })).toBeVisible()
  await context.setOffline(false)
})
