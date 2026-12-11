package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type theme struct {
	Name   string
	Accent string
	Bright string
	Dim    string
	Prompt string
}

var themes = map[string]theme{
	"hacker": {Name: "Hacker", Accent: "\x1b[32m", Bright: "\x1b[92m", Dim: "\x1b[2;32m", Prompt: "☠"},
	"cyan":   {Name: "Cyan", Accent: "\x1b[36m", Bright: "\x1b[96m", Dim: "\x1b[2;36m", Prompt: "◆"},
	"fire":   {Name: "Fire", Accent: "\x1b[38;5;208m", Bright: "\x1b[93m", Dim: "\x1b[38;5;130m", Prompt: "▲"},
}

const reset = "\x1b[0m"

type settings struct {
	Theme    string `json:"theme"`
	Animated bool   `json:"animated"`
}

type shell struct {
	in       *bufio.Reader
	settings settings
	theme    theme
	config   string
	dirs     []string
}

type token struct {
	text       string
	start, end int
}

func main() {
	enableVirtualTerminal()
	_ = setConsoleTitle("Lucky WinPrompt")

	cfg := settings{Theme: "cyan", Animated: true}
	configPath := configFile()
	if data, err := os.ReadFile(configPath); err == nil {
		_ = json.Unmarshal(data, &cfg)
	}
	if _, ok := themes[strings.ToLower(cfg.Theme)]; !ok {
		cfg.Theme = "cyan"
	}
	app := &shell{in: bufio.NewReader(os.Stdin), settings: cfg, theme: themes[strings.ToLower(cfg.Theme)], config: configPath}
	app.banner()
	for {
		app.promptAnimation()
		cwd, err := os.Getwd()
		if err != nil {
			cwd = "."
		}
		fmt.Printf("%s%s%s %s%s%s > ", app.theme.Bright, app.theme.Prompt, reset, app.theme.Dim, cwd, reset)
		line, err := app.in.ReadString('\n')
		line = strings.TrimSpace(line)
		if line != "" {
			if done := app.execute(line); done {
				break
			}
		}
		if err != nil {
			fmt.Println("\nGoodbye from Lucky WinPrompt.")
			break
		}
	}
}

func (s *shell) banner() {
	privilege := "standard user"
	if isAdministrator() {
		privilege = "administrator"
	}
	fmt.Printf("%s╔══════════════════════════════════════════════╗%s\n", s.theme.Accent, reset)
	fmt.Printf("%s║  L U C K Y   W I N P R O M P T   ✦          ║%s\n", s.theme.Bright, reset)
	fmt.Printf("%s╚══════════════════════════════════════════════╝%s\n", s.theme.Accent, reset)
	fmt.Printf("%sTheme: %s · animation: %s · session: %s · type `lucky help`%s\n\n", s.theme.Dim, s.theme.Name, onOff(s.settings.Animated), privilege, reset)
}

func (s *shell) promptAnimation() {
	if !s.settings.Animated {
		return
	}
	frames := []string{"·", "•", "●", "•"}
	for _, frame := range frames {
		fmt.Printf("\r%s%s  Lucky WinPrompt%s", s.theme.Bright, frame, reset)
		time.Sleep(45 * time.Millisecond)
	}
	fmt.Print("\r\x1b[2K")
}

