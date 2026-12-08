#!/usr/bin/env bash
#
# setup-nvim.sh — one-shot Neovim IDE setup for Python, Ruby and Go.
#
# Installs system deps (macOS/Homebrew, or Linux apt/dnf/pacman), writes a
# modular lazy.nvim config to ~/.config/nvim, then syncs plugins, LSP servers,
# formatters, debuggers and treesitter parsers headlessly.
#
# Usage:
#   ./setup-nvim.sh                 # full install
#   ./setup-nvim.sh --skip-packages # only write config + sync plugins
#   ./setup-nvim.sh --skip-config   # only install system packages
#   ./setup-nvim.sh --skip-sync     # don't run the headless plugin sync
#   ./setup-nvim.sh -h
#
# Safe to re-run: an existing ~/.config/nvim is moved to nvim.bak.<timestamp>.

set -euo pipefail

CONFIG_HOME="${XDG_CONFIG_HOME:-$HOME/.config}"
NVIM_DIR="$CONFIG_HOME/nvim"
MIN_NVIM_MAJOR=0
MIN_NVIM_MINOR=11

DO_PACKAGES=1
DO_CONFIG=1
DO_SYNC=1

log()  { printf '\033[1;34m==>\033[0m %s\n' "$*"; }
warn() { printf '\033[1;33mWARN:\033[0m %s\n' "$*" >&2; }
die()  { printf '\033[1;31mERROR:\033[0m %s\n' "$*" >&2; exit 1; }
have() { command -v "$1" >/dev/null 2>&1; }

usage() { sed -n '2,17p' "$0" | sed 's/^# \{0,1\}//'; }

for arg in "$@"; do
  case "$arg" in
    --skip-packages) DO_PACKAGES=0 ;;
    --skip-config)   DO_CONFIG=0 ;;
    --skip-sync)     DO_SYNC=0 ;;
    -h|--help)       usage; exit 0 ;;
    *) die "Unknown option: $arg (try --help)" ;;
  esac
done

OS="$(uname -s)"
ARCH="$(uname -m)"

nvim_version_ok() {
  have nvim || return 1
  local major minor
  read -r major minor < <(nvim --version | sed -n '1s/^NVIM v\([0-9]*\)\.\([0-9]*\).*/\1 \2/p')
  [[ -n "${major:-}" ]] || return 1
  (( major > MIN_NVIM_MAJOR )) || (( major == MIN_NVIM_MAJOR && minor >= MIN_NVIM_MINOR ))
}

install_macos() {
  have brew || die "Homebrew not found. Install it from https://brew.sh then re-run."
  log "Installing packages with Homebrew"
  local formulae=(neovim ripgrep fzf fd git gh go python node)
  for f in "${formulae[@]}"; do
    if brew list --formula "$f" >/dev/null 2>&1; then
      echo "  $f already installed"
    else
      brew install "$f"
    fi
  done
  brew install --cask font-jetbrains-mono-nerd-font >/dev/null 2>&1 \
    || warn "Could not install JetBrainsMono Nerd Font; install a Nerd Font manually for icons."
}

