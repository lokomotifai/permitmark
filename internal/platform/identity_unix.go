//go:build !windows

package platform

func productionUserIdentity() (string, error) { return "", nil }
