import { expect, test, type Locator, type Page } from '@playwright/test'

const shots = '../docs/screenshots'

async function dragTo(page: Page, src: Locator, dst: Locator) {
  // Toasts at the top of the screen would intercept the pointer.
  await expect(page.locator('[data-slot="viewport"] > li')).toHaveCount(0, { timeout: 10_000 })
  await dst.scrollIntoViewIfNeeded()
  const a = (await src.boundingBox())!
  const b = (await dst.boundingBox())!
  await page.mouse.move(a.x + 20, a.y + a.height / 2)
  await page.mouse.down()
  const steps = 15
  for (let i = 1; i <= steps; i++) {
    await page.mouse.move(a.x + 20 + (b.x + 20 - a.x - 20) * i / steps, a.y + a.height / 2 + (b.y + b.height / 2 - a.y - a.height / 2) * i / steps)
  }
  await page.mouse.up()
}

async function addItem(page: Page, name: string, category: string, color: string) {
  await page.goto('/items/new')
  await page.getByPlaceholder('Например, чёрное поло FILA').fill(name)
  await page.getByRole('combobox').first().click()
  await page.getByRole('option', { name: category, exact: true }).click()
  await page.getByRole('button', { name: 'Далее' }).click()
  await page.getByRole('button', { name: color, exact: true }).click()
  await page.getByRole('button', { name: 'Сохранить' }).click()
  await expect(page.getByRole('heading', { name: 'Гардероб' })).toBeVisible()
}

test('add items → dirty → plan → start → done → clean', async ({ page }) => {
  await page.goto('/welcome')
  await page.getByPlaceholder('Например, Иван').fill('Иван')
  await page.getByRole('button', { name: 'Создать домохозяйство' }).click()
  await expect(page.getByText('Домохозяйство создано')).toBeVisible()

  // Machine with the typical program set.
  await page.getByRole('link', { name: 'Машинки' }).click()
  await page.getByRole('button', { name: 'Добавить' }).click()
  await page.getByPlaceholder('Например, Bosch').fill('Bosch')
  await page.getByRole('button', { name: 'Сохранить' }).click()
  await expect(page.getByRole('heading', { name: 'Bosch' })).toBeVisible()
  await page.getByRole('button', { name: 'Применить типовой набор программ' }).click()
  await expect(page.getByText('Деликатная')).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Ручная стирка' })).toBeVisible()
  await page.screenshot({ path: `${shots}/machines-375.png`, fullPage: true })

  // Three items: two dark (polo + jeans), one white towel.
  await addItem(page, 'Поло FILA', 'Поло', 'Тёмное')
  await addItem(page, 'Джинсы', 'Джинсы', 'Тёмное')
  await addItem(page, 'Полотенце', 'Полотенце', 'Белое')
  for (const button of await page.getByRole('button', { name: 'В грязное' }).all()) {
    await button.click()
  }
  await expect(page.getByText('Грязная')).toHaveCount(3)

  // Basket → plan.
  await page.getByRole('link', { name: 'Корзина' }).click()
  await expect(page.getByText('Выбрано 3 из 3')).toBeVisible()
  await page.getByRole('combobox').nth(1).click()
  await page.getByRole('option', { name: 'Меньше стирок' }).click()
  await page.screenshot({ path: `${shots}/basket-375.png`, fullPage: true })
  await page.getByRole('button', { name: 'Разбить на заходы' }).click()

  await expect(page.getByRole('heading', { name: 'Заходы' })).toBeVisible()
  await expect(page.getByRole('heading', { name: /Заход 1 · Белое/ })).toBeVisible()
  await expect(page.getByRole('heading', { name: /Заход 2 · Тёмное/ })).toBeVisible()
  await expect(page.getByText(/Ограничение задаёт «Поло FILA»: 30°, деликатная/)).toBeVisible()
  await page.screenshot({ path: `${shots}/loads-375.png`, fullPage: true })

  // Edit mode: move the jeans into a new load and back.
  await page.getByRole('button', { name: 'Редактировать' }).click()
  // Real drag-and-drop (vue-draggable-plus) into the "new load" drop zone.
  await dragTo(page, page.locator('li[data-item-id]', { hasText: 'Джинсы' }), page.getByText('Перетащите сюда, чтобы создать новый заход'))
  await expect(page.getByRole('heading', { name: /Заход 3 · Тёмное/ })).toBeVisible()
  await page.getByRole('combobox', { name: 'Переместить Джинсы' }).click()
  await page.getByRole('option', { name: /Заход 2/ }).click()
  await expect(page.getByRole('heading', { name: /Заход 3/ })).toHaveCount(0)
  // A color conflict is reported when the towel joins the dark load.
  await page.getByRole('combobox', { name: 'Переместить Полотенце' }).click()
  await page.getByRole('option', { name: /Заход 2/ }).click()
  await expect(page.getByText('В заходе смешаны разные цвета — вещи могут окраситься').first()).toBeVisible()
  await page.getByRole('combobox', { name: 'Переместить Полотенце' }).click()
  await page.getByRole('option', { name: 'В новый заход' }).click()
  await page.getByRole('button', { name: 'Готово' }).first().click()

  // Lifecycle of the dark load: start → drying → done.
  const dark = page.locator('div', { has: page.getByRole('heading', { name: /Тёмное/ }) }).filter({ has: page.getByRole('button', { name: 'Запустить' }) }).last()
  await dark.getByRole('button', { name: 'Запустить' }).click()
  await expect(dark.getByText('Стирается')).toBeVisible()
  await dark.getByRole('button', { name: 'На сушку' }).click()
  await expect(dark.getByText('Сушится')).toBeVisible()
  await dark.getByRole('button', { name: 'Готово' }).click()
  await expect(dark.getByText('Готово', { exact: true }).first()).toBeVisible()
  await dark.getByRole('button', { name: 'В архив' }).click()

  // Polo and jeans are clean again; the towel is still in its load.
  await page.getByRole('link', { name: 'Гардероб' }).click()
  await expect(page.getByText('Чистая')).toHaveCount(2)
  await expect(page.getByText('В стирке')).toHaveCount(1)

  await page.getByRole('link', { name: 'Дом' }).click()
  await page.getByRole('link', { name: 'История стирок' }).click()
  await expect(page.getByText('Поло FILA, Джинсы')).toBeVisible()
})
