// voidsecurity404.github.io — static site generator.
//
// Reads HTML templates from templates/ and static assets from static/,
// renders every page into dist/ as plain HTML, and copies the static tree
// alongside it. The output in dist/ is what GitHub Pages serves.
//
//	go run .     # build the site into ./dist
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"html/template"
	"io"
	"os"
	"path/filepath"
	"time"
)

// Certificate is one entry on the /certificates/ page.
// To add a certificate, append to the slice in buildPages below.
type Certificate struct {
	Title    string
	Issuer   string
	Date     string
	Duration string
	Image    string // path under /certificates/
	PDF      string
	Verify   string
}

// PageData is passed to every template.
type PageData struct {
	Title        string // final <title> text
	Description  string
	Active       string // nav key: "home" | "about" | "projects" | "certificates"
	Home         bool
	Year         int
	CSSVer       string // cache-busting hash for /css/global.css
	JSVer        string // cache-busting hash for /js/matrix.js
	Certificates []Certificate

	ProjectGroups []ProjectGroup // /projects/
	Project       *Project       // /projects/<slug>/
	Prev, Next    *Project       // neighbours of Project, nil at the ends
}

// page ties a template file and output path to its data.
type page struct {
	template string // file under templates/, e.g. "index.tmpl"
	body     string // optional extra file under templates/ defining "body"
	out      string // path under dist/, e.g. "index.html"
	data     PageData
}

const (
	srcTemplates = "templates"
	srcStatic    = "static"
	outDir       = "dist"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "build error:", err)
		os.Exit(1)
	}
}

func run() error {
	year := time.Now().Year()

	// Clean and recreate the output directory.
	if err := os.RemoveAll(outDir); err != nil {
		return err
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}

	// Shared layout: base + header + footer partials, with helper funcs.
	funcs := template.FuncMap{
		"icon": iconFn,
		"logo": logoFn,
	}
	layout := template.Must(
		template.New("layout").Funcs(funcs).ParseFiles(
			filepath.Join(srcTemplates, "base.tmpl"),
			filepath.Join(srcTemplates, "header.tmpl"),
			filepath.Join(srcTemplates, "footer.tmpl"),
		),
	)

	cssVer := hashFile(filepath.Join(srcStatic, "css", "global.css"))
	jsVer := hashFile(filepath.Join(srcStatic, "js", "matrix.js"))

	pages := append(buildPages(year, cssVer, jsVer), projectPages(year, cssVer, jsVer)...)
	for _, p := range pages {
		if err := render(layout, p); err != nil {
			return fmt.Errorf("render %s: %w", p.template, err)
		}
		fmt.Printf("  rendered  %s\n", filepath.Join(outDir, p.out))
	}

	if err := copyTree(srcStatic, outDir); err != nil {
		return fmt.Errorf("copy static: %w", err)
	}
	fmt.Printf("  copied    %s/ -> %s/\n", srcStatic, outDir)

	fmt.Printf("done: %d page(s) built in %s/\n", len(pages), outDir)
	return nil
}

func buildPages(year int, cssVer, jsVer string) []page {
	const desc = "Портфолио web-пентеста: сертификаты и навыки в области информационной безопасности."

	certs := []Certificate{
		{
			Title:    "Pre Security Learning Path",
			Issuer:   "TryHackMe",
			Date:     "28 сентября 2026",
			Duration: "19 часов 10 минут",
			Image:    "/certificates/thm-pre-security.png",
			PDF:      "/certificates/thm-pre-security.pdf",
			Verify:   "https://tryhackme.com/p/voidsecurity",
		},
	}

	return []page{
		{
			template: "index.tmpl",
			out:      "index.html",
			data: PageData{
				Title:       "voidsecurity404 — web pentest portfolio",
				Description: desc,
				Active:      "home",
				Home:        true,
				Year:        year,
				CSSVer:      cssVer,
				JSVer:       jsVer,
			},
		},
		{
			template: "about.tmpl",
			out:      filepath.Join("about", "index.html"),
			data: PageData{
				Title:       "Обо мне — voidsecurity404",
				Description: desc,
				Active:      "about",
				Year:        year,
				CSSVer:      cssVer,
				JSVer:       jsVer,
			},
		},
		{
			template: "certificates.tmpl",
			out:      filepath.Join("certificates", "index.html"),
			data: PageData{
				Title:        "Сертификаты — voidsecurity404",
				Description:  "Сертификаты в области информационной безопасности: TryHackMe, Pre Security.",
				Active:       "certificates",
				Year:         year,
				CSSVer:       cssVer,
				JSVer:        jsVer,
				Certificates: certs,
			},
		},
	}
}

// hashFile returns a short content hash used to cache-bust an asset URL.
// If the file can't be read, it falls back to a timestamp so a deploy still
// produces a fresh URL rather than failing the build.
func hashFile(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Sprintf("%d", time.Now().Unix())
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])[:10]
}

// render clones the shared layout, adds the page's own content template
// (each defines "content"), and writes the executed "base" to dist.
func render(layout *template.Template, p page) error {
	t, err := layout.Clone()
	if err != nil {
		return err
	}
	files := []string{filepath.Join(srcTemplates, p.template)}
	if p.body != "" {
		files = append(files, filepath.Join(srcTemplates, p.body))
	}
	if _, err := t.ParseFiles(files...); err != nil {
		return err
	}

	dst := filepath.Join(outDir, p.out)
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	f, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer f.Close()

	return t.ExecuteTemplate(f, "base", p.data)
}

// copyTree copies every file under src into dst, preserving sub-paths.
func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		return copyFile(path, target)
	})
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}
