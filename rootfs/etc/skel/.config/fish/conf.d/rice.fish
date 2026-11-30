if status is-interactive
    set -g fish_greeting
    set -l config_home $XDG_CONFIG_HOME
    if test -z "$config_home"
        set config_home "$HOME/.config"
    end
    if not set -q STARSHIP_CONFIG; and not test -e "$config_home/starship.toml"
        set -gx STARSHIP_CONFIG /usr/share/rice/theme/starship.toml
    end
    starship init fish | source
end
