package main

import (
	"fmt"
	"html/template"
)

// icons holds the inner SVG markup (paths only) for each named glyph.
// They are wrapped by a <svg> element in the templates.
var icons = map[string]template.HTML{
	"home":     `<path d="M3 10.5L12 3l9 7.5"/><path d="M5 9.5V21h14V9.5"/><path d="M10 21v-6h4v6"/>`,
	"user":     `<circle cx="12" cy="8" r="4"/><path d="M4 21c0-4 3.6-7 8-7s8 3 8 7"/>`,
	"projects": `<path d="M3 6.5A1.5 1.5 0 0 1 4.5 5H9l2.5 3h8A1.5 1.5 0 0 1 21 9.5v8a1.5 1.5 0 0 1-1.5 1.5h-15A1.5 1.5 0 0 1 3 17.5z"/><path d="M8 13h8"/>`,
	"cert":     `<circle cx="12" cy="9" r="5"/><path d="M9 13.5L8 21l4-2 4 2-1-7.5"/>`,
	"skills":   `<path d="M12 2l3 6 7 1-5 5 1 7-6-3-6 3 1-7-5-5 7-1z"/>`,
	"tools":    `<path d="M14.7 6.3a4 4 0 0 0-5.4 5.4L3 18l3 3 6.3-6.3a4 4 0 0 0 5.4-5.4l-2.9 2.9-2.1-2.1z"/>`,
	"method":   `<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/>`,
	"labs":     `<path d="M9 3h6M10 3v6l-5 9a2 2 0 0 0 1.7 3h10.6a2 2 0 0 0 1.7-3l-5-9V3"/><path d="M7 15h10"/>`,
	"target":   `<circle cx="12" cy="12" r="9"/><circle cx="12" cy="12" r="5"/><circle cx="12" cy="12" r="1"/>`,
	"contact":  `<path d="M4 4h16v16H4z"/><path d="M4 7l8 6 8-6"/>`,
	"code":     `<path d="M14 4l-4 16M6 8l-4 4 4 4M18 8l4 4-4 4"/>`,
	"globe":    `<circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3a14 14 0 0 1 0 18M12 3a14 14 0 0 0 0 18"/>`,
	"thm":      `<path d="M5 21V4"/><path d="M5 4h12l-2.5 4.5L17 13H5"/>`,
	"github":   `<path fill="currentColor" stroke="none" d="M12 2C6.477 2 2 6.484 2 12.017c0 4.425 2.865 8.18 6.839 9.504.5.092.682-.217.682-.483 0-.237-.008-.868-.013-1.703-2.782.605-3.369-1.343-3.369-1.343-.454-1.158-1.11-1.466-1.11-1.466-.908-.62.069-.608.069-.608 1.003.07 1.531 1.032 1.531 1.032.892 1.53 2.341 1.088 2.91.832.092-.647.35-1.088.636-1.338-2.22-.253-4.555-1.113-4.555-4.951 0-1.093.39-1.988 1.029-2.688-.103-.253-.446-1.272.098-2.65 0 0 .84-.27 2.75 1.026A9.564 9.564 0 0112 6.844c.85.004 1.705.115 2.504.337 1.909-1.296 2.747-1.027 2.747-1.027.546 1.379.202 2.398.1 2.651.64.7 1.028 1.595 1.028 2.688 0 3.848-2.339 4.695-4.566 4.943.359.309.678.92.678 1.855 0 1.338-.012 2.419-.012 2.747 0 .268.18.58.688.482A10.019 10.019 0 0022 12.017C22 6.484 17.522 2 12 2z"/>`,
}

// iconFn returns the inner SVG for a named glyph (used as {{icon "user"}}).
func iconFn(name string) template.HTML {
	return icons[name]
}

// logoFn renders the circular ">_void" brand mark at the given size.
func logoFn(size int, class string) template.HTML {
	return template.HTML(fmt.Sprintf(`<svg class="%s" width="%d" height="%d" viewBox="0 0 200 200" fill="none" xmlns="http://www.w3.org/2000/svg" role="img" aria-label="voidsecurity404">`+
		`<circle cx="100" cy="100" r="92" stroke="#e2e8f0" stroke-width="4" fill="#020617"/>`+
		`<circle cx="100" cy="100" r="84" stroke="rgba(167,139,250,0.25)" stroke-width="1.5"/>`+
		`<text x="100" y="108" text-anchor="middle" font-family="'Fira Code', monospace" font-weight="700" font-size="42" fill="#e2e8f0">&gt;_</text>`+
		`<text x="100" y="138" text-anchor="middle" font-family="'Fira Code', monospace" font-weight="500" font-size="17" letter-spacing="1" fill="#a78bfa">void</text>`+
		`</svg>`, template.HTMLEscapeString(class), size, size))
}
