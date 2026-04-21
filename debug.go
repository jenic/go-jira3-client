package jira

// Debug controls in this file affect the package's stderr request logging.

var debugLevel int

// SetDebug preserves compatibility with boolean flag: true -> level 1, false -> 0.
func SetDebug(v bool) {
	if v {
		debugLevel = 1
	} else {
		debugLevel = 0
	}
}

// SetDebugLevel sets numeric debug verbosity. 0 disables, 1 = basic, 2 = include body previews.
func SetDebugLevel(level int) {
	if level < 0 {
		level = 0
	}
	debugLevel = level
}

// debugEnabled reports whether any debug logging is enabled.
func debugEnabled() bool { return debugLevel > 0 }

// debugAtLeast reports whether the configured debug level meets or exceeds level.
func debugAtLeast(level int) bool { return debugLevel >= level }