install_neovim_linux_tarball() {
  local asset
  case "$ARCH" in
    x86_64)        asset="nvim-linux-x86_64.tar.gz" ;;
    aarch64|arm64) asset="nvim-linux-arm64.tar.gz" ;;
    *) die "Unsupported architecture for the Neovim tarball: $ARCH" ;;
  esac
  log "Installing latest Neovim release ($asset) to ~/.local/nvim"
  local tmp; tmp="$(mktemp -d)"
  curl -fsSL -o "$tmp/$asset" "https://github.com/neovim/neovim/releases/latest/download/$asset"
  mkdir -p "$HOME/.local/bin" "$HOME/.local/nvim"
  rm -rf "$HOME/.local/nvim"/*
  tar -xzf "$tmp/$asset" -C "$HOME/.local/nvim" --strip-components=1
  ln -sf "$HOME/.local/nvim/bin/nvim" "$HOME/.local/bin/nvim"
  rm -rf "$tmp"
  export PATH="$HOME/.local/bin:$PATH"
}

install_linux() {
  log "Installing packages for Linux"
  if have apt-get; then
    sudo apt-get update
    sudo apt-get install -y git curl unzip tar gcc make ripgrep fzf fd-find \
      golang-go python3 python3-venv python3-pip nodejs npm xclip gh
    # Debian/Ubuntu ship fd as "fdfind"
    mkdir -p "$HOME/.local/bin"
    have fd || ln -sf "$(command -v fdfind)" "$HOME/.local/bin/fd"
  elif have dnf; then
    sudo dnf install -y git curl unzip tar gcc make ripgrep fzf fd-find \
      golang python3 python3-pip nodejs npm xclip gh
  elif have pacman; then
    sudo pacman -Sy --needed --noconfirm git curl unzip tar gcc make ripgrep fzf fd \
      go python python-pip nodejs npm xclip github-cli
  else
    die "No supported package manager found (apt, dnf, pacman). Install deps manually."
  fi
  export PATH="$HOME/.local/bin:$PATH"
  nvim_version_ok || install_neovim_linux_tarball
}

install_packages() {
  case "$OS" in
    Darwin) install_macos ;;
    Linux)  install_linux ;;
    *) die "Unsupported OS: $OS" ;;
  esac

  nvim_version_ok || die "Neovim >= ${MIN_NVIM_MAJOR}.${MIN_NVIM_MINOR} is required but not found on PATH."

  # Ruby is deliberately left to your version manager (rbenv/mise/asdf).
  if have ruby; then
    local rv; rv="$(ruby -e 'print RUBY_VERSION')"
    case "$rv" in
      0.*|1.*|2.*) warn "Ruby $rv is too old for ruby-lsp/rubocop via Mason. Activate Ruby >= 3.0 (rbenv/mise) and re-run with --skip-packages." ;;
    esac
  else
    warn "Ruby not found; ruby-lsp and rubocop won't install until a Ruby >= 3.0 is on PATH."
  fi
}

put() { mkdir -p "$(dirname "$1")"; cat > "$1"; }

write_config() {
  if [[ -e "$NVIM_DIR" ]]; then
    local backup="${NVIM_DIR}.bak.$(date +%Y%m%d%H%M%S)"
    log "Backing up existing config to $backup"
    mv "$NVIM_DIR" "$backup"
  fi
  log "Writing config to $NVIM_DIR"

  put "$NVIM_DIR/init.lua" <<'EOF'
require("config.options")
require("config.keymaps")
require("config.lazy")
EOF

  put "$NVIM_DIR/lua/config/options.lua" <<'EOF'
-- Leaders must be set before lazy.nvim loads.
vim.g.mapleader = " "
vim.g.maplocalleader = "\\"

local o = vim.opt
o.number = true
o.signcolumn = "yes"
o.cursorline = true
o.scrolloff = 8
o.termguicolors = true
o.mouse = "a"
o.clipboard = "unnamedplus"
o.ignorecase = true
o.smartcase = true
o.splitright = true
o.splitbelow = true
o.undofile = true
o.updatetime = 250
o.timeoutlen = 400
o.expandtab = true
o.shiftwidth = 2
o.tabstop = 2
o.smartindent = true
o.wrap = false
o.completeopt = { "menu", "menuone", "noselect" }
o.winborder = "rounded" -- Neovim 0.11+

vim.diagnostic.config({
  virtual_text = { spacing = 2, prefix = "●" },
  severity_sort = true,
  float = { border = "rounded" },
})
EOF

  put "$NVIM_DIR/lua/config/keymaps.lua" <<'EOF'
local map = vim.keymap.set

map("n", "<Esc>", "<cmd>nohlsearch<CR>")
map("n", "<leader>w", "<cmd>write<CR>", { desc = "Write" })
map("n", "<leader>q", "<cmd>quit<CR>", { desc = "Quit" })

map("n", "<C-h>", "<C-w>h")
map("n", "<C-j>", "<C-w>j")
map("n", "<C-k>", "<C-w>k")
map("n", "<C-l>", "<C-w>l")

map("v", "<", "<gv")
map("v", ">", ">gv")

map("v", "J", ":m '>+1<CR>gv=gv")
map("v", "K", ":m '<-2<CR>gv=gv")

map("n", "<leader>e", vim.diagnostic.open_float, { desc = "Line diagnostics" })

local function copy(text)
  vim.fn.setreg("+", text)
  vim.notify("Copied: " .. text)
end
map("n", "<leader>yp", function() copy(vim.fn.expand("%:.")) end, { desc = "Copy relative path" })
map("n", "<leader>yP", function() copy(vim.fn.expand("%:p")) end, { desc = "Copy full path" })
map("n", "<leader>yl", function() copy(vim.fn.expand("%:.") .. ":" .. vim.fn.line(".")) end, { desc = "Copy relative path:line" })

map("n", "<leader>gl", function() require("config.github").pr_for_line() end, { desc = "PR for current line" })
map("n", "<leader>gL", function() require("config.github").prs_for_file() end, { desc = "PRs for current file" })

vim.api.nvim_create_autocmd("FileType", {
  pattern = "go",
  callback = function(ev)
    local function go_run(flags)
      vim.cmd("write")
      local dir = vim.fn.shellescape(vim.fn.expand("%:p:h"))
      vim.cmd("botright 15split | terminal go -C " .. dir .. " run " .. flags .. " .")
    end
    vim.keymap.set("n", "<leader>rr", function() go_run("") end, { buffer = ev.buf, desc = "Go run package" })
    vim.keymap.set("n", "<leader>rR", function() go_run("-race") end, { buffer = ev.buf, desc = "Go run with -race" })
  end,
})

vim.api.nvim_create_autocmd("TextYankPost", {
  callback = function() vim.hl.on_yank() end,
})
EOF

  put "$NVIM_DIR/lua/config/github.lua" <<'EOF'
local M = {}

local function notify(msg, level)
  vim.notify(msg, level or vim.log.levels.INFO, { title = "GitHub" })
end

local function run(cmd, opts, on_ok, on_fail)
  vim.system(cmd, { cwd = opts.cwd, stdin = opts.stdin, text = true }, function(res)
    vim.schedule(function()
      if res.code == 0 then
        on_ok(res.stdout)
      elseif on_fail then
        on_fail()
      else
        notify(vim.trim(res.stderr ~= "" and res.stderr or res.stdout), vim.log.levels.ERROR)
      end
    end)
  end)
end

local function repo_root()
  local root = vim.fs.root(0, ".git")
  if not root then notify("Not in a git repository", vim.log.levels.WARN) end
  return root
end

local function prs_for_commit(sha, root, cb, on_fail)
  run({ "gh", "api", "repos/{owner}/{repo}/commits/" .. sha .. "/pulls" }, { cwd = root },
    function(out) cb(vim.json.decode(out)) end, on_fail)
end

function M.pr_for_line()
  local root = repo_root()
  if not root then return end
  local file = vim.api.nvim_buf_get_name(0)
  local line = vim.fn.line(".")
  local contents = table.concat(vim.api.nvim_buf_get_lines(0, 0, -1, false), "\n") .. "\n"
  run({ "git", "blame", "--porcelain", "--contents", "-", "-L", line .. "," .. line, "--", file },
    { cwd = root, stdin = contents }, function(out)
      local sha = out:match("^(%x+)")
      if not sha or sha:match("^0+$") then
        return notify("Line " .. line .. " isn't committed yet", vim.log.levels.WARN)
      end
      prs_for_commit(sha, root, function(prs)
        if #prs == 0 then
          return notify("No pull request found for commit " .. sha:sub(1, 10), vim.log.levels.WARN)
        end
        notify(("#%d %s"):format(prs[1].number, prs[1].title))
        vim.ui.open(prs[1].html_url)
      end)
    end)
end

function M.prs_for_file()
  local root = repo_root()
  if not root then return end
  local file = vim.api.nvim_buf_get_name(0)
  run({ "git", "log", "--follow", "--format=%H", "-n", "20", "--", file }, { cwd = root }, function(out)
    local shas = vim.split(vim.trim(out), "\n", { trimempty = true })
    if #shas == 0 then return notify("No commits for this file", vim.log.levels.WARN) end
    notify("Looking up pull requests for " .. #shas .. " commits…")
    local by_number, pending = {}, #shas
    local function done()
      pending = pending - 1
      if pending > 0 then return end
      local list = vim.tbl_values(by_number)
      if #list == 0 then return notify("No pull requests found", vim.log.levels.WARN) end
      table.sort(list, function(a, b) return a.number > b.number end)
      local entries, urls = {}, {}
      for _, pr in ipairs(list) do
        local entry = ("#%d  %s  (%s)"):format(pr.number, pr.title, pr.user and pr.user.login or "?")
        entries[#entries + 1] = entry
        urls[entry] = pr.html_url
      end
      require("fzf-lua").fzf_exec(entries, {
        prompt = "PRs for " .. vim.fn.fnamemodify(file, ":t") .. "> ",
        actions = {
          ["default"] = function(sel) vim.ui.open(urls[sel[1]]) end,
          ["ctrl-y"] = function(sel)
            vim.fn.setreg("+", urls[sel[1]])
            notify("Copied " .. urls[sel[1]])
          end,
        },
      })
    end
    for _, sha in ipairs(shas) do
      prs_for_commit(sha, root, function(prs)
        for _, pr in ipairs(prs) do by_number[pr.number] = pr end
        done()
      end, done)
    end
  end)
end

return M
EOF

  put "$NVIM_DIR/lua/config/lazy.lua" <<'EOF'
local lazypath = vim.fn.stdpath("data") .. "/lazy/lazy.nvim"
if not (vim.uv or vim.loop).fs_stat(lazypath) then
  local out = vim.fn.system({
    "git", "clone", "--filter=blob:none", "--branch=stable",
    "https://github.com/folke/lazy.nvim.git", lazypath,
  })
  if vim.v.shell_error ~= 0 then
    error("Failed to clone lazy.nvim:\n" .. out)
  end
end
vim.opt.rtp:prepend(lazypath)

require("lazy").setup({
  spec = { { import = "plugins" } },
  install = { colorscheme = { "catppuccin" } },
  checker = { enabled = false },
  change_detection = { notify = false },
})
EOF

  put "$NVIM_DIR/lua/plugins/ui.lua" <<'EOF'
local lsp_progress = {}

local function refresh_lualine()
  if package.loaded["lualine"] then
    require("lualine").refresh({ place = { "statusline" } })
  end
end

local function total_lsp_status()
  local active = {}
  local pct_sum, pct_count = 0, 0

  for client_id, tokens in pairs(lsp_progress) do
    local client = vim.lsp.get_client_by_id(client_id)
    if not client or client:is_stopped() then
      lsp_progress[client_id] = nil
    else
      for _, progress in pairs(tokens) do
        if progress.percentage then
          pct_sum = pct_sum + progress.percentage
          pct_count = pct_count + 1
          table.insert(active, string.format("%s %d%%", client.name, progress.percentage))
        else
          local label = progress.title or progress.message or "indexing"
          table.insert(active, string.format("%s: %s", client.name, label))
        end
      end
    end
  end

  if #active > 0 then
    local avg = pct_count > 1 and string.format(" [%d%%]", math.floor(pct_sum / pct_count)) or ""
    local text = string.format("󰑮 LSP%s: %s", avg, table.concat(active, " | "))
    return text:gsub("%%", "%%%%")
  end

  local clients = vim.lsp.get_clients({ bufnr = 0 })
  if #clients == 0 then
    return ""
  end

  local names = {}
  for _, client in ipairs(clients) do
    table.insert(names, client.name)
  end
  return ("󰄬 " .. table.concat(names, ", ")):gsub("%%", "%%%%")
end

return {
  {
    "catppuccin/nvim",
    name = "catppuccin",
    priority = 1000,
    config = function()
      require("catppuccin").setup({ flavour = "mocha" })
      vim.cmd.colorscheme("catppuccin")
    end,
  },
  { "nvim-tree/nvim-web-devicons", lazy = true },
  {
    "nvim-lualine/lualine.nvim",
    event = "VeryLazy",
    init = function()
      local group = vim.api.nvim_create_augroup("lualine_total_lsp_progress", { clear = true })

      vim.api.nvim_create_autocmd("LspProgress", {
        group = group,
        callback = function(ev)
          local client_id = ev.data.client_id
          local params = ev.data.params
          if not params or not params.value then
            return
          end

          local token = params.token
          local value = params.value

          lsp_progress[client_id] = lsp_progress[client_id] or {}
          if value.kind == "end" then
            lsp_progress[client_id][token] = nil
            if not next(lsp_progress[client_id]) then
              lsp_progress[client_id] = nil
            end
          else
            local prev = lsp_progress[client_id][token] or {}
            lsp_progress[client_id][token] = {
              title = value.title or prev.title,
              message = value.message or prev.message,
              percentage = value.percentage or prev.percentage,
            }
          end

          refresh_lualine()
        end,
      })

      vim.api.nvim_create_autocmd({ "LspAttach", "LspDetach" }, {
        group = group,
        callback = refresh_lualine,
      })
    end,
    opts = {
      options = { theme = "catppuccin", globalstatus = true },
      sections = {
        lualine_x = {
          total_lsp_status,
          "encoding",
          "fileformat",
          "filetype",
        },
      },
    },
  },
  {
    "lukas-reineke/indent-blankline.nvim",
    main = "ibl",
    event = { "BufReadPost", "BufNewFile" },
    opts = { scope = { enabled = false } },
  },
  {
    "folke/which-key.nvim",
    event = "VeryLazy",
    opts = {
      spec = {
        { "<leader>f", group = "find" },
        { "<leader>g", group = "git" },
        { "<leader>h", group = "hunks" },
        { "<leader>d", group = "debug" },
        { "<leader>t", group = "test" },
        { "<leader>x", group = "diagnostics" },
        { "<leader>c", group = "code" },
      },
    },
  },
  {
    "folke/trouble.nvim",
    cmd = "Trouble",
    opts = {},
    keys = {
      { "<leader>xx", "<cmd>Trouble diagnostics toggle<cr>", desc = "Workspace diagnostics" },
      { "<leader>xb", "<cmd>Trouble diagnostics toggle filter.buf=0<cr>", desc = "Buffer diagnostics" },
      { "<leader>xq", "<cmd>Trouble qflist toggle<cr>", desc = "Quickfix list" },
      { "<leader>xs", "<cmd>Trouble symbols toggle<cr>", desc = "Symbols" },
    },
  },
}
EOF

  put "$NVIM_DIR/lua/plugins/fzf.lua" <<'EOF'
return {
  "ibhagwan/fzf-lua",
  dependencies = { "nvim-tree/nvim-web-devicons" },
  cmd = "FzfLua",
  opts = {
    winopts = { preview = { layout = "flex" } },
    grep = { rg_glob = true }, -- allows: pattern  --*.py  to filter by glob
  },
  keys = {
    { "<leader>ff", "<cmd>FzfLua files<cr>", desc = "Find files" },
    { "<leader><space>", "<cmd>FzfLua files<cr>", desc = "Find files" },
    { "<leader>fg", "<cmd>FzfLua live_grep<cr>", desc = "Grep text (ripgrep)" },
    { "<leader>fw", "<cmd>FzfLua grep_cword<cr>", desc = "Grep word under cursor" },
    { "<leader>fw", "<cmd>FzfLua grep_visual<cr>", mode = "v", desc = "Grep selection" },
    { "<leader>fb", "<cmd>FzfLua buffers<cr>", desc = "Buffers" },
    { "<leader>fr", "<cmd>FzfLua resume<cr>", desc = "Resume last search" },
    { "<leader>fo", "<cmd>FzfLua oldfiles<cr>", desc = "Recent files" },
    { "<leader>fh", "<cmd>FzfLua helptags<cr>", desc = "Help" },
    { "<leader>fk", "<cmd>FzfLua keymaps<cr>", desc = "Keymaps" },
    { "<leader>fs", "<cmd>FzfLua lsp_document_symbols<cr>", desc = "Document symbols" },
    { "<leader>fS", "<cmd>FzfLua lsp_live_workspace_symbols<cr>", desc = "Workspace symbols" },
    { "<leader>fd", "<cmd>FzfLua diagnostics_workspace<cr>", desc = "Diagnostics" },
    { "<leader>gc", "<cmd>FzfLua git_commits<cr>", desc = "Git commits" },
    { "<leader>gs", "<cmd>FzfLua git_status<cr>", desc = "Git status" },
  },
}
EOF

  put "$NVIM_DIR/lua/plugins/lsp.lua" <<'EOF'
return {
  {
    "mason-org/mason.nvim",
    cmd = "Mason",
    build = ":MasonUpdate",
    opts = {},
  },
  {
    "WhoIsSethDaniel/mason-tool-installer.nvim",
    dependencies = { "mason-org/mason.nvim" },
    cmd = { "MasonToolsInstall", "MasonToolsInstallSync", "MasonToolsUpdate" },
    event = "VeryLazy",
    opts = {
      ensure_installed = {
        -- language servers
        "gopls",
        "basedpyright",
        "ruff",
        "ruby-lsp",
        "lua-language-server",
        -- formatters / linters
        "goimports",
        "gofumpt",
        "golangci-lint",
        "stylua",
        -- debuggers
        "delve",
        "debugpy",
      },
      run_on_start = true,
    },
  },
  {
    "neovim/nvim-lspconfig",
    event = { "BufReadPre", "BufNewFile" },
    dependencies = {
      "mason-org/mason.nvim",
      -- rubocop runs inside ruby-lsp with the project's bundle; the standalone server can't load project plugins.
      { "mason-org/mason-lspconfig.nvim", opts = { automatic_enable = { exclude = { "rubocop" } } } },
      "saghen/blink.cmp",
    },
    config = function()
      vim.lsp.config("*", {
        capabilities = require("blink.cmp").get_lsp_capabilities(),
      })

      vim.lsp.config("gopls", {
        settings = {
          gopls = {
            gofumpt = true,
            staticcheck = true,
            analyses = { unusedparams = true, shadow = true },
            hints = { parameterNames = true, assignVariableTypes = true },
          },
        },
      })

      vim.lsp.config("basedpyright", {
        settings = {
          basedpyright = {
            analysis = { typeCheckingMode = "standard" },
          },
        },
      })

      vim.lsp.config("lua_ls", {
        settings = {
          Lua = {
            diagnostics = { globals = { "vim" } },
            workspace = { checkThirdParty = false },
          },
        },
      })

      -- Ruby LSP defers definition/hover in `# typed:` files to Sorbet when sorbet-static is bundled.
      vim.lsp.config("sorbet", {
        cmd = { "bundle", "exec", "srb", "tc", "--lsp" },
        root_dir = function(bufnr, on_dir)
          local root = vim.fs.root(bufnr, { "sorbet" })
          if root and vim.uv.fs_stat(root .. "/sorbet/config") then
            on_dir(root)
          end
        end,
      })
      vim.lsp.enable("sorbet")

      -- Treesitter already highlights Ruby; ruby-lsp's late semantic-token replies to cancelled
      -- requests surface as NO_RESULT_CALLBACK_FOUND errors in large repos.
      vim.lsp.config("ruby_lsp", {
        on_init = function(client)
          client.server_capabilities.semanticTokensProvider = nil
        end,
      })

      vim.api.nvim_create_autocmd("LspAttach", {
        callback = function(args)
          local client = vim.lsp.get_client_by_id(args.data.client_id)
          local function map(keys, fn, desc)
            vim.keymap.set("n", keys, fn, { buffer = args.buf, desc = desc })
          end

          -- Let basedpyright own hover; ruff handles lint/format only
          if client and client.name == "ruff" then
            client.server_capabilities.hoverProvider = false
          end

          map("gd", "<cmd>FzfLua lsp_definitions<cr>", "Go to definition")
          map("gD", vim.lsp.buf.declaration, "Go to declaration")
          map("gr", "<cmd>FzfLua lsp_references<cr>", "References")
          map("gi", "<cmd>FzfLua lsp_implementations<cr>", "Implementations")
          map("gy", "<cmd>FzfLua lsp_typedefs<cr>", "Type definition")
          map("<leader>rn", vim.lsp.buf.rename, "Rename")
          map("<leader>ca", vim.lsp.buf.code_action, "Code action")
          map("<leader>cs", vim.lsp.buf.signature_help, "Signature help")

          if client and client:supports_method("textDocument/inlayHint") then
            map("<leader>ch", function()
              vim.lsp.inlay_hint.enable(not vim.lsp.inlay_hint.is_enabled({ bufnr = args.buf }), { bufnr = args.buf })
            end, "Toggle inlay hints")
          end
        end,
      })
    end,
  },
}
EOF

  put "$NVIM_DIR/lua/plugins/completion.lua" <<'EOF'
return {
  {
    "saghen/blink.cmp",
    version = "1.*", -- prebuilt fuzzy-matcher binaries
    event = { "InsertEnter", "CmdlineEnter" },
    dependencies = { "rafamadriz/friendly-snippets" },
    opts = {
      keymap = { preset = "enter" }, -- <CR> accepts, <C-space> opens, <C-n>/<C-p> navigate
      appearance = { nerd_font_variant = "mono" },
      completion = {
        documentation = { auto_show = true, auto_show_delay_ms = 300 },
      },
      sources = { default = { "lsp", "path", "snippets", "buffer" } },
      signature = { enabled = true },
    },
  },
}
EOF

  put "$NVIM_DIR/lua/plugins/treesitter.lua" <<'EOF'
return {
  {
    "nvim-treesitter/nvim-treesitter",
    branch = "master", -- stable, frozen API (the `main` branch is a full rewrite)
    build = ":TSUpdate",
    event = { "BufReadPost", "BufNewFile" },
    cmd = { "TSUpdate", "TSUpdateSync", "TSInstall" },
    dependencies = {
      { "nvim-treesitter/nvim-treesitter-textobjects", branch = "master" },
    },
    main = "nvim-treesitter.configs",
    opts = {
      ensure_installed = {
        "python", "ruby", "go", "gomod", "gosum", "gowork", "lua", "vim", "vimdoc",
        "bash", "json", "yaml", "toml", "markdown", "markdown_inline", "sql",
        "html", "css", "javascript", "typescript", "regex", "dockerfile",
        "gitcommit", "git_rebase", "diff", "query", "embedded_template",
      },
      highlight = { enable = true },
      indent = { enable = true },
      textobjects = {
        select = {
          enable = true,
          lookahead = true,
          keymaps = {
            af = "@function.outer",
            ["if"] = "@function.inner",
            ac = "@class.outer",
            ic = "@class.inner",
            aa = "@parameter.outer",
            ia = "@parameter.inner",
          },
        },
      },
    },
  },
}
EOF

  put "$NVIM_DIR/lua/plugins/format.lua" <<'EOF'
return {
  {
    "stevearc/conform.nvim",
    event = "BufWritePre",
    cmd = "ConformInfo",
    keys = {
      {
        "<leader>cf",
        function() require("conform").format({ async = true, lsp_format = "fallback" }) end,
        desc = "Format buffer",
      },
    },
    opts = {
      formatters_by_ft = {
        python = { "ruff_organize_imports", "ruff_format" },
        ruby = {}, -- falls back to ruby-lsp, which formats with the project's bundled rubocop
        go = { "goimports", "gofumpt" },
        lua = { "stylua" },
      },
      format_on_save = { timeout_ms = 3000, lsp_format = "fallback" },
    },
  },
  {
    "mfussenegger/nvim-lint",
    event = { "BufReadPost", "BufWritePost" },
    config = function()
      local lint = require("lint")
      -- Python and Ruby diagnostics come from ruff / ruby-lsp via LSP.
      lint.linters_by_ft = {
        go = { "golangcilint" },
      }
      vim.api.nvim_create_autocmd({ "BufWritePost", "BufReadPost" }, {
        callback = function() lint.try_lint() end,
      })
    end,
  },
}
EOF

  put "$NVIM_DIR/lua/plugins/git.lua" <<'EOF'
return {
  {
    "lewis6991/gitsigns.nvim",
    event = { "BufReadPost", "BufNewFile" },
    opts = {
      on_attach = function(buf)
        local gs = require("gitsigns")
        local function map(mode, l, r, desc)
          vim.keymap.set(mode, l, r, { buffer = buf, desc = desc })
        end
        map("n", "]h", function() gs.nav_hunk("next") end, "Next hunk")
        map("n", "[h", function() gs.nav_hunk("prev") end, "Prev hunk")
        map("n", "<leader>hs", gs.stage_hunk, "Stage hunk")
        map("n", "<leader>hr", gs.reset_hunk, "Reset hunk")
        map("n", "<leader>hp", gs.preview_hunk, "Preview hunk")
        map("n", "<leader>hb", function() gs.blame_line({ full = true }) end, "Blame line")
        map("n", "<leader>hB", gs.toggle_current_line_blame, "Toggle inline blame")
      end,
    },
  },
  {
    "tpope/vim-fugitive",
    dependencies = { "tpope/vim-rhubarb" },
    cmd = { "Git", "G", "Gdiffsplit", "GBrowse" },
    init = function()
      -- oil disables netrw, which :GBrowse otherwise uses to open URLs.
      vim.api.nvim_create_user_command("Browse", function(o) vim.ui.open(o.args) end, { nargs = 1 })
    end,
    keys = {
      { "<leader>gg", "<cmd>Git<cr>", desc = "Fugitive status" },
      { "<leader>go", "<cmd>.GBrowse<cr>", desc = "Open line on GitHub" },
      { "<leader>go", ":GBrowse<cr>", mode = "v", desc = "Open selection on GitHub" },
      { "<leader>gy", "<cmd>.GBrowse!<cr>", desc = "Copy GitHub URL for line" },
      { "<leader>gy", ":GBrowse!<cr>", mode = "v", desc = "Copy GitHub URL for selection" },
    },
  },
  {
    "sindrets/diffview.nvim",
    cmd = { "DiffviewOpen", "DiffviewFileHistory" },
    keys = {
      { "<leader>gd", "<cmd>DiffviewOpen<cr>", desc = "Diff view" },
      { "<leader>gh", "<cmd>DiffviewFileHistory %<cr>", desc = "File history" },
    },
  },
}
EOF

  put "$NVIM_DIR/lua/plugins/editing.lua" <<'EOF'
return {
  {
    "stevearc/oil.nvim",
    dependencies = { "nvim-tree/nvim-web-devicons" },
    lazy = false,
    opts = {
      default_file_explorer = true,
      view_options = { show_hidden = true },
    },
    keys = { { "-", "<cmd>Oil<cr>", desc = "Open parent directory" } },
  },
  {
    "ThePrimeagen/harpoon",
    branch = "harpoon2",
    dependencies = { "nvim-lua/plenary.nvim" },
    config = function()
      local harpoon = require("harpoon")
      harpoon:setup()
      vim.keymap.set("n", "<leader>a", function() harpoon:list():add() end, { desc = "Harpoon add" })
      vim.keymap.set("n", "<C-e>", function() harpoon.ui:toggle_quick_menu(harpoon:list()) end, { desc = "Harpoon menu" })
      for i = 1, 4 do
        vim.keymap.set("n", "<leader>" .. i, function() harpoon:list():select(i) end, { desc = "Harpoon file " .. i })
      end
    end,
  },
  {
    "folke/flash.nvim",
    event = "VeryLazy",
    opts = {},
    keys = {
      { "s", mode = { "n", "x", "o" }, function() require("flash").jump() end, desc = "Flash jump" },
      { "S", mode = { "n", "x", "o" }, function() require("flash").treesitter() end, desc = "Flash treesitter" },
    },
  },
  {
    "echasnovski/mini.nvim",
    version = false,
    event = "VeryLazy",
    config = function()
      require("mini.surround").setup()
      require("mini.pairs").setup()
      require("mini.ai").setup()
    end,
  },
  { "tpope/vim-rails", ft = { "ruby", "eruby" } },
}
EOF

  put "$NVIM_DIR/lua/plugins/debug.lua" <<'EOF'
return {
  {
    "mfussenegger/nvim-dap",
    dependencies = {
      { "rcarriga/nvim-dap-ui", dependencies = { "nvim-neotest/nvim-nio" } },
      "mfussenegger/nvim-dap-python",
      "leoluz/nvim-dap-go",
    },
    keys = {
      { "<F5>", function() require("dap").continue() end, desc = "Debug: continue" },
      { "<F10>", function() require("dap").step_over() end, desc = "Debug: step over" },
      { "<F11>", function() require("dap").step_into() end, desc = "Debug: step into" },
      { "<F12>", function() require("dap").step_out() end, desc = "Debug: step out" },
      { "<leader>db", function() require("dap").toggle_breakpoint() end, desc = "Toggle breakpoint" },
      { "<leader>dB", function() require("dap").set_breakpoint(vim.fn.input("Condition: ")) end, desc = "Conditional breakpoint" },
      { "<leader>dc", function() require("dap").continue() end, desc = "Continue" },
      { "<leader>du", function() require("dapui").toggle() end, desc = "Toggle DAP UI" },
      { "<leader>dx", function() require("dap").terminate() end, desc = "Terminate" },
    },
    config = function()
      local dap, dapui = require("dap"), require("dapui")
      dapui.setup()
      dap.listeners.after.event_initialized["dapui"] = function() dapui.open() end
      dap.listeners.before.event_terminated["dapui"] = function() dapui.close() end
      dap.listeners.before.event_exited["dapui"] = function() dapui.close() end

      local debugpy = vim.fn.stdpath("data") .. "/mason/packages/debugpy/venv/bin/python"
      require("dap-python").setup(debugpy)

      require("dap-go").setup()

      -- Ruby (needs the `debug` gem / rdbg in your bundle)
      dap.adapters.ruby = function(callback, config)
        callback({
          type = "server",
          host = "127.0.0.1",
          port = "${port}",
          executable = {
            command = "bundle",
            args = { "exec", "rdbg", "-n", "--open", "--port", "${port}",
              "-c", "--", "bundle", "exec", config.command, config.script },
          },
        })
      end
      dap.configurations.ruby = {
        { type = "ruby", name = "Debug current file", request = "attach",
          localfs = true, command = "ruby", script = "${file}" },
        { type = "ruby", name = "Debug current spec", request = "attach",
          localfs = true, command = "rspec", script = "${file}" },
      }
    end,
  },
}
EOF

  put "$NVIM_DIR/lua/plugins/test.lua" <<'EOF'
return {
  {
    "nvim-neotest/neotest",
    dependencies = {
      "nvim-neotest/nvim-nio",
      "nvim-lua/plenary.nvim",
      "antoinemadec/FixCursorHold.nvim",
      "nvim-treesitter/nvim-treesitter",
      "nvim-neotest/neotest-python",
      "fredrikaverpil/neotest-golang",
      "olimorris/neotest-rspec",
    },
    keys = {
      { "<leader>tt", function() require("neotest").run.run() end, desc = "Run nearest test" },
      { "<leader>tf", function() require("neotest").run.run(vim.fn.expand("%")) end, desc = "Run file tests" },
      { "<leader>tl", function() require("neotest").run.run_last() end, desc = "Run last test" },
      { "<leader>td", function() require("neotest").run.run({ strategy = "dap" }) end, desc = "Debug nearest test" },
      { "<leader>ts", function() require("neotest").summary.toggle() end, desc = "Test summary" },
      { "<leader>to", function() require("neotest").output.open({ enter = true }) end, desc = "Test output" },
      { "<leader>tO", function() require("neotest").output_panel.toggle() end, desc = "Test output panel" },
    },
    config = function()
      require("neotest").setup({
        adapters = {
          require("neotest-python"),
          require("neotest-golang"),
          require("neotest-rspec"),
        },
      })
    end,
  },
}
EOF

  log "Config written ($(find "$NVIM_DIR" -name '*.lua' | wc -l | tr -d ' ') Lua files)"
}

sync_plugins() {
  log "Syncing plugins (headless) — this can take a few minutes"
  nvim --headless "+Lazy! sync" +qa 2>&1 || warn "Lazy sync reported errors; open nvim and run :Lazy to inspect."

  log "Installing treesitter parsers"
  nvim --headless "+TSUpdateSync" +qa 2>&1 || warn "Treesitter install reported errors (is a C compiler installed?)."

  log "Installing LSP servers, formatters and debuggers via Mason"
  nvim --headless "+MasonToolsInstallSync" +qa 2>&1 \
    || warn "Some Mason tools failed (ruby-lsp/rubocop need Ruby >= 3; pip tools need python3-venv). Run :Mason inside nvim."
}

(( DO_PACKAGES )) && install_packages
(( DO_CONFIG ))   && write_config

if (( DO_SYNC )); then
  nvim_version_ok || die "Neovim >= ${MIN_NVIM_MAJOR}.${MIN_NVIM_MINOR} not on PATH; cannot sync plugins."
  have git || die "git is required."
  sync_plugins
fi

cat <<EOF

Done.

  Config:   $NVIM_DIR
  Start:    nvim
  Health:   :checkhealth
  Plugins:  :Lazy        Tools: :Mason

Key bindings (leader = <Space>):
  <leader>ff / <leader><space>  find files      (fzf + fd/rg)
  <leader>fg                    grep in project (ripgrep)
  <leader>fw                    grep word under cursor
  gd / gr / gi                  definition / references / implementations
  <leader>ca / <leader>rn       code action / rename
  <leader>cf                    format (also on save)
  -                             file explorer (oil)
  <leader>tt / <leader>td       run / debug nearest test
  <leader>db, <F5>              breakpoint, start debugging

Set your terminal font to a Nerd Font (e.g. JetBrainsMono Nerd Font) for icons.
On Linux, ensure ~/.local/bin is on your PATH.
Run "gh auth login" once so <leader>gl / <leader>gL can look up pull requests.
EOF
