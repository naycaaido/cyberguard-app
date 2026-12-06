package scans

import (
	"errors"
	"net/url"
	"strings"
)

func validateURL(raw string) (string, string, error) {
	raw = strings.TrimSpace(raw)
	if len(raw) == 0 || len(raw) > 2048 {
		return "", "", errors.New("invalid URL")
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil || u.Opaque != "" {
		return "", "", errors.New("invalid URL")
	}
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return "", "", errors.New("invalid URL")
	}
	for k := range query {
		switch strings.ToLower(k) {
		case "token", "key", "apikey", "password", "pass", "session", "auth", "code":
			return "", "", errors.New("sensitive query parameter")
		}
	}
	return raw, strings.ToLower(u.Hostname()), nil
}
