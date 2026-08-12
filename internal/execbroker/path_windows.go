//go:build windows

package execbroker

func isLocalAbsolutePath(value string) bool {
	if len(value) < 3 || !asciiLetter(value[0]) || value[1] != ':' || (value[2] != '\\' && value[2] != '/') {
		return false
	}
	for index := 2; index < len(value); index++ {
		if value[index] == ':' {
			return false
		}
	}
	return true
}

func asciiLetter(value byte) bool {
	return value >= 'A' && value <= 'Z' || value >= 'a' && value <= 'z'
}
