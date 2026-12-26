package main

import "strings"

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
	Card    string   // card image in the same folder, when no single shot fits (phone screens)
	Lines   []string // text cover for projects without screenshots
}

// Clip reports whether the shot is an animated recording.
func (s Shot) Clip() bool { return strings.HasSuffix(s.Src, ".gif") }

// Cover is the still shown on the card: recordings are too heavy for a list.
func (p Project) Cover() *Shot {
	if p.Card != "" {
		return &Shot{Src: p.Card, W: 1280, H: 800}
	}
	for i := range p.Shots {
		if !p.Shots[i].Clip() {
			return &p.Shots[i]
		}
	}
	return nil
}

// Phone reports whether the shots are portrait phone screens.
func (p Project) Phone() bool { return len(p.Shots) > 0 && p.Shots[0].H > p.Shots[0].W*3/2 }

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
					Slug:    "red-team-lab",
					Name:    "Red Teamer Labs",
					Tagline: "Намеренно уязвимая сеть-полигон: полная цепочка атаки от разведки до захвата на своей машине",
					Summary: "Сеть из 7 устройств в Docker/Podman, которую атакуешь изнутри. Сегментация (DMZ + изолированный внутренний сегмент), реалистичные уязвимости и единая цепочка: разведка → утечка конфига и взлом хеша → RCE на роутере → пивотинг → IDOR и path traversal → кража учёток → RCE на IP-камере.",
					Tags:    []string{"Docker", "Flask", "Network Pivoting", "RCE", "IDOR"},
					Repo:    gh + "red-team-lab",
					Shots: []Shot{
						{"network.webp", "Карта сети: два сегмента, устройства и путь атаки", 1600, 1060},
						{"killchain.webp", "Цепочка атаки по шагам: от разведки до захвата камеры", 1600, 600},
					},
					Facts: []Fact{
						{"Тип", "Уязвимая сеть-полигон"},
						{"Платформа", "Docker Compose / rootless Podman"},
						{"Устройства", "7 контейнеров, 2 сегмента сети"},
						{"Сервисы", "Flask, Samba, DVWA, mediamtx + ffmpeg"},
						{"Цепочка", "recon → crack → RCE → pivot → loot"},
						{"Назначение", "Обучение, только авторизованно"},
						{"Лицензия", "MIT"},
					},
				},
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
						{"demo.gif", "Обзор, находки, холст и таблица на встроенных демо-данных", 960, 600},
						{"overview.webp", "Обзор: общий риск и что исправить первым", 1280, 800},
						{"graph.webp", "Холст: каждый хост со своими портами, сервисами и проблемами", 1280, 800},
						{"finding.webp", "Находка с доказательством и способом исправления", 1280, 800},
						{"table.webp", "Таблица всех найденных объектов", 1280, 800},
					},
				},
				{
					Slug:    "google-dorker",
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
					Shots: []Shot{
						{"report.gif", "HTML-отчёт: поиск, фильтры по риску и готовые ссылки", 900, 660},
						{"report.webp", "Отчёт по example.com: 43 дорка в 11 категориях", 900, 660},
						{"filter.webp", "Фильтрация дорков в отчёте", 900, 660},
						{"term.gif", "Запуск в терминале: от домена до отчёта", 900, 650},
						{"terminal.webp", "Итог работы и сохранённые файлы", 960, 694},
					},
				},
				{
					Slug:    "secgram",
					Name:    "SecGram",
					Tagline: "Клиент Telegram с инструментами безопасности для SOC, CERT и обычных пользователей",
					Summary: "Форк Telegram Desktop: проверка ссылок и файлов, извлечение IOC, экспорт доказательств, защита аккаунта и приватность — прямо в мессенджере.",
					Tags:    []string{"C++", "Qt", "SOC / CERT", "DFIR"},
					Repo:    gh + "secgram",
					Release: gh + "secgram/releases",
					Lines:   []string{"ссылки: гомоглифы, редиректы, фишинг", "файлы: APK, PDF, PE, ZIP, VBA", "IOC: STIX 2.1, MISP, TheHive", "журнал: AES-256-GCM"},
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
					Name:    "SecGram для Android",
					Tagline: "Мобильная версия SecGram на основе Telegram для Android",
					Summary: "Ставится рядом с официальным Telegram под своим идентификатором. Проверяет ссылки и APK до открытия, защищает код входа, сохраняет удалённые сообщения и чистит метаданные.",
					Tags:    []string{"Java", "Android", "CI/CD"},
					Repo:    gh + "secgram-android",
					Release: gh + "secgram-android/releases",
					Lines:   []string{"ссылки, APK и коды входа под защитой", "удалённые сообщения остаются в чате", "ghost-режим и чистка метаданных", "обновление только с тем же ключом"},
					Facts: []Fact{
						{"Тип", "Мобильный клиент Telegram"},
						{"Основа", "Telegram для Android 13.1.1"},
						{"Релиз", "v1.0.3: универсальный APK"},
						{"Идентификатор", "uz.secgram.app"},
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
						{"demo.gif", "Сброс пароля Linux: запись с загруженного ISO в виртуальной машине", 1024, 600},
						{"menu.webp", "Главное меню сразу показывает найденные системы", 1024, 600},
						{"disks.webp", "Диски и разделы: опасные действия выделены красным", 1024, 600},
						{"forensics.webp", "Раздел форензики", 1024, 600},
						{"done.webp", "Пароль сброшен, резервная копия shadow сохранена", 1024, 600},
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
						{"demo.gif", "Прогулка к окнам, работа в терминале и режим «сидя»", 800, 450},
						{"windows.webp", "Несколько живых окон в 3D-мире", 1280, 720},
						{"typing.webp", "Работа в окне: текст чёткий, пиксель в пиксель", 1280, 720},
						{"settings.webp", "Настройки мира, окон и управления", 1280, 720},
						{"keys.webp", "Справка по клавишам", 1280, 720},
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
					Card: "card.webp",
					Shots: []Shot{
						{"demo.gif", "От ввода PIN до терминала и файлов", 400, 820},
						{"lock.webp", "Экран блокировки с PIN", 600, 1230},
						{"home.webp", "Главная: состояние компьютера", 600, 1230},
						{"screen.webp", "Экран и удалённое управление", 600, 1230},
						{"terminal.webp", "Терминал в телефоне", 600, 1230},
						{"files.webp", "Файлы", 600, 1230},
						{"more.webp", "Остальные разделы", 600, 1230},
						{"security.webp", "Безопасность и открытые панели", 600, 1230},
					},
				},
				{
					Slug:    "omaremote-omarchy-plugin",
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
					Shots: []Shot{
						{"demo.gif", "Выключение и включение доступа, удаление и установка PIN", 720, 768},
						{"panel.webp", "Панель виджета в баре", 1280, 960},
						{"confirm.webp", "Удаление PIN требует второго нажатия", 1280, 960},
					},
				},
				{
					Slug:    "ytamp",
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
					Shots: []Shot{
						{"demo.gif", "Поиск, воспроизведение, очередь и смена темы", 900, 606},
						{"playing.webp", "Результаты поиска и спектр играющего трека", 1032, 694},
						{"queue.webp", "Очередь", 1032, 694},
						{"start.webp", "Первый запуск", 1032, 694},
						{"help.webp", "Справка по клавишам", 1032, 694},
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
