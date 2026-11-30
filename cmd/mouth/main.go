package main

import (
	"bytes"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "mouth:", err)
		os.Exit(1)
	}
}

func ioctl(fd, request, arg uintptr) error {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, request, arg)
	if errno != 0 {
		return errno
	}
	return nil
}

func run(args []string) error {
	if len(args) == 1 && (args[0] == "--redirect-console" || args[0] == "--restore-console") {
		path := "/dev/console"
		if args[0] == "--redirect-console" {
			path = "/dev/tty12"
		}
		f, err := os.OpenFile(path, os.O_WRONLY|syscall.O_NOCTTY, 0)
		if err != nil {
			return err
		}
		defer f.Close()
		return ioctl(f.Fd(), syscall.TIOCCONS, 0)
	}
	keep := len(args) == 3 && args[2] == "--keep-screen"
	if len(args) != 2 && !keep {
		return fmt.Errorf("usage: mouth LOGO PROGRESS [--keep-screen]")
	}
	logo, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	lines := strings.Split(strings.TrimRight(string(logo), "\r\n"), "\n")
	fg, bg := "a78bfa", "16121f"
	if theme, err := os.ReadFile("/etc/rice/theme.conf"); err == nil {
		for _, line := range strings.Split(string(theme), "\n") {
			key, value, _ := strings.Cut(line, "=")
			value = strings.TrimSpace(value)
			if len(value) != 7 || value[0] != '#' {
				continue
			}
			if _, err := strconv.ParseUint(value[1:], 16, 24); err != nil {
				continue
			}
			switch strings.TrimSpace(key) {
			case "accent":
				fg = value[1:]
			case "background":
				bg = value[1:]
			}
		}
	}
	var keyboard byte
	vt := ioctl(os.Stdout.Fd(), 0x4b33, uintptr(unsafe.Pointer(&keyboard))) == nil // KDGKBTYPE
	style := ""
	if vt {
		style = "\x1b]P0" + bg + "\x1b]P2" + fg + "\x1b[32;40m"
	} else {
		f, _ := strconv.ParseUint(fg, 16, 24)
		b, _ := strconv.ParseUint(bg, 16, 24)
		style = fmt.Sprintf("\x1b[38;2;%d;%d;%d;48;2;%d;%d;%dm", f>>16, f>>8&255, f&255, b>>16, b>>8&255, b&255)
	}
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sig)
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	percent, last := 0, -1
	defer func() {
		if !keep || percent == 100 {
			if vt {
				fmt.Fprint(os.Stdout, "\x1b]R")
			}
			fmt.Fprint(os.Stdout, "\x1b[?25h\x1b[0m\x1b[2J\x1b[H")
		}
	}()
	var previous, size [4]uint16
	var frame bytes.Buffer
	for {
		if raw, err := os.ReadFile(args[1]); err == nil {
			if n, err := strconv.Atoi(strings.TrimSpace(string(raw))); err == nil && n >= 0 && n <= 100 {
				percent = n
			}
		}
		_ = ioctl(os.Stdout.Fd(), syscall.TIOCGWINSZ, uintptr(unsafe.Pointer(&size[0])))
		if size != previous || percent != last {
			rows, cols := int(size[0]), int(size[1])
			if rows == 0 || cols == 0 {
				rows, cols = 25, 80
			}
			frame.Reset()
			if last == -1 {
				frame.WriteString("\x1b[?25l" + style)
			}
			frame.WriteString("\x1b[2J")
			visible := min(len(lines), max(0, rows-2))
			row := max(1, (rows-visible)/2)
			for i := 0; i < visible; i++ {
				text := []rune(strings.Map(func(r rune) rune {
					if r < ' ' || r >= 0x7f && r <= 0x9f {
						return -1
					}
					return r
				}, lines[i]))
				text = text[:min(len(text), max(0, cols-1))]
				fmt.Fprintf(&frame, "\x1b[%d;%dH%s", row+i, (cols-len(text))/2+1, string(text))
			}
			if cols >= 4 {
				width := min(20, cols-3)
				filled := (width*percent + 99) / 100
				fmt.Fprintf(&frame, "\x1b[%d;%dH[%s%s]", min(rows, row+visible+1), (cols-width-2)/2+1, strings.Repeat("█", filled), strings.Repeat("░", width-filled))
			}
			if _, err = os.Stdout.Write(frame.Bytes()); err != nil {
				return err
			}
			previous, last = size, percent
		}
		if percent == 100 {
			return nil
		}
		select {
		case <-sig:
			return nil
		case <-ticker.C:
		}
	}
}
