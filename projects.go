package main

// Shot is one screenshot on a project page.
type Shot struct {
	Src     string // path under /projects/<slug>/
	Caption string
	W, H    int // real pixel size, so the page does not jump while loading
}

// Fact is one row of the "passport" block on a project page.
type Fact struct {
	Label string
	Value string
}

// Project is one entry on /projects/ plus its own page /projects/<slug>/.
// The long description lives in templates/projects/<slug>.tmpl ("body").
type Project struct {
	Slug    string
	Name    string
	Tagline string // one line under the title
	Summary string // text on the card
	Tags    []string
	Repo    string
	Release string // releases page; empty when there are no published builds
	Facts   []Fact
	Shots   []Shot
	Lines   []string // text cover for projects without screenshots
}

// Cover is the screenshot shown on the card, or nil.
func (p Project) Cover() *Shot {
	if len(p.Shots) == 0 {
		return nil
	}
	return &p.Shots[0]
}

// ProjectGroup is a titled set of projects on /projects/.
type ProjectGroup struct {
	Title    string
	Icon     string
	Projects []Project
}

const gh = "https://github.com/voidsecurity404/"

// projectGroups lists every project, in display order.
func projectGroups() []ProjectGroup {
	return []ProjectGroup{
		{
			Title: "Security / Offensive",
			Icon:  "target",
			Projects: []Project{
				{
					Slug:    "attackcanvas",
					Name:    "AttackCanvas",
					Tagline: "Карта внешней поверхности атаки: разведка, проверка уязвимостей и план исправления",
					Summary: "Показывает, что интернет видит о домене или IP, находит проблемы и объясняет, как их исправить. Один бинарник на Go, веб-интерфейс и CLI для CI.",
					Tags:    []string{"Go", "Svelte 5", "TypeScript", "SQLite"},
					Repo:    gh + "AttackCanvas",
					Facts: []Fact{
						{"Тип", "OSINT, recon и активный сканер"},
						{"Backend", "Go, SQLite без cgo"},
						{"Frontend", "Svelte 5, TypeScript"},
						{"Отчёты", "PDF, HTML, SARIF, CSV и др."},
						{"Лицензия", "MIT"},
					},
					Shots: []Shot{
						{"overview.webp", "Обзор: общий риск и что исправить первым", 1440, 900},
						{"graph.webp", "Холст: каждый хост со своими портами, сервисами и проблемами", 1440, 900},
						{"finding.webp", "Находка с доказательством и способом исправления", 1440, 900},
						{"attack-path.webp", "Путь атаки от домена до проблемы", 1440, 900},
					},
				},
				{
					Slug:    "google-dorker",
					Lines:   []string{"python3 main.py -d example.com", "site:example.com inurl:admin", "site:example.com filetype:sql", "site:example.com intitle:\"index of\""},
					Name:    "Google Dorker",
					Tagline: "Пассивная OSINT-разведка: один домен — десятки готовых Google dork-запросов",
					Summary: "Вводите домен и получаете 40+ готовых дорков в 11 категориях с уровнем риска и HTML-отчётом. К самой цели не уходит ни одного запроса.",
					Tags:    []string{"Python", "OSINT", "Recon"},
					Repo:    gh + "google-dorker",
					Facts: []Fact{
						{"Тип", "Пассивный OSINT"},
						{"Язык", "Python 3.8+"},
						{"База", "11 категорий, 40+ дорков"},
						{"Отчёты", "HTML, TXT, JSON"},
					},
				},
				{
					Slug:    "secgram",
					Lines:   []string{"ссылки: гомоглифы, редиректы, фишинг", "файлы: APK, PDF, PE, ZIP, VBA", "IOC: STIX 2.1, MISP, TheHive", "журнал: AES-256-GCM"},
					Name:    "SecGram",
					Tagline: "Клиент Telegram с инструментами безопасности для SOC, CERT и обычных пользователей",
					Summary: "Форк Telegram Desktop: проверка ссылок и файлов, извлечение IOC, экспорт доказательств, защита аккаунта и приватность — прямо в мессенджере.",
					Tags:    []string{"C++", "Qt", "SOC / CERT", "DFIR"},
					Repo:    gh + "secgram",
					Release: gh + "secgram/releases",
					Facts: []Fact{
						{"Тип", "Десктопный клиент Telegram"},
						{"Основа", "Telegram Desktop"},
						{"Релиз", "v1.0.2: .deb, .rpm, .tar.xz"},
						{"Экспорт IOC", "JSON, CSV, STIX 2.1, MISP, TheHive"},
						{"Лицензия", "GPLv3 с исключением OpenSSL"},
					},
				},
				{
					Slug:    "secgram-android",
					Lines:   []string{"uz.secgram.app", "основа: Telegram для Android 13.1.1", "сборка: GitHub Actions, подписанный APK"},
					Name:    "SecGram для Android",
					Tagline: "Мобильная версия SecGram на основе Telegram для Android",
					Summary: "Ставится рядом с официальным Telegram под своим идентификатором. База и подписанная сборка готовы, функции безопасности переносятся с десктопа.",
					Tags:    []string{"Java", "Android", "CI/CD"},
					Repo:    gh + "secgram-android",
					Release: gh + "secgram-android/releases",
					Facts: []Fact{
						{"Тип", "Мобильный клиент Telegram"},
						{"Основа", "Telegram для Android 13.1.1"},
						{"Релиз", "v1.0.3: универсальный APK"},
						{"Статус", "В разработке"},
						{"Лицензия", "GPLv2"},
					},
				},
				{
					Slug:    "rescuekit",
					Name:    "RescueKit",
					Tagline: "Загрузочный набор для восстановления доступа, спасения файлов и форензики",
					Summary: "Загрузочная флешка на Rust и Alpine: сброс паролей Windows и Linux, спасение файлов, ремонт загрузки, форензика и аудит. Работает офлайн.",
					Tags:    []string{"Rust", "Alpine Linux", "Docker", "DFIR"},
					Repo:    gh + "rescuekit",
					Release: gh + "rescuekit/releases",
					Facts: []Fact{
						{"Тип", "Загрузочный ISO"},
						{"Язык", "Rust, статический musl-бинарник"},
						{"Основа", "Alpine Linux 3.21"},
						{"Тесты", "34 модульных + проверка в VM"},
						{"Релиз", "v0.1.0: готовый ISO"},
						{"Лицензия", "MIT"},
					},
					Shots: []Shot{
						{"demo.gif", "Работа с меню, снято с реальной загрузки ISO", 720, 400},
						{"03-browser.png", "Проводник: копирование файлов на USB", 720, 400},
						{"04-protect.png", "Проверка LUKS, Secure Boot и TPM", 720, 400},
					},
				},
			},
		},
		{
			Title: "Systems / Tools",
			Icon:  "tools",
			Projects: []Project{
				{
					Slug:    "spacewm",
					Name:    "spacewm",
					Tagline: "Wayland-композитор с нуля, где окна — это экраны в 3D-мире",
					Summary: "Рабочий стол, по которому можно ходить: каждое окно становится панелью в 3D-пространстве. Композитор и рендерер написаны на Rust.",
					Tags:    []string{"Rust", "Wayland", "OpenGL ES", "GLSL"},
					Repo:    gh + "spacewm",
					Facts: []Fact{
						{"Тип", "Wayland-композитор"},
						{"Язык", "Rust, шейдеры GLSL"},
						{"Библиотека", "smithay"},
						{"Система", "Arch Linux и производные"},
						{"Лицензия", "Пока не выбрана"},
					},
					Shots: []Shot{
						{"01-several-windows.webp", "Несколько окон в 3D-мире", 1280, 720},
						{"02-walking-up-to-a-window.webp", "Подход к окну терминала", 1280, 720},
						{"03-close-up-readable.webp", "Вблизи текст чёткий: пиксель в пиксель", 1280, 720},
						{"07-desert-town.webp", "Мир по умолчанию — пустынный город", 1280, 720},
					},
				},
				{
					Slug:    "omaremote",
					Name:    "Omaremote",
					Tagline: "Управление компьютером из Telegram через защищённое Mini App",
					Summary: "Экран, терминал, файлы и питание компьютера с Omarchy — с телефона. Доступ только одному администратору, по PIN или Face ID.",
					Tags:    []string{"Go", "TypeScript", "Preact", "Telegram Mini App"},
					Repo:    gh + "omaremote",
					Release: gh + "omaremote/releases",
					Facts: []Fact{
						{"Тип", "Удалённое управление"},
						{"Сервис", "Go, systemd user service"},
						{"Mini App", "Preact, xterm.js, Vite"},
						{"Релиз", "v0.1.3: x86_64 и aarch64"},
						{"Лицензия", "MIT"},
					},
					Shots: []Shot{
						{"preview.webp", "Экран блокировки, главная и терминал в Telegram", 1920, 1305},
					},
				},
				{
					Slug:    "omaremote-omarchy-plugin",
					Lines:   []string{"удалённый доступ: вкл / выкл", "активные сессии и PIN", "проверка релиза по SHA-256", "кнопка паники"},
					Name:    "Omaremote: виджет для Omarchy",
					Tagline: "Пульт управления Omaremote в панели рабочего стола",
					Summary: "Настраивает бота, включает и выключает удалённый доступ, показывает, кто подключён, и даёт кнопку паники. Есть в каталоге плагинов Omarchy.",
					Tags:    []string{"QML", "Quickshell", "Shell"},
					Repo:    gh + "omaremote-omarchy-plugin",
					Facts: []Fact{
						{"Тип", "Виджет панели"},
						{"Язык", "QML, JavaScript, Shell"},
						{"Система", "Omarchy, x86_64 и aarch64"},
						{"Лицензия", "MIT"},
					},
				},
				{
					Slug:    "ytamp",
					Lines:   []string{"ytamp the weeknd starboy", "█ █ ▇ █ ▆ █ █ ▅ ▇ █ ▆ ▄ ▅ ▆ ▃ ▄ ▂", "1:42 ━━━━━━━━━━●━━━━━━━━━━ 3:50"},
					Name:    "ytamp",
					Tagline: "Музыкальный плеер YouTube для терминала",
					Summary: "Поиск, плейлисты, бесконечное радио, синхронный текст песен и настоящий спектр звука в одном TUI.",
					Tags:    []string{"Go", "Bubble Tea", "mpv", "PipeWire"},
					Repo:    gh + "ytamp",
					Facts: []Fact{
						{"Тип", "Терминальное приложение (TUI)"},
						{"Язык", "Go"},
						{"Зависимости", "mpv, yt-dlp"},
						{"Тесты", "40+ сценариев, fuzz, интеграция с mpv"},
						{"Лицензия", "MIT"},
					},
				},
			},
		},
	}
}

