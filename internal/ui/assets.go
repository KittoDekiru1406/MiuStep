// Package ui embeds a self-contained settings page, with no external assets.
package ui

import _ "embed"

//go:embed index.html
var Page []byte

//go:embed theme.css
var Theme []byte

//go:embed settings.js
var Script []byte

//go:embed vi.json
var Vietnamese []byte

//go:embed app.js
var App []byte

//go:embed samples.js
var Samples []byte

//go:embed motion.js
var Motion []byte
