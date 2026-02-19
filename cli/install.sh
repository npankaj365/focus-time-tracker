#!/bin/bash
set -e

cd "$(dirname "$0")"

echo "Building focus CLI..."
go build -o focus .

echo "Installing to /usr/local/bin..."
cp focus /usr/local/bin/focus

# Place chime next to binary if available
if [ -f ../chime.mp3 ]; then
    cp ../chime.mp3 /usr/local/bin/chime.mp3
fi

echo "Done. Run 'focus start' from any terminal."
