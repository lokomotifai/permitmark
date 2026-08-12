//go:build windows

package platform

func productionUserIdentity() (string, error) {
	sid, cleanup, err := currentUserSID()
	if err != nil {
		return "", err
	}
	defer cleanup()
	return sidString(sid)
}
