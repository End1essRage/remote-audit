package templates

import "embed"

// Берем только скрипты

//go:embed *.sh
var FS embed.FS
