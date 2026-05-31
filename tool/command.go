package tool

import (
	"fmt"
	"os"
	"strings"
)

func commandPath() string {
	paths := []string{
		os.Getenv("PATH"),
		"/opt/homebrew/bin",
		"/usr/local/bin",
		"/Applications/Docker.app/Contents/Resources/bin",
		"/usr/bin",
		"/bin",
		"/usr/sbin",
		"/sbin",
	}

	seen := make(map[string]struct{}, len(paths))
	ordered := make([]string, 0, len(paths))
	for _, candidate := range paths {
		for _, part := range strings.Split(candidate, ":") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			if _, exists := seen[part]; exists {
				continue
			}
			seen[part] = struct{}{}
			ordered = append(ordered, part)
		}
	}

	return strings.Join(ordered, ":")
}

func commandEnv() []string {
	return append(os.Environ(), fmt.Sprintf("PATH=%s", commandPath()))
}
