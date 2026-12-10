#!/bin/sh
set -e

## Global
#

# Disable automatic capitalization
defaults write NSGlobalDomain NSAutomaticCapitalizationEnabled -bool false

# Disable automatic period substitution
defaults write NSGlobalDomain NSAutomaticPeriodSubstitutionEnabled -bool false

# Disable smart dashes
defaults write NSGlobalDomain NSAutomaticDashSubstitutionEnabled -bool false

# Disable smart quotes
defaults write NSGlobalDomain NSAutomaticQuoteSubstitutionEnabled -bool false

# Disable auto-correct
defaults write NSGlobalDomain NSAutomaticSpellingCorrectionEnabled -bool false


## Input
#

# Disable emoji function key
defaults write com.apple.HIToolbox AppleFnUsageType -int 0

# Disable "Ask Siri about active window" (Shift-Command-Space)
defaults write com.apple.symbolichotkeys AppleSymbolicHotKeys -dict-add 263 \
  '<dict><key>enabled</key><false/><key>value</key><dict><key>type</key><string>standard</string><key>parameters</key><array><integer>32</integer><integer>49</integer><integer>1179648</integer></array></dict></dict>'
/System/Library/PrivateFrameworks/SystemAdministration.framework/Resources/activateSettings -u

# Disable mouse shake magnification
defaults write NSGlobalDomain CGDisableCursorLocationMagnification -bool true


## Menu bar
#

# Show AM/PM, hide date and day of the week in the clock
defaults write com.apple.menuextra.clock ShowAMPM -bool true
defaults write com.apple.menuextra.clock ShowDate -int 2
defaults write com.apple.menuextra.clock ShowDayOfWeek -bool false

# Disable input menu
defaults write com.apple.controlcenter "NSStatusItem Visible TextInputMenu" -bool false


## Dock
#

# Set dock size
defaults write com.apple.dock tilesize -int 35

# Disable recent applications
defaults write com.apple.dock show-recents -bool false

# Disable mouseover magnification
defaults write com.apple.dock magnification -bool false


## Window Manager
#

# Disable show desktop on click
defaults write com.apple.WindowManager EnableStandardClickToShowDesktop -bool false


## Login
#

# Disable app resume on login
defaults write com.apple.loginwindow TALLogoutSavesState -bool false


## Safari
#

defaults write com.apple.Safari HomePage -string "favorites://"
defaults write com.apple.Safari NewTabBehavior -int 4
defaults write com.apple.Safari NewWindowBehavior -int 4


## App Store
#

# Disable review popups
defaults write com.apple.appstore InAppReviewEnabled -bool false


## Network
#

# Disable .DS_Store creation on network drives
# Ref: https://support.apple.com/en-ca/HT208209
defaults write com.apple.desktopservices DSDontWriteNetworkStores -bool true


## Time Machine
#

# Disable popup when new disk is mounted
defaults write com.apple.TimeMachine DoNotOfferNewDisksForBackup -bool true


## Restart services
#

# Flush cached prefs first so the restarted processes read the new values
killall cfprefsd
killall ControlCenter
killall Dock