// projectPages builds the /projects/ index and one page per project.
func projectPages(year int, cssVer, jsVer string) []page {
	groups := projectGroups()
	pages := []page{{
		template: "projects.tmpl",
		out:      "projects/index.html",
		data: PageData{
			Title:         "My Projects — voidsecurity404",
			Description:   "Проекты voidsecurity404: инструменты для разведки, форензики и защиты, Wayland-композитор, удалённое управление и терминальные программы.",
			Active:        "projects",
			Year:          year,
			CSSVer:        cssVer,
			JSVer:         jsVer,
			ProjectGroups: groups,
		},
	}}

	var all []Project
	for _, g := range groups {
		all = append(all, g.Projects...)
	}
	for i := range all {
		p := &all[i]
		data := PageData{
			Title:       p.Name + " — voidsecurity404",
			Description: p.Summary,
			Active:      "projects",
			Year:        year,
			CSSVer:      cssVer,
			JSVer:       jsVer,
			Project:     p,
		}
		if i > 0 {
			data.Prev = &all[i-1]
		}
		if i < len(all)-1 {
			data.Next = &all[i+1]
		}
		pages = append(pages, page{
			template: "project.tmpl",
			body:     "projects/" + p.Slug + ".tmpl",
			out:      "projects/" + p.Slug + "/index.html",
			data:     data,
		})
	}
	return pages
}
