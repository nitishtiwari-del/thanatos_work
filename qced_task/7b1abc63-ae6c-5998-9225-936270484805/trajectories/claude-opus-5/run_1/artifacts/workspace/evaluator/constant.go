package evaluator

const (
	// globalGitConfigPath is the path to the global git config file, relative
	// to `$XDG_CONFIG_PATH` (or `$HOME/.config` when not set).
	globalGitConfigPath = "git/config"

	// legacyGlobalGitConfigPath is the path to the legacy global git config
	// file relative to `$HOME`.
	legacyGlobalGitConfigPath = ".gitconfig"

	// defaultGlobalGitExcludePath is the default global git exclude path, when
	// `core.excludesfile` is not defined in any of the config files.
	defaultGlobalGitExcludePath = "git/ignore"

	// localGitPath is the path to the local `.git` path relative to the
	// repository root.
	localGitPath = ".git"

	// gitignoreFile is the filename of the `.gitignore` files inside a
	// repository root.
	gitignoreFile = ".gitignore"

	// localGitExcludePath is the path to the local git exclude file relative
	// to the git repository root.
	localGitExcludePath = ".git/info/exclude"
)
