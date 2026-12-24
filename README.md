# voidsecurity404.github.io

Портфолио web-пентеста. Статический сайт, который генерируется небольшой
программой на **Go** (`html/template`) и публикуется на GitHub Pages.

## Структура

```
main.go                # генератор: рендерит страницы в dist/ и копирует static/
projects.go            # список проектов для /projects/
icons.go               # SVG-иконки и логотип
go.mod
templates/
├── base.tmpl          # общий каркас (head, header, main, footer)
├── header.tmpl        # верхняя навигация
├── footer.tmpl        # подвал
├── index.tmpl         # главная (splash + Matrix-фон)
├── about.tmpl         # «Обо мне»
├── certificates.tmpl  # «Сертификаты»
├── projects.tmpl      # «My Projects»: карточки
├── project.tmpl       # каркас страницы одного проекта
└── projects/          # подробное описание каждого проекта
static/                # копируется в dist/ как есть
├── css/global.css     # стили
├── js/matrix.js       # фон «цифровой дождь» (Matrix)
├── favicon.svg
├── CNAME              # axir-bu.men
├── certificates/      # PDF и превью сертификатов
└── projects/          # скриншоты проектов
```

## Локальный запуск

Нужен только [Go](https://go.dev) (1.22+). Внешних зависимостей нет.

```bash
go run .          # собирает сайт в ./dist

# предпросмотр: поднять любой статический сервер над dist/, например
go run . && (cd dist && python3 -m http.server 4321)   # http://localhost:4321
```

## Добавление сертификата

Добавьте элемент в срез `certs` внутри функции `buildPages` в `main.go`,
положите PDF и превью в `static/certificates/`.

## Проекты

Раздел [My Projects](https://axir-bu.men/projects/): у каждого проекта своя страница
с назначением, возможностями, устройством, безопасностью и установкой.

**Security / Offensive**

| Проект | Что это | Стек |
|---|---|---|
| [AttackCanvas](https://axir-bu.men/projects/attackcanvas/) | Карта внешней поверхности атаки: OSINT, recon и активный сканер | Go, Svelte |
| [Google Dorker](https://axir-bu.men/projects/google-dorker/) | Пассивная разведка: готовые Google dork-запросы и HTML-отчёт | Python |
| [SecGram](https://axir-bu.men/projects/secgram/) | Telegram Desktop с инструментами для SOC / CERT | C++ |
| [SecGram для Android](https://axir-bu.men/projects/secgram-android/) | Мобильная версия SecGram, в разработке | Java |
| [RescueKit](https://axir-bu.men/projects/rescuekit/) | Загрузочный набор: восстановление доступа, файлы, форензика | Rust |

**Systems / Tools**

| Проект | Что это | Стек |
|---|---|---|
| [spacewm](https://axir-bu.men/projects/spacewm/) | Wayland-композитор с окнами в 3D-мире | Rust |
| [Omaremote](https://axir-bu.men/projects/omaremote/) | Управление компьютером из Telegram | Go, TypeScript |
| [Виджет Omaremote](https://axir-bu.men/projects/omaremote-omarchy-plugin/) | Пульт Omaremote в панели Omarchy | QML |
| [ytamp](https://axir-bu.men/projects/ytamp/) | Плеер YouTube для терминала | Go |

### Добавление проекта

1. Добавьте элемент `Project` в `projectGroups` в `projects.go`.
2. Опишите проект в `templates/projects/<slug>.tmpl` внутри `{{define "body"}}`.
3. Скриншоты положите в `static/projects/<slug>/` и перечислите в `Shots`: первой — запись `.gif`, на карточку попадёт первый статичный кадр (или `Card`). Если показывать нечего, вместо них заполните `Lines`: эти строки станут текстовой обложкой карточки.

## Деплой

GitHub Actions собирает сайт (`go run .`) и публикует `dist/` на GitHub Pages
при каждом пуше в `main`. Адрес: https://axir-bu.men
