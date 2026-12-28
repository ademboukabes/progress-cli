# Records docs/demo.gif with fictional data. From the repository root:
#
#   go build -tags demo -ldflags "-X main.version=$(git describe --tags)" -o progress-demo ./cmd/progress
#   go run ./demo/server &
#   rm -rf /tmp/progress-demo-home && vhs demo/demo.tape

Output docs/demo.gif
Set Shell "bash"
Set FontFamily "JetBrainsMono Nerd Font"
Set FontSize 16
Set Width 1200
Set Height 760
Set Padding 24
Set WindowBar Colorful
Set BorderRadius 10
Set Theme { "name": "progress", "black": "#0E1016", "red": "#FF8585", "green": "#4ADE80", "yellow": "#FBBF24", "blue": "#6CB6FF", "magenta": "#8F88FF", "cyan": "#6CB6FF", "white": "#E6E9F2", "brightBlack": "#7D87A1", "brightRed": "#FF8585", "brightGreen": "#4ADE80", "brightYellow": "#FBBF24", "brightBlue": "#6CB6FF", "brightMagenta": "#8F88FF", "brightCyan": "#6CB6FF", "brightWhite": "#FFFFFF", "background": "#0F1117", "foreground": "#E6E9F2", "selection": "#232846", "cursor": "#8F88FF" }
Set TypingSpeed 60ms
Env HOME "/tmp/progress-demo-home"
Env PROGRESS_DEMO_API "http://127.0.0.1:8765"
Env PS1 "$ "
Hide
Type "clear"
Enter
Show
Sleep 500ms
Type "progress"
Sleep 400ms
Hide
Backspace 8
Type "clear && ./progress-demo"
Enter
Sleep 1s
Show
Sleep 1s
Type "202300000000"
Sleep 400ms
Tab
Type "••••••••"
Sleep 300ms
Enter
Sleep 2.5s
Down
Sleep 300ms
Up
Sleep 500ms
Enter
Sleep 3s
Type "b"
Sleep 600ms
Down 2
Sleep 400ms
Enter
Sleep 2s
Down 6
Sleep 1.5s
Type "G"
Sleep 2.5s
Type "b"
Sleep 600ms
Down 4
Sleep 400ms
Enter
Sleep 3.5s
Type "b"
Sleep 600ms
Down 2
Sleep 400ms
Enter
Sleep 2s
Up 8
Sleep 400ms
Enter
Sleep 3.5s
Type "q"
Sleep 300ms
