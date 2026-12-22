-- Plugins (vim.pack clones missing ones on startup; `:lua vim.pack.update()` updates them)
vim.pack.add({
  {
    src = "https://github.com/navarasu/onedark.nvim",
    version = "b011f0eb58f2ffb2d84dc10017e28f3adf6db5a3",
  },
  {
    src = "https://github.com/mg979/vim-visual-multi",
    version = "a6975e7c1ee157615bbc80fc25e4392f71c344d4",
  },
  {
    src = "https://github.com/nvim-lualine/lualine.nvim",
    version = "221ce6b2d999187044529f49da6554a92f740a96",
  },
}, { confirm = false })

local o = vim.opt

require("onedark").setup({ style = "darker" })
require("onedark").load()

require("lualine").setup({ options = { theme = "onedark" } })

-- Make bg transparent (inherit parent)
vim.cmd("hi Normal ctermbg=none guibg=NONE | hi NonText ctermbg=none guibg=NONE | hi EndOfBuffer ctermbg=none guibg=NONE")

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

-- opt+delete: delete word
vim.keymap.set("i", "<M-BS>", "<C-w>")
-- cmd+left/right: line start/end (the terminal sends Ctrl-A/E)
vim.keymap.set({ "n", "x", "o", "i", "c" }, "<C-a>", "<Home>")
vim.keymap.set({ "n", "x", "o", "i", "c" }, "<C-e>", "<End>")
-- opt+left/right: word motion
for _, mapping in ipairs({
  { "<M-b>", "b", "<C-Left>" },
  { "<M-Left>", "b", "<C-Left>" },
  { "<M-f>", "w", "<C-Right>" },
  { "<M-Right>", "w", "<C-Right>" },
}) do
  local key, motion, arrow = unpack(mapping)
  vim.keymap.set({ "n", "x", "o" }, key, motion)
  vim.keymap.set({ "i", "c" }, key, arrow)
end
