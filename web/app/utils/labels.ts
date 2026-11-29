import type {
  Bleach, CareMethod, ColorGroup, Fabric, ItemState, LoadStatus, NaturalDry, ProgramMode, Strategy, Tumble, WashMode
} from './types'

export const colorLabels: Record<ColorGroup, string> = {
  white: 'Белое',
  light: 'Светлое',
  dark: 'Тёмное',
  colored: 'Цветное'
}

export const fabricLabels: Record<Fabric, string> = {
  cotton: 'Хлопок',
  linen: 'Лён',
  wool: 'Шерсть',
  silk: 'Шёлк',
  viscose: 'Вискоза',
  modal: 'Модал',
  tencel: 'Тенсел',
  polyester: 'Полиэстер',
  acrylic: 'Акрил',
  blend: 'Смесь'
}

export const methodLabels: Record<CareMethod, string> = {
  machine: 'В машинке',
  hand: 'Только руками',
  dry_clean: 'Только химчистка',
  steam_only: 'Не стирать, только отпаривать'
}

export const stateLabels: Record<ItemState, string> = {
  clean: 'Чистая',
  dirty: 'Грязная',
  in_load: 'В стирке'
}

export const washModeLabels: Record<WashMode, string> = {
  normal: 'Обычная',
  mild: 'Деликатная',
  very_mild: 'Очень деликатная',
  hand: 'Ручная',
  do_not_wash: 'Не стирать'
}

export const bleachLabels: Record<Bleach, string> = {
  any: 'Можно любой',
  non_chlorine: 'Только без хлора',
  none: 'Нельзя'
}

export const tumbleLabels: Record<Tumble, string> = {
  normal: 'Можно',
  low: 'Низкая темп.',
  none: 'Нельзя'
}

export const naturalLabels: Record<NaturalDry, string> = {
  line: 'На верёвке',
  drip: 'Без отжима',
  flat: 'Горизонтально'
}

export const ironLabels = ['Нельзя', 'До 110°', 'До 150°', 'До 200°'] as const

export const programModeLabels: Record<ProgramMode, string> = {
  normal: 'Обычный',
  mild: 'Деликатный',
  very_mild: 'Очень деликатный',
  wool: 'Шерсть',
  hand: 'Ручная стирка',
  sport: 'Спорт',
  quick: 'Быстрый'
}

export const strategyLabels: Record<Strategy, string> = {
  quality: 'Бережно',
  balanced: 'Баланс',
  minimum: 'Меньше стирок'
}

export const strategyHints: Record<Strategy, string> = {
  quality: 'Каждая вещь стирается почти так, как ей положено',
  balanced: 'Разумный компромисс между качеством и числом стирок',
  minimum: 'Как можно меньше заходов, экономия воды и времени'
}

export const statusLabels: Record<LoadStatus, string> = {
  created: 'Запланирован',
  running: 'Стирается',
  drying: 'Сушится',
  done: 'Готово',
  cancelled: 'Отменён',
  archived: 'В архиве'
}

export const washTemps = [95, 60, 40, 30, 20, 0] as const

export function tempLabel(t: number): string {
  if (t <= 0) return 'не стирать'
  if (t <= 20) return 'холодная'
  return `${t}°`
}

export function options<T extends string>(labels: Record<T, string>) {
  return (Object.keys(labels) as T[]).map(value => ({ value, label: labels[value] }))
}
