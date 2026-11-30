# Records docs/demo.gif with VHS (https://github.com/charmbracelet/vhs).
# Run from the repo root with SGH_TOKEN exported and read access to the owner below:
#   vhs docs/demo.tape
# Use an owner whose repositories are all public: everything on screen ends up in the README.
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
Sleep 6s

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
