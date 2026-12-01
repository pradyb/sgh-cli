# Records docs/demo.gif with VHS (https://github.com/charmbracelet/vhs).
# Run from the repo root with SGH_TOKEN exported and read access to the owner below:
#   vhs docs/demo.tape
# Use an owner whose repositories are all public: everything on screen ends up in the README.
# The final segment drives `sgh tui` with keystrokes (a = select all repos, 2 = commands panel, Down x5 = Branches).
Output docs/demo.gif

Set Shell bash
Set FontSize 15
Set Width 1270
Set Height 760
Set Padding 24
Set Theme "Catppuccin Mocha"
Set TypingSpeed 35ms

Type "# Which CI runs failed, across every repo?" Enter
Sleep 600ms
Type "sgh workflow list --org pradyb --failed --limit 8" Enter
Sleep 9s

Type "clear" Enter
Type "# Every tag, everywhere" Enter
Sleep 600ms
Type "sgh tag list --org pradyb --limit 12" Enter
Sleep 5s

Type "clear" Enter
Type "# Cut a release branch in all of them - preview first" Enter
Sleep 600ms
Type "sgh branch create --org pradyb --new Release-2.0 --ref main --dry-run" Enter
Sleep 7s

Type "clear" Enter
Type "# Or browse and act on all of it interactively" Enter
Sleep 600ms
Type "sgh tui" Enter
Sleep 4s
Type "a"
Sleep 1s
Type "2"
Sleep 600ms
Down 5
Sleep 800ms
Enter
Sleep 4s
Down 4
Sleep 2s
Type "q"
Sleep 1s
