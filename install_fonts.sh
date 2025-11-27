#!/bin/bash
mkdir -p ~/.local/share/fonts
cp /home/clement/.antigravity/extensions/seyyedkhandon.firacode-2.2.2-universal/firaCodeFont/*.ttf ~/.local/share/fonts/
fc-cache -f -v
echo "Fonts installed and cache updated."
