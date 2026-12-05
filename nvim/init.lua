-- Plugins (vim.pack clones missing ones on startup; `dot install vim` updates them)
vim.pack.add({
  "https://github.com/lifepillar/vim-solarized8",
  "https://github.com/mg979/vim-visual-multi",
  "https://github.com/vim-airline/vim-airline",
  "https://github.com/vim-airline/vim-airline-themes",
}, { confirm = false })

local o = vim.opt

-- Use the terminal palette (Neovim defaults to truecolor) so colors match Vim and the terminal theme
o.termguicolors = false
o.background = "dark"
pcall(vim.cmd.colorscheme, "solarized8")

-- Neovim merges the statusline fill's reverse attribute into airline's segments, inverting them
vim.api.nvim_create_autocmd({ "VimEnter", "ColorScheme" }, {
  callback = function()
    vim.cmd("hi StatusLine cterm=NONE gui=NONE | hi StatusLineNC cterm=NONE gui=NONE")
  end,
})

-- Make bg transparent (inherit parent)
vim.cmd("hi Normal ctermbg=none guibg=NONE | hi NonText ctermbg=none guibg=NONE")

-- Use a POSIX shell so shell commands work correctly (login shell is fish)
o.shell = "/bin/zsh"
o.modeline = true
o.modelines = 4
o.number = true
o.cursorline = true
o.tabstop = 2
o.shiftwidth = 0 -- indent by the tab width
o.hidden = true
o.undofile = true
o.clipboard = "unnamed" -- share the macOS clipboard
o.scrolloff = 5
o.smartcase = true
o.ignorecase = true
o.updatetime = 300
o.list = true
o.listchars = { tab = "▸ ", trail = "·", eol = "¬", nbsp = "_" }
o.hlsearch = true
o.incsearch = true
o.laststatus = 2
o.mouse = "a"
o.errorbells = false
o.startofline = false
o.shortmess = "atI"
o.title = true

vim.g.airline_powerline_fonts = 1

-- opt+delete: delete word
vim.keymap.set("i", "<M-BS>", "<C-w>")
-- cmd+left/right: line start/end (Ghostty sends Ctrl-A/E)
vim.keymap.set("i", "<C-a>", "<Home>")
vim.keymap.set("i", "<C-e>", "<End>")
-- opt+left/right: word motion
vim.keymap.set("i", "<M-b>", "<C-Left>")
vim.keymap.set("i", "<M-f>", "<C-Right>")
vim.keymap.set("i", "<M-Left>", "<C-Left>")
vim.keymap.set("i", "<M-Right>", "<C-Right>")
