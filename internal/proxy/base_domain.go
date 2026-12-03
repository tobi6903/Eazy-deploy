package proxy

import (
	"net"
	"os"
)

// BaseHost is BASE_DOMAIN without its port. BASE_DOMAIN keeps the port so that
// generated links work locally, but incoming hostnames are compared without one.
func BaseHost() string {
	domain := os.Getenv("BASE_DOMAIN")
	if host, _, err := net.SplitHostPort(domain); err == nil {
		return host
	}
	return domain
}
