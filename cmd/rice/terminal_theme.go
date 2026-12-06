package main

import _ "embed"

//go:embed starship.toml
var starshipTheme string

//go:embed rio.toml
var rioTheme string

const fishTheme = `set -g fish_color_normal @fg@
set -g fish_color_command 82b1ff --bold
set -g fish_color_keyword @accent@ --bold
set -g fish_color_quote a8f0a0
set -g fish_color_redirection 80deea
set -g fish_color_end @accent@
set -g fish_color_error ffb4ab
set -g fish_color_param @fg@
set -g fish_color_option ffe082
set -g fish_color_valid_path --underline
set -g fish_color_comment @outline@
set -g fish_color_selection --background=@surface@
set -g fish_color_search_match --background=@high@
set -g fish_color_operator @accent@
set -g fish_color_escape ffcc80
set -g fish_color_autosuggestion @outline@
set -g fish_color_cancel ff8b8b
set -g fish_pager_color_progress @accent@
set -g fish_pager_color_prefix 82b1ff --bold --underline
set -g fish_pager_color_completion @fg@
set -g fish_pager_color_description @outline@
set -g fish_pager_color_selected_background --background=@high@
set -g fish_pager_color_selected_prefix 80deea --bold
set -g fish_pager_color_selected_completion @fg@ --bold
`
