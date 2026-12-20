package ui

import (
	"errors"
	"net/url"
	"strings"
)

// SetP8Home selects presentation only, before RunContext. The regular desktop
// composition, authority, permissions and provider owners stay the same.
func (al *AppLauncher) SetP8Home(enabled bool) { al.p8Home = enabled }

// P8HomeURL preserves an already verified local attachment ticket. It neither
// creates credentials nor changes the runtime origin or grants an operation.
func P8HomeURL(authenticated string) (string, error) {
	u, err := url.Parse(authenticated)
	if err != nil || u.Scheme != "http" || u.Host != "127.0.0.1:43880" || u.User != nil ||
		(u.Path != "/" && u.Path != "") || u.RawQuery != "" || u.RawPath != "" ||
		!strings.HasPrefix(u.Fragment, "nm_bootstrap=") {
		return "", errors.New("invalid P8 local attachment")
	}
	if _, valid := localTokenKey(strings.TrimPrefix(u.Fragment, "nm_bootstrap=")); !valid {
		return "", errors.New("invalid P8 local attachment")
	}
	u.Path = "/p8.html"
	return u.String(), nil
}
