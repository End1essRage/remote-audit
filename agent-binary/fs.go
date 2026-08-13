package templates

import "embed"

// Берем только скрипты

//go:embed agent
var FS embed.FS
