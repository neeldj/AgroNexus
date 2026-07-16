package middleware

import (
	"net/url"
	"strings"
)

func IsOriginAllowed(origin string) bool {
	if origin == "" {
		return true
	}

	u, err := url.Parse(origin)
	if err != nil {
		return false
	}

	host := u.Host

	switch u.Scheme {
	case "http":
		switch host {
		case "localhost:3000", "localhost:3001",
			"127.0.0.1:3000", "127.0.0.1:3001":
			return true
		}
	case "https":
		if strings.HasSuffix(u.Hostname(), ".trycloudflare.com") {
			return true
		}
	}

	return false
}
