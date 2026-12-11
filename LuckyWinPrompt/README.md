# Lucky WinPrompt

Lucky WinPrompt is a Windows command prompt style app written in Go. It uses `cmd.exe` for normal Windows commands and adds themes, a small built-in file editor, colored text, repeat helpers, and a PowerShell script command.

## Start

Run `LuckyWinPrompt.exe` from a terminal or File Explorer. Type `lucky help` to see the built-in command list. Theme and animation preferences are saved in your Windows user config folder.

## Examples

```text
lucky theme hacker
lucky theme cyan
lucky theme fire
lucky theme animate off
lucky say cyan Ready to go!
lucky repeat-text 4 Hello!
repeat 3 dir
lucky edit notes.txt
lucky runps1 .\script.ps1
lucky admin
```

The editor accepts ordinary text as new lines. Type `/help` in the editor for `/insert`, `/replace`, `/delete`, `/save`, `/saveas`, `/quit`, and `/discard`.

`lucky admin` asks Windows to open another Lucky WinPrompt window with administrator privileges. PowerShell scripts run with the permissions of the current window, so use scripts you trust.

## Build

```powershell
go build -o ..\LuckyWinPrompt.exe .
```
