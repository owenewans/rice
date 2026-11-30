if status is-interactive
    set -g fish_greeting

    # Key bindings
    bind \cf forward-char
    bind \e\[A up-or-search
    bind \e\[B down-or-search

    # Useful shortcuts
    alias ls='ls --color=auto'
    alias ll='ls -lh --color=auto'
    alias la='ls -lah --color=auto'
    alias grep='grep --color=auto'
    alias ip='ip -c'
    alias df='df -h'
    alias free='free -h'
    alias g='git'
    alias gst='git status'
    alias gd='git diff'
    alias gl='git log --oneline --graph --decorate'
    alias doas='doas '
    alias pacin='doas pacman -S'
    alias pacrem='doas pacman -Rns'
    alias pacup='doas pacman -Syu'

    # Load palette colors if available
    if test -f /usr/share/rice/theme/fish_colors.fish
        source /usr/share/rice/theme/fish_colors.fish
    end

    # Starship prompt
    set -l config_home $XDG_CONFIG_HOME
    if test -z "$config_home"
        set config_home "$HOME/.config"
    end
    if not set -q STARSHIP_CONFIG; and not test -e "$config_home/starship.toml"
        set -gx STARSHIP_CONFIG /usr/share/rice/theme/starship.toml
    end
    starship init fish | source
end