func (s *shell) execute(line string) bool {
	tokens := tokenize(line)
	if len(tokens) == 0 {
		return false
	}
	cmd := strings.ToLower(tokens[0].text)
	args := tokenTexts(tokens[1:])
	if cmd == "lucky" {
		if len(tokens) == 1 {
			s.help("")
			return false
		}
		return s.lucky(tokenTexts(tokens[1:]))
	}
	if cmd == "help" && len(tokens) > 1 && strings.EqualFold(tokens[1].text, "lucky") {
		if len(tokens) > 2 {
			s.help(tokens[2].text)
		} else {
			s.help("")
		}
		return false
	}
	switch cmd {
	case "exit", "quit":
		return true
	case "help":
		fmt.Println("For Lucky WinPrompt commands, type: lucky help")
		return false
	case "theme":
		return s.lucky(append([]string{"theme"}, args...))
	case "say":
		return s.lucky(append([]string{"say"}, args...))
	case "repeat-text":
		return s.lucky(append([]string{"repeat-text"}, args...))
	case "runps1":
		return s.lucky(append([]string{"runps1"}, args...))
	case "edit", "open":
		return s.lucky(append([]string{"edit"}, args...))
	case "admin":
		return s.lucky([]string{"admin"})
	case "cd":
		return s.changeDirectory(args)
	case "pushd":
		return s.pushDirectory(args)
	case "popd":
		return s.popDirectory()
	case "repeat":
		if len(tokens) < 3 {
			fmt.Println("Usage: repeat <count> <Windows command>")
			return false
		}
		count, err := parseCount(tokens[1].text)
		if err != nil {
			fmt.Println(err)
			return false
		}
		command := strings.TrimSpace(line[tokens[2].start:])
		for i := 0; i < count; i++ {
			if done := s.execute(command); done {
				return true
			}
		}
		return false
	case "cls", "clear":
		s.runCommand("cls")
		return false
	}
	s.runCommand(line)
	return false
}

func (s *shell) lucky(args []string) bool {
	if len(args) == 0 {
		s.help("")
		return false
	}
	command := strings.ToLower(args[0])
	params := args[1:]
	switch command {
	case "help", "-h", "--help":
		if len(params) > 0 {
			s.help(params[0])
		} else {
			s.help("")
		}
	case "theme":
		if len(params) == 0 || strings.EqualFold(params[0], "list") {
			s.listThemes()
			return false
		}
		if strings.EqualFold(params[0], "animate") || strings.EqualFold(params[0], "animation") {
			if len(params) < 2 || (params[1] != "on" && params[1] != "off") {
				fmt.Println("Usage: lucky theme animate on|off")
				return false
			}
			s.settings.Animated = params[1] == "on"
			s.saveSettings()
			fmt.Printf("Prompt animation %s.\n", onOff(s.settings.Animated))
			return false
		}
		name := strings.ToLower(params[0])
		selected, ok := themes[name]
		if !ok {
			fmt.Printf("Unknown theme %q. Available: hacker, cyan, fire.\n", params[0])
			return false
		}
		s.theme, s.settings.Theme = selected, name
		s.saveSettings()
		fmt.Printf("Theme changed to %s.\n", selected.Name)
	case "say", "color":
		if len(params) < 2 {
			fmt.Println("Usage: lucky say <color> <text>")
			fmt.Println("Colors: red, green, yellow, blue, magenta, cyan, white, orange")
			return false
		}
		c, ok := textColor(params[0])
		if !ok {
			fmt.Printf("Unknown text color %q. Try: red, green, yellow, blue, magenta, cyan, white, orange.\n", params[0])
			return false
		}
		fmt.Printf("%s%s%s\n", c, strings.Join(params[1:], " "), reset)
	case "repeat-text", "type-text":
		if len(params) < 2 {
			fmt.Println("Usage: lucky repeat-text <count> <text>")
			return false
		}
		count, err := parseCount(params[0])
		if err != nil {
			fmt.Println(err)
			return false
		}
		text := strings.Join(params[1:], " ")
		for i := 0; i < count; i++ {
			fmt.Println(text)
		}
	case "repeat":
		if len(params) < 2 {
			fmt.Println("Usage: lucky repeat <count> <Windows command>")
			return false
		}
		count, err := parseCount(params[0])
		if err != nil {
			fmt.Println(err)
			return false
		}
		for i := 0; i < count; i++ {
			s.runCommand(strings.Join(params[1:], " "))
		}
	case "edit", "open":
		if len(params) == 0 {
			fmt.Println("Usage: lucky edit <file>")
			return false
		}
		if err := s.editFile(params[0]); err != nil {
			fmt.Printf("Could not open editor: %v\n", err)
		}
	case "runps1", "ps1":
		if len(params) == 0 {
			fmt.Println("Usage: lucky runps1 <script.ps1> [arguments...]")
			return false
		}
		s.runPowerShell(params)
	case "admin", "elevate":
		if isAdministrator() {
			fmt.Println("Lucky WinPrompt is already running as administrator.")
			return false
		}
		if err := relaunchAsAdministrator(); err != nil {
			fmt.Printf("Could not start the administrator session: %v\n", err)
		} else {
			fmt.Println("Starting a new administrator window. Approve the Windows UAC prompt to continue.")
			return true
		}
	case "version":
		fmt.Println("Lucky WinPrompt 1.0")
	default:
		fmt.Printf("Unknown Lucky command %q. Type `lucky help`.\n", args[0])
	}
	return false
}

