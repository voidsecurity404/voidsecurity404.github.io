# voidsecurity404.github.io

Портфолио web-пентеста. Сайт на [Astro](https://astro.build), собранный из
технических отчётов об уязвимостях, найденных в разрешённых учебных
лабораторных средах.

## Структура

```
src/
├── content/reports/   # Markdown-отчёты (SQL Injection, XSS, CTF-машины)
├── lib/reports.ts     # Категории и извлечение заголовка/описания
├── layouts/Base.astro # Общий каркас страниц
├── pages/             # Главная, Обо мне, Отчёты
└── styles/global.css
```

## Локальный запуск

```bash
npm install
npm run dev      # http://localhost:4321
npm run build    # сборка в dist/
```

## Добавление отчёта

1. Создайте `.md` файл в `src/content/reports/<категория>/`.
2. Первая строка — заголовок `# ...`, далее разделы `## 1. ...` и так далее.
3. Закоммитьте и отправьте изменения в `main` — сайт обновится автоматически.

## Деплой

GitHub Actions собирает сайт и публикует его на GitHub Pages при каждом пуше
в `main`. Адрес: https://voidsecurity404.github.io
