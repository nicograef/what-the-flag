// Package config loads the backend's settings from the environment.
package config

import (
	"errors"
	"net"
	"net/url"
	"strings"
)

// DatabaseURL reads the database settings through getenv, usually os.Getenv, and returns the PostgreSQL
// connection URL with escaped credentials.
func DatabaseURL(getenv func(string) string) (string, error) {
	env := map[string]string{}
	var missing []string
	for _, name := range []string{"DB_HOST", "POSTGRES_USER", "POSTGRES_PASSWORD", "POSTGRES_DB"} {
		env[name] = getenv(name)
		if env[name] == "" {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return "", errors.New("missing environment variables: " + strings.Join(missing, ", "))
	}
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(env["POSTGRES_USER"], env["POSTGRES_PASSWORD"]),
		Host:     net.JoinHostPort(env["DB_HOST"], "5432"),
		Path:     "/" + env["POSTGRES_DB"],
		RawQuery: "sslmode=disable",
	}
	return u.String(), nil
}
