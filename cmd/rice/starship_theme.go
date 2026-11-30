package main

const starshipTheme = `palette = "rice"
format = "$directory$git_branch$git_status$cmd_duration$line_break$character"
add_newline = false

[palettes.rice]
accent = "%s"
foreground = "%s"
warning = "#ffcc80"
error = "#ffb4ab"

[directory]
style = "bold accent"
truncation_length = 3
truncate_to_repo = false
read_only_style = "warning"

[git_branch]
symbol = " "
format = "[$symbol$branch]($style) "
style = "foreground"

[git_status]
style = "warning"

[cmd_duration]
min_time = 2000
format = "[$duration]($style)"
style = "foreground"

[character]
success_symbol = "[❯](bold accent)"
error_symbol = "[❯](bold error)"
vimcmd_symbol = "[❮](bold accent)"
`
