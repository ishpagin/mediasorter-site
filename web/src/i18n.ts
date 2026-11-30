// The islands speak the page's language (<html lang>). Russian is written in the components, English comes from here.
const en: Record<string, string> = {
  'Скачать для': 'Download for',
  'МБ': 'MB',
  'ГБ': 'GB',
  'Для других систем:': 'Other systems:',
  'Mediasorter работает на компьютере, не на телефоне. Скачай для своей системы:': 'Mediasorter runs on a computer, not a phone. Pick your system:',
  'Система': 'System',
  'у тебя': "you're on",
  'угадали по браузеру': 'we guessed from your browser',
  'Почему так?': 'Why the warning?',
  'Как это устроено, объясняет Apple': 'Apple explains how it works',
  'Что это за фильтр, объясняет Microsoft': 'Microsoft explains what this filter is',
  'Память': 'Memory',
  '16 ГБ хватит с запасом.': '16 GB is plenty.',
  'Быстрее:': 'Faster:',
  'Тема': 'Theme',
  'Тема как в системе': 'Match system theme',
  'Светлая тема': 'Light theme',
  'Тёмная тема': 'Dark theme',
}

export const ru = document.documentElement.lang === 'ru'

export const t = (s: string) => (ru ? s : en[s] ?? s)
