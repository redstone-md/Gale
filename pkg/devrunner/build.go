package devrunner

// BuildArgsForRuntime returns go-build arguments adjusted for binaries that
// should run on another machine without requiring the local CGO toolchain DLLs.
func BuildArgsForRuntime(extra []string) []string {
	args := make([]string, 0, len(extra)+1)
	if isWindows() && !hasLdflags(extra) {
		args = append(args, "-ldflags=-extldflags=-static")
	}
	args = append(args, extra...)
	return args
}

func hasLdflags(args []string) bool {
	for i, arg := range args {
		if arg == "-ldflags" && i+1 < len(args) {
			return true
		}
		if len(arg) >= len("-ldflags=") && arg[:len("-ldflags=")] == "-ldflags=" {
			return true
		}
	}
	return false
}