func (s *shell) help(topic string) {
	if topic != "" {
		pages := map[string]string{
			"theme":       "lucky theme hacker|cyan|fire — switch the look.\nlucky theme animate on|off — turn the animated prompt on or off.\nlucky theme list — show themes.",
			"say":         "lucky say cyan Hello there — print colored text. Colors: red, green, yellow, blue, magenta, cyan, white, orange.",
			"repeat-text": "lucky repeat-text 5 Hello — print the same text five times. Counts may be from 1 to 1000.",
			"repeat":      "repeat 3 dir — run a Windows command three times.\nlucky repeat 3 echo Hello — same feature with the lucky prefix.",
			"edit":        "lucky edit notes.txt — open or create a file in the built-in editor. Type /help inside the editor for editing keys.",
			"runps1":      "lucky runps1 .\\script.ps1 — run a PowerShell script. Add script arguments after its path.",
			"admin":       "lucky admin — open a new Lucky WinPrompt window through Windows UAC with administrator rights.",
			"cd":          "cd C:\\Users\\Name — change this prompt's working folder. Use pushd and popd to save and restore folders.",
		}
		if page, ok := pages[strings.ToLower(topic)]; ok {
			fmt.Printf("%s%s%s\n", s.theme.Bright, topic, reset)
			fmt.Println(page)
		} else {
			fmt.Printf("No help page for %q. Type `lucky help`.\n", topic)
		}
		return
	}
	fmt.Printf("%sLucky WinPrompt commands%s\n", s.theme.Bright, reset)
	fmt.Println("Windows: dir, copy, move, del, mkdir, ipconfig, where, and other cmd.exe commands.")
	fmt.Println("Navigation: cd <folder>, pushd <folder>, popd")
	fmt.Println("Themes:    lucky theme hacker|cyan|fire | lucky theme animate on|off | lucky theme list")
	fmt.Println("Text:      lucky say <color> <text> | lucky repeat-text <count> <text>")
	fmt.Println("Automation: repeat <count> <Windows command>")
	fmt.Println("Files:     lucky edit <file> (also: open <file>)")
	fmt.Println("Scripts:   lucky runps1 <file.ps1> [arguments...]")
	fmt.Println("Admin:     lucky admin (opens a separate elevated window through UAC)")
	fmt.Println("Other:     cls, exit, lucky version, help lucky <command>")
	fmt.Println("For examples: lucky help theme | say | repeat | edit | runps1 | admin")
}

func (s *shell) listThemes() {
	fmt.Println("Available themes (select with `lucky theme <name>`):")
	for _, name := range []string{"hacker", "cyan", "fire"} {
		t := themes[name]
		fmt.Printf("  %s%-8s  Lucky WinPrompt · Ready for commands%s\n", t.Bright, t.Name, reset)
	}
}

func (s *shell) saveSettings() {
	data, err := json.MarshalIndent(s.settings, "", "  ")
	if err != nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(s.config), 0o755); err == nil {
		_ = os.WriteFile(s.config, data, 0o644)
	}
}

func (s *shell) runCommand(line string) {
	cmd := exec.Command("cmd.exe", "/d", "/c", line)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			fmt.Printf("Command exited with code %d.\n", exitErr.ExitCode())
		} else {
			fmt.Printf("Could not run command: %v\n", err)
		}
	}
}

