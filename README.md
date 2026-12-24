# voidsecurity404.github.io

Портфолио web-пентеста. Статический сайт, который генерируется небольшой
программой на **Go** (`html/template`) и публикуется на GitHub Pages.

## Структура

```
main.go                # генератор: рендерит страницы в dist/ и копирует static/
icons.go               # SVG-иконки и логотип
go.mod
templates/
├── base.tmpl          # общий каркас (head, header, main, footer)
├── header.tmpl        # верхняя навигация
├── footer.tmpl        # подвал
├── index.tmpl         # главная (splash + Matrix-фон)
├── about.tmpl         # «Обо мне»
└── certificates.tmpl  # «Сертификаты»
static/                # копируется в dist/ как есть
├── css/global.css     # стили
├── js/matrix.js       # фон «цифровой дождь» (Matrix)
├── favicon.svg
├── CNAME              # axir-bu.men
└── certificates/      # PDF и превью сертификатов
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

## Деплой

GitHub Actions собирает сайт (`go run .`) и публикует `dist/` на GitHub Pages
при каждом пуше в `main`. Адрес: https://axir-bu.men
