# Only the Artix live user's first console starts the graphical session.
if [ "${USER:-}" = artix ] && [ "$(tty 2>/dev/null)" = /dev/tty1 ]; then
    /usr/bin/rice-session
fi
