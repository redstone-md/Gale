package devrunner

import "runtime"

func isWindows() bool { return runtime.GOOS == "windows" }
