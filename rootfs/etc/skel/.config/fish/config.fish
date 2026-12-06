# Environment
set -gx EDITOR vim
set -gx VISUAL vim
set -gx PAGER "less -FRX"

# Colored man pages & external CLI tools
set -gx LESS_TERMCAP_mb (printf '\e[1;35m')
set -gx LESS_TERMCAP_md (printf '\e[1;34m')
set -gx LESS_TERMCAP_me (printf '\e[0m')
set -gx LESS_TERMCAP_se (printf '\e[0m')
set -gx LESS_TERMCAP_so (printf '\e[1;30;45m')
set -gx LESS_TERMCAP_ue (printf '\e[0m')
set -gx LESS_TERMCAP_us (printf '\e[4;36m')
set -gx GROFF_NO_SGR 1
set -gx GREP_COLORS 'ms=01;35:mc=01;35:sl=:cx=:fn=34:ln=36:bn=32:se=90'
set -gx GCC_COLORS 'error=01;31:warning=01;33:note=01;36:caret=01;32:locus=01:quote=01'
set -gx LS_COLORS 'di=1;35:ln=36:so=35:pi=33:ex=1;32:bd=33;01:cd=33;01:su=31;01:sg=31;01:tw=35;01:ow=35;01:or=31;05:mi=31:*.tar=31:*.tgz=31:*.zip=31:*.gz=31:*.xz=31:*.zst=31:*.7z=31:*.png=34:*.jpg=34:*.webp=34:*.svg=34:*.mp4=34:*.mkv=34:*.mp3=34:*.flac=34'
set -gx EZA_COLORS 'di=1;38;2;167;139;250:ln=38;2;128;222;234:ex=1;38;2;168;240;160:pi=38;2;255;224;130:so=38;2;188;167;249:bd=38;2;255;224;130:cd=38;2;255;224;130:or=38;2;255;139;139:mi=38;2;255;180;171:uu=38;2;167;139;250:un=38;2;134;129;143:gu=38;2;134;129;143:da=38;2;134;129;143:sn=38;2;168;240;160:sb=38;2;128;222;234:ur=38;2;255;224;130:uw=38;2;255;139;139:ux=38;2;168;240;160:ue=38;2;168;240;160:gr=38;2;134;129;143:gw=38;2;134;129;143:gx=38;2;134;129;143:tr=38;2;134;129;143:tw=38;2;134;129;143:tx=38;2;134;129;143:ga=38;2;168;240;160:gm=38;2;255;224;130:gd=38;2;255;139;139:gv=38;2;167;139;250:gt=38;2;128;222;234:xx=38;2;134;129;143:*.tar=38;2;255;180;171:*.tgz=38;2;255;180;171:*.zip=38;2;255;180;171:*.gz=38;2;255;180;171:*.xz=38;2;255;180;171:*.zst=38;2;255;180;171:*.7z=38;2;255;180;171'
set -gx FZF_DEFAULT_OPTS '--color=bg+:#25212e,bg:#16121f,spinner:#a78bfa,hl:#80deea,fg:#ede7f6,header:#86818f,info:#a78bfa,pointer:#a78bfa,marker:#a8f0a0,fg+:#ffffff,prompt:#a78bfa,hl+:#80deea,border:#322e3b'

# PATH additions
for p in ~/.local/bin ~/go/bin ~/.bun/bin ~/.cargo/bin
    if test -d $p
        fish_add_path -g $p
    end
end

if status is-interactive
    set -g fish_greeting

    if test -r /usr/share/rice/theme/fish_colors.fish
        source /usr/share/rice/theme/fish_colors.fish
    end

    # Aliases (eza with Nerd Font icons)
    if type -q eza
        alias ls='eza --icons=always --group-directories-first'
        alias ll='eza -lh --icons=always --group-directories-first --git'
        alias la='eza -lah --icons=always --group-directories-first --git'
        alias lt='eza --tree --level=2 --icons=always --group-directories-first'
    else
        alias ls='ls --color=auto --group-directories-first'
        alias ll='ls -lh --color=auto --group-directories-first'
        alias la='ls -lah --color=auto --group-directories-first'
    end
    alias grep='grep --color=auto'
    alias diff='diff --color=auto'
    alias ip='ip -c'
    alias df='df -h'
    alias free='free -h'
    alias md='mkdir -p'
    alias c='clear'
    alias v='vim'

    # Navigation abbreviations
    abbr -a .. 'cd ..'
    abbr -a ... 'cd ../..'
    abbr -a .... 'cd ../../..'

    # Git shortcuts
    abbr -a g git
    abbr -a gs 'git status -sb'
    abbr -a gst 'git status'
    abbr -a ga 'git add'
    abbr -a gc 'git commit'
    abbr -a gd 'git diff'
    abbr -a gl 'git log --oneline --graph --decorate -n 20'
    abbr -a gp 'git push'
    abbr -a gpl 'git pull'
    abbr -a gsw 'git switch'
    abbr -a gco 'git checkout'

    # Package management
    alias doas='doas '
    abbr -a pacin 'doas pacman -S'
    abbr -a pacrem 'doas pacman -Rns'
    abbr -a pacup 'doas pacman -Syu'
    abbr -a pacq 'pacman -Qs'

    if type -q starship
        set -l config_home $XDG_CONFIG_HOME
        if test -z "$config_home"
            set config_home "$HOME/.config"
        end
        if not set -q STARSHIP_CONFIG; and not test -e "$config_home/starship.toml"
            set -gx STARSHIP_CONFIG /usr/share/rice/theme/starship.toml
        end
        starship init fish | source
    end
end
