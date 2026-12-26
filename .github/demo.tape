# SPDX-FileCopyrightText: 2026 Sebastien Rousseau
# SPDX-License-Identifier: MIT OR Apache-2.0
#
# The README demo: make demo renders .github/demo.gif from this file with
# VHS (https://github.com/charmbracelet/vhs). It runs the draft built from
# this checkout on the invented paper in .github/demo, offline and with no
# model, then examples/dashboard: the real interface, whose engine is a
# script and whose article is therefore not a model's.

Output .github/demo.gif

Set Shell "bash"
Set FontSize 16
Set Width 1280
Set Height 760
Set Padding 20
Set TypingSpeed 35ms
Set Framerate 15
Set Theme "Catppuccin Mocha"

Hide
Type `export PATH="$DEMO_BIN:$PATH" PS1='$ '; cd .github/demo; clear`
Enter
Show

Type "cat results.csv"
Enter
Sleep 2s

Type "draft check --offline --no-support --data results.csv --fail-on any article.md"
Enter
Sleep 6s

Type "clear; dashboard   # go run ./examples/dashboard: a scripted engine, no model"
Sleep 1s
Enter
Sleep 22s
Type "q"
Sleep 1s