func (s *shell) runPowerShell(args []string) {
	if !strings.HasSuffix(strings.ToLower(args[0]), ".ps1") {
		fmt.Println("The script path should end in .ps1.")
		return
	}
	path := args[0]
	if _, err := os.Stat(path); err != nil {
		fmt.Printf("Script not found: %s\n", path)
		return
	}
	psArgs := append([]string{"-NoLogo", "-NoProfile", "-File", path}, args[1:]...)
	cmd := exec.Command("powershell.exe", psArgs...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			fmt.Printf("PowerShell exited with code %d.\n", exitErr.ExitCode())
		} else {
			fmt.Printf("Could not run PowerShell: %v\n", err)
		}
	}
}

func (s *shell) changeDirectory(args []string) bool {
	if len(args) == 0 {
		cwd, _ := os.Getwd()
		fmt.Println(cwd)
		return false
	}
	path := strings.Join(args, " ")
	if err := os.Chdir(path); err != nil {
		fmt.Printf("cd: %v\n", err)
	}
	return false
}

func (s *shell) pushDirectory(args []string) bool {
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Printf("pushd: %v\n", err)
		return false
	}
	if len(args) == 0 {
		fmt.Println("Usage: pushd <folder>")
		return false
	}
	if err := os.Chdir(strings.Join(args, " ")); err != nil {
		fmt.Printf("pushd: %v\n", err)
		return false
	}
	s.dirs = append(s.dirs, cwd)
	return false
}

func (s *shell) popDirectory() bool {
	if len(s.dirs) == 0 {
		fmt.Println("Directory stack is empty.")
		return false
	}
	last := s.dirs[len(s.dirs)-1]
	if err := os.Chdir(last); err != nil {
		fmt.Printf("popd: %v\n", err)
		return false
	}
	s.dirs = s.dirs[:len(s.dirs)-1]
	return false
}

func (s *shell) editFile(path string) error {
	contents, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if os.IsNotExist(err) {
		fmt.Printf("New file: %s\n", path)
		contents = nil
	}
	text := strings.TrimSuffix(strings.ReplaceAll(string(contents), "\r\n", "\n"), "\n")
	lines := []string{}
	if text != "" {
		lines = strings.Split(text, "\n")
	}
	dirty := false
	fmt.Printf("\n%sLucky editor%s — %s\n", s.theme.Bright, reset, path)
	showLines(lines, s.theme)
	fmt.Println("Type /help for editor commands. Changes are saved only with /save.")
	for {
		fmt.Printf("%seditor>%s ", s.theme.Accent, reset)
		input, readErr := s.in.ReadString('\n')
		input = strings.TrimRight(input, "\r\n")
		if readErr != nil && input == "" {
			return readErr
		}
		if strings.HasPrefix(input, "/") {
			parts := tokenize(input)
			if len(parts) == 0 {
				continue
			}
			cmd := strings.ToLower(parts[0].text)
			args := tokenTexts(parts[1:])
			switch cmd {
			case "/help":
				fmt.Println("/show | /append <text> | /insert <line> <text> | /replace <line> <text>")
				fmt.Println("/delete <line> | /save | /saveas <path> | /quit | /discard")
			case "/show":
				showLines(lines, s.theme)
			case "/append":
				if len(args) == 0 {
					fmt.Println("Usage: /append <text>")
				} else {
					lines = append(lines, strings.Join(args, " "))
					dirty = true
				}
			case "/insert":
				if len(args) < 2 {
					fmt.Println("Usage: /insert <line> <text>")
					break
				}
				n, nErr := lineNumber(args[0], len(lines)+1)
				if nErr != nil {
					fmt.Println(nErr)
					break
				}
				at := n - 1
				lines = append(lines, "")
				copy(lines[at+1:], lines[at:])
				lines[at] = strings.Join(args[1:], " ")
				dirty = true
			case "/replace":
				if len(args) < 2 {
					fmt.Println("Usage: /replace <line> <text>")
					break
				}
				n, nErr := lineNumber(args[0], len(lines))
				if nErr != nil {
					fmt.Println(nErr)
					break
				}
				lines[n-1] = strings.Join(args[1:], " ")
				dirty = true
			case "/delete":
				if len(args) < 1 {
					fmt.Println("Usage: /delete <line>")
					break
				}
				n, nErr := lineNumber(args[0], len(lines))
				if nErr != nil {
					fmt.Println(nErr)
					break
				}
				lines = append(lines[:n-1], lines[n:]...)
				dirty = true
			case "/save":
				if err := writeLines(path, lines); err != nil {
					fmt.Printf("Save failed: %v\n", err)
				} else {
					dirty = false
					fmt.Printf("Saved %s\n", path)
				}
			case "/saveas":
				if len(args) == 0 {
					fmt.Println("Usage: /saveas <path>")
					break
				}
				path = strings.Join(args, " ")
				if err := writeLines(path, lines); err != nil {
					fmt.Printf("Save failed: %v\n", err)
				} else {
					dirty = false
					fmt.Printf("Saved %s\n", path)
				}
			case "/quit":
				if dirty {
					fmt.Println("Unsaved edits. Use /save or /discard before leaving.")
				} else {
					return nil
				}
			case "/discard":
				return nil
			default:
				fmt.Println("Unknown editor command. Type /help.")
			}
		} else {
			lines = append(lines, input)
			dirty = true
		}
		if readErr != nil {
			return readErr
		}
	}
}

