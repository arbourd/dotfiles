#!/bin/sh
set -e

# Default: system
defaults write com.superlogical.rex Workspace.appearance -string "dark"

# Default: comfortable
defaults write com.superlogical.rex Workspace.paneDensity -string "comfortable"

# Default: default
defaults write com.superlogical.rex Workspace.shellIconTheme -string "themed"

# Default: top
defaults write com.superlogical.rex Workspace.tabBarEdge -string "top"

# Default: always
defaults write com.superlogical.rex Workspace.tabIconColorMode -string "always"

# Default: 3
defaults write com.superlogical.rex Workspace.tabIconCount -int 5

# Default: horizontal
defaults write com.superlogical.rex Workspace.tabStyle -string "horizontal"

# Default: false
defaults write com.superlogical.rex Workspace.tabsFillAvailableSpace -bool false

# Default: block
defaults write com.superlogical.rex Workspace.terminalCursorStyle -string "underline"

# Default: Menlo
defaults write com.superlogical.rex Workspace.terminalFontName -string "Source Code Pro for Powerline"

# Default: ""
defaults write com.superlogical.rex Workspace.terminalStartupCommand -string "/opt/homebrew/bin/fish"

# Default: false
defaults write com.superlogical.rex rex.agents.names-sessions -bool false

# Default: false
defaults write com.superlogical.rex rex.client.remoteControl -bool true
