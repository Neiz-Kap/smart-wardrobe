import { expect, test } from '@playwright/test'

const shots = '../docs/screenshots'

test('onboarding, invite and wardrobe at 375px', async ({ page, browser }) => {
  await page.goto('/')
  await expect(page).toHaveURL(/\/welcome$/)
  await page.getByPlaceholder('Например, Иван').fill('Иван')
  await page.getByRole('button', { name: 'Создать домохозяйство' }).click()
  await expect(page.getByText('Домохозяйство создано')).toBeVisible()

  await page.getByRole('button', { name: 'Создать ссылку-приглашение' }).click()
  const inviteUrl = await page.getByLabel('Ссылка-приглашение').inputValue()
  expect(inviteUrl).toMatch(/\/invite\/[\w-]{43}$/)
  await page.screenshot({ path: `${shots}/household-375.png`, fullPage: true })

  // Liya accepts the invite in her own browser context.
  const liyaCtx = await browser.newContext({ viewport: { width: 375, height: 740 }, locale: 'ru-RU' })
  const liya = await liyaCtx.newPage()
  await liya.goto(inviteUrl.replace(/^https?:\/\/[^/]+/, 'http://127.0.0.1:18090'))
  await expect(liya.getByText('Приглашение в «Наш дом»')).toBeVisible()
  await liya.getByPlaceholder('Например, Лия').fill('Лия')
  await liya.getByRole('button', { name: 'Присоединиться' }).click()
  await expect(liya.getByRole('heading', { name: 'Гардероб' })).toBeVisible()
  await liyaCtx.close()

  // Add an item through the step form.
  await page.getByRole('link', { name: 'Гардероб' }).click()
  await page.getByRole('link', { name: 'Добавить' }).click()
  await page.getByPlaceholder('Например, чёрное поло FILA').fill('Поло FILA')
  await page.getByRole('combobox').first().click()
  await page.getByRole('option', { name: 'Поло', exact: true }).click()
  await page.getByRole('button', { name: 'Далее' }).click()
  await page.getByRole('button', { name: 'Тёмное', exact: true }).click()
  await page.getByRole('switch', { name: /принт/ }).click()
  await page.getByRole('button', { name: 'Далее' }).click()
  // Category defaults prefilled the label: polo → 30°, mild.
  await expect(page.getByRole('button', { name: '30°', exact: true })).toHaveAttribute('aria-pressed', 'true')
  await expect(page.getByRole('button', { name: 'Деликатная', exact: true })).toHaveAttribute('aria-pressed', 'true')
  await page.screenshot({ path: `${shots}/care-label-375.png`, fullPage: true })
  await page.getByRole('button', { name: 'Далее' }).click()
  await page.getByRole('button', { name: 'Сохранить' }).click()

  await expect(page.getByRole('heading', { name: 'Гардероб' })).toBeVisible()
  const card = page.getByText('Поло FILA').first()
  await expect(card).toBeVisible()
  await expect(page.getByText('Иван · Тёмное · 30°, деликатная')).toBeVisible()
  await page.getByRole('button', { name: 'Надел' }).click()
  await expect(page.getByText('Грязная')).toBeVisible()
  await page.screenshot({ path: `${shots}/wardrobe-375.png`, fullPage: true })

  // Nothing overflows horizontally at 375px.
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)
  expect(overflow).toBeLessThanOrEqual(0)
})
