package install

// Pinned versions updated by Renovate. Keep markers above their values and URLs on one line.

// Bootstrap scripts are fetched by commit, because a tag can be moved after review.
// Renovate updates each version with its commit.

// renovate: datasource=github-tags depName=junegunn/vim-plug
const VimPlugVersion = "0.15.0"
const VimPlugCommit = "4c4e56b5f7384369927a075804b6a17de7644edd"

// renovate: datasource=github-tags depName=jorgebucaran/fisher
const FisherVersion = "4.4.8"
const FisherCommit = "a04308be92daa6cfecdbb0ca58b1e8508664cff2"

// BrewInstallURL is the Homebrew installer pinned to a Homebrew/install commit.
var BrewInstallURL = "https://raw.githubusercontent.com/Homebrew/install/6cb910c93f8194b1661a490278a488482399d380/install.sh"

// VimPlugURL is the pinned vim-plug script.
var VimPlugURL = "https://raw.githubusercontent.com/junegunn/vim-plug/" + VimPlugCommit + "/plug.vim"

// FisherBaseURL is the Fisher repository's raw-content root; the script is fetched at
// FisherCommit. It is a variable so tests can point it at httptest.
var FisherBaseURL = "https://raw.githubusercontent.com/jorgebucaran/fisher"
