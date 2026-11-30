package main

const starshipTheme = `palette = "rice"
format = """$directory$git_branch$git_status$package$c$golang$rust$python$nodejs$zig$cmd_duration$status$line_break$character"""
add_newline = false

[palettes.rice]
accent = "%s"
foreground = "%s"
surface = "%s"
warning = "#ffcc80"
error = "#ffb4ab"
info = "#80deea"

[directory]
style = "bold accent"
truncation_length = 4
truncate_to_repo = false
read_only = " 󰌾"
read_only_style = "warning"
format = "[$path]($style)[$read_only]($read_only_style) "

[git_branch]
symbol = " "
format = "[$symbol$branch]($style) "
style = "bold accent"

[git_status]
format = '([$all_status$ahead_behind]($style) )'
style = "warning"
conflicted = "="
ahead = "⇡${count}"
behind = "⇣${count}"
diverged = "⇡${ahead_count}⇣${behind_count}"
untracked = "?"
stashed = "\\$"
modified = "!"
staged = "+"
renamed = "»"
deleted = "✘"

[c]
symbol = " "
format = "[$symbol($version )]($style)"
style = "bold info"

[golang]
symbol = " "
format = "[$symbol($version )]($style)"
style = "bold info"

[rust]
symbol = "󱘗 "
format = "[$symbol($version )]($style)"
style = "bold warning"

[python]
symbol = " "
format = "[$symbol($version )]($style)"
style = "bold info"

[nodejs]
symbol = "󰎙 "
format = "[$symbol($version )]($style)"
style = "bold accent"

[zig]
symbol = " "
format = "[$symbol($version )]($style)"
style = "bold warning"

[package]
symbol = "󰏗 "
format = "[$symbol$version]($style) "
style = "foreground"

[cmd_duration]
min_time = 1500
format = "[󱦟 $duration]($style) "
style = "bold warning"

[status]
disabled = false
symbol = "✘ "
format = "[$symbol$status]($style) "
style = "bold error"

[character]
success_symbol = "[❯](bold accent)"
error_symbol = "[❯](bold error)"
vimcmd_symbol = "[❮](bold accent)"
`
