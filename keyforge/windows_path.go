package keyforge

import (
	"errors"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// Validate before any Windows pathname normalisation. Restrict namespace syntax
// to conventional local-drive paths or ordinary relative paths.
func windowsPathParts(path string) (string, []string, error) {
	bad := errors.New("invalid Windows path")
	if !utf8.ValidString(path) || path == "" {
		return "", nil, bad
	}
	path = strings.ReplaceAll(path, "/", `\`)
	drive := ""
	if len(path) >= 2 && path[1] == ':' {
		if len(path) < 4 || path[2] != '\\' || !((path[0] >= 'a' && path[0] <= 'z') || (path[0] >= 'A' && path[0] <= 'Z')) {
			return "", nil, bad
		}
		drive = strings.ToUpper(path[:2])
		path = path[3:]
	}
	parts := strings.Split(path, `\`)
	for _, p := range parts {
		if p == "" || p == "." || p == ".." || strings.HasSuffix(p, ".") || strings.HasSuffix(p, " ") || len(utf16.Encode([]rune(p))) > 255 {
			return "", nil, bad
		}
		for _, r := range p {
			if r < 32 || strings.ContainsRune(`<>:"|?*`, r) {
				return "", nil, bad
			}
		}
		base := strings.ToUpper(strings.TrimRight(strings.SplitN(p, ".", 2)[0], " "))
		switch base {
		case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
			return "", nil, bad
		}
		for _, prefix := range []string{"COM", "LPT"} {
			if strings.HasPrefix(base, prefix) && strings.Contains("123456789¹²³", strings.TrimPrefix(base, prefix)) && len([]rune(strings.TrimPrefix(base, prefix))) == 1 {
				return "", nil, bad
			}
		}
	}
	return drive, parts, nil
}
