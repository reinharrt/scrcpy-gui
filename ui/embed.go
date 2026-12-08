package ui

import (
	"embed"
	"encoding/base64"
	"io/fs"
	"strings"
)

//go:embed index.html style.css app.js icons/copy.svg fonts/*.woff2
var assets embed.FS

func HTML() string {
	read := func(path string) string {
		content, err := assets.ReadFile(path)
		if err != nil {
			panic(err)
		}
		return string(content)
	}
	var icons strings.Builder
	entries, err := fs.Glob(assets, "icons/*.svg")
	if err != nil {
		panic(err)
	}
	for _, path := range entries {
		svg := read(path)
		start := strings.Index(svg, "<svg")
		open := strings.Index(svg[start:], ">") + start
		close := strings.LastIndex(svg, "</svg>")
		name := strings.TrimSuffix(strings.TrimPrefix(path, "icons/"), ".svg")
		icons.WriteString(`<symbol id="icon-` + name + `" viewBox="0 0 24 24">` + svg[open+1:close] + `</symbol>`)
	}
	html := strings.Replace(read("index.html"), "<!-- ICONS -->", icons.String(), 1)
	font, err := assets.ReadFile("fonts/PlusJakartaSansVariable.woff2")
	if err != nil {
		panic(err)
	}
	style := strings.Replace(read("style.css"), "__UI_FONT__", base64.StdEncoding.EncodeToString(font), 1)
	html = strings.Replace(html, "/* APP_STYLE */", style, 1)
	return strings.Replace(html, "/* APP_SCRIPT */", read("app.js"), 1)
}
