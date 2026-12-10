package dotfiles

import "embed"

// FS contains the runtime dotfiles shipped with dot.
//
//go:embed all:config
var FS embed.FS
