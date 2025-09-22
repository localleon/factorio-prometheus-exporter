#!/bin/bash

# Simple script to install save-stats-every-tick mod to Factorio mods folder

FACTORIO_MODS_DIR="/mnt/c/Users/leonr/AppData/Roaming/Factorio/mods"
MOD_SOURCE_DIR="save-stats-every-tick_0.1.0"

echo "Installing save-stats-every-tick mod..."

# Check if source mod directory exists
if [ ! -d "$MOD_SOURCE_DIR" ]; then
    echo "Error: $MOD_SOURCE_DIR directory not found!"
    exit 1
fi

# Check if Factorio mods directory exists
if [ ! -d "$FACTORIO_MODS_DIR" ]; then
    echo "Error: Factorio mods directory not found at $FACTORIO_MODS_DIR"
    exit 1
fi

# Copy the mod directory to Factorio mods folder
cp -r "$MOD_SOURCE_DIR" "$FACTORIO_MODS_DIR/"

if [ $? -eq 0 ]; then
    echo "Successfully installed save-stats-every-tick mod to $FACTORIO_MODS_DIR"
else
    echo "Error: Failed to copy mod files"
    exit 1
fi