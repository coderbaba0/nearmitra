package audioipc

import (
	"net/url"
	"strconv"
	"strings"
	"time"
)

// UIBootstrap is a short-lived browser attachment ticket, not a resource
// observation. It is deliberately published on a separate current-user pipe
// and must never be included in Workspace, audio, replay or MCP snapshots.
type UIBootstrap struct {
	Version   int       `json:"version"`
	Available bool      `json:"available"`
	Origin    string    `json:"origin,omitempty"`
	Ticket    string    `json:"ticket,omitempty"`
	ExpiresAt time.Time `json:"expires_at,omitempty"`
	Reason    string    `json:"reason,omitempty"`
}

func unavailableUIBootstrap(reason string) UIBootstrap {
	return UIBootstrap{Version: 1, Reason: reason}
}

func validUIBootstrap(value UIBootstrap, now time.Time) bool {
	if value.Version != 1 {
		return false
	}
	if !value.Available {
		return value.Origin == "" && value.Ticket == "" && value.ExpiresAt.IsZero() &&
			strings.TrimSpace(value.Reason) != "" && len(value.Reason) <= 512
	}
	if value.Reason != "" || len(value.Ticket) != 64 ||
		!value.ExpiresAt.After(now) || value.ExpiresAt.After(now.Add(time.Minute)) {
		return false
	}
	for _, digit := range value.Ticket {
		if !(digit >= '0' && digit <= '9' || digit >= 'a' && digit <= 'f') {
			return false
		}
	}
	origin, err := url.Parse(value.Origin)
	if err != nil || origin.Scheme != "http" || origin.User != nil || origin.Opaque != "" ||
		origin.Path != "" || origin.RawPath != "" || origin.RawQuery != "" || origin.ForceQuery || origin.Fragment != "" {
		return false
	}
	port, err := strconv.Atoi(origin.Port())
	return err == nil && port >= 1 && port <= 65535 &&
		origin.Host == "127.0.0.1:"+strconv.Itoa(port) && value.Origin == "http://"+origin.Host
}