func showLines(lines []string, t theme) {
	if len(lines) == 0 {
		fmt.Println("(empty file)")
		return
	}
	for i, line := range lines {
		fmt.Printf("%s%4d%s │ %s\n", t.Dim, i+1, reset, line)
	}
}

func writeLines(path string, lines []string) error {
	data := []byte(strings.Join(lines, "\n"))
	if len(lines) > 0 {
		data = append(data, '\n')
	}
	return os.WriteFile(path, data, 0o644)
}

func lineNumber(raw string, max int) (int, error) {
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > max {
		return 0, fmt.Errorf("line must be between 1 and %d", max)
	}
	return n, nil
}

func parseCount(raw string) (int, error) {
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > 1000 {
		return 0, fmt.Errorf("count must be a whole number from 1 to 1000")
	}
	return n, nil
}

func tokenize(input string) []token {
	var result []token
	for i := 0; i < len(input); {
		for i < len(input) && (input[i] == ' ' || input[i] == '\t') {
			i++
		}
		if i >= len(input) {
			break
		}
		start := i
		var b strings.Builder
		quote := byte(0)
		for i < len(input) {
			c := input[i]
			if quote == 0 && (c == ' ' || c == '\t') {
				break
			}
			if c == '"' {
				if quote == 0 {
					quote = '"'
				} else {
					quote = 0
				}
				i++
				continue
			}
			if c == '\\' && quote == '"' && i+1 < len(input) && input[i+1] == '"' {
				b.WriteByte('"')
				i += 2
				continue
			}
			b.WriteByte(c)
			i++
		}
		result = append(result, token{text: b.String(), start: start, end: i})
	}
	return result
}

func tokenTexts(tokens []token) []string {
	out := make([]string, len(tokens))
	for i, t := range tokens {
		out[i] = t.text
	}
	return out
}

func textColor(name string) (string, bool) {
	colors := map[string]string{
		"red": "\x1b[91m", "green": "\x1b[92m", "yellow": "\x1b[93m", "blue": "\x1b[94m",
		"magenta": "\x1b[95m", "cyan": "\x1b[96m", "white": "\x1b[97m", "orange": "\x1b[38;5;208m",
	}
	c, ok := colors[strings.ToLower(name)]
	return c, ok
}

func configFile() string {
	base, err := os.UserConfigDir()
	if err != nil {
		base = "."
	}
	return filepath.Join(base, "LuckyWinPrompt", "settings.json")
}

func onOff(on bool) string {
	if on {
		return "on"
	}
	return "off"
}
