package main

import (
	"errors"
	"net"
	"net/netip"
	"os"
	"strconv"
	"strings"
)

type RuntimeConfig struct {
	Geo            GeoConfig
	DatabasePath   string
	RetentionDays  int
	DatabaseMaxMB  int64
	WebEnabled     bool
	WebListen      string
	WebBasePath    string
	AdminUsername  string
	AdminPassword  string
	SecureCookie   bool
	VisitorIPURL   string
	TrustedProxies []netip.Prefix
}

func runtimeConfig() (RuntimeConfig, error) {
	c := RuntimeConfig{DatabasePath: "/var/lib/wzxjdssh/records.sqlite", RetentionDays: 90, WebEnabled: true, WebListen: ":2223", WebBasePath: "", AdminUsername: "admin"}
	if err := c.configureVisitor(os.Getenv); err != nil {
		return c, err
	}
	for name, dst := range map[string]*string{"WZXJDSSH_DATABASE_PATH": &c.DatabasePath, "WZXJDSSH_WEB_LISTEN": &c.WebListen, "WZXJDSSH_ADMIN_PASSWORD": &c.AdminPassword} {
		if v, ok := os.LookupEnv(name); ok {
			*dst = v
		}
	}
	if v := os.Getenv("WZXJDSSH_ADMIN_USERNAME"); v != "" {
		c.AdminUsername = v
	}
	issues := deploymentIssues(c)
	if v := os.Getenv("WZXJDSSH_RETENTION_DAYS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 36500 {
			issues = append(issues, rangeIssue("WZXJDSSH_RETENTION_DAYS", 1, 36500, c.RetentionDays))
		} else {
			c.RetentionDays = n
		}
	}
	if v := os.Getenv("WZXJDSSH_DATABASE_MAX_MB"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 0 || n > 1048576 {
			issues = append(issues, deploymentIssue{"WZXJDSSH_DATABASE_MAX_MB 应为 0–1048576 的整数（MiB），0 关闭容量清理", "WZXJDSSH_DATABASE_MAX_MB must be 0..1048576 MiB (0 disables size-based cleanup)", "WZXJDSSH_DATABASE_MAX_MB=0"})
		} else {
			c.DatabaseMaxMB = n
		}
	}
	// Never expose a fallback Web listener when the requested binding is ambiguous.
	if v := os.Getenv("WZXJDSSH_WEB_ENABLED"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return c, errors.New("WZXJDSSH_WEB_ENABLED must be true or false")
		}
		c.WebEnabled = b
	}
	if v := os.Getenv("WZXJDSSH_WEB_SECURE_COOKIE"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			issues = append(issues, booleanIssue("WZXJDSSH_WEB_SECURE_COOKIE", true))
		} else {
			c.SecureCookie = b
		}
	}
	base := os.Getenv("WZXJDSSH_WEB_BASE_PATH")
	if base != "" && base != "/" {
		base = strings.TrimSuffix(base, "/")
		if !strings.HasPrefix(base, "/") || strings.Contains(base, "//") {
			return c, errors.New("WZXJDSSH_WEB_BASE_PATH must be an absolute URL path")
		}
		for _, part := range strings.Split(base[1:], "/") {
			if part == "" || part == "." || part == ".." {
				return c, errors.New("invalid Web UI base path")
			}
			for _, b := range []byte(part) {
				if !((b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '-' || b == '_') {
					return c, errors.New("Web UI path supports letters, digits, hyphen and underscore")
				}
			}
		}
		c.WebBasePath = base
	}
	if c.DatabasePath == "" {
		return c, errors.New("WZXJDSSH_DATABASE_PATH cannot be empty")
	}
	var geoErr error
	c.Geo, geoErr = geoConfig(c.DatabasePath, os.Getenv)
	if geoErr != nil {
		var invalid *deploymentConfigError
		if !errors.As(geoErr, &invalid) {
			return c, geoErr
		}
		issues = append(issues, invalid.Issues...)
	}
	if c.WebEnabled {
		_, port, err := net.SplitHostPort(c.WebListen)
		if err != nil {
			return c, errors.New("invalid WZXJDSSH_WEB_LISTEN")
		}
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 {
			return c, errors.New("invalid Web UI port")
		}
	}
	if len(issues) != 0 {
		return c, &deploymentConfigError{Issues: issues}
	}
	return c, nil
}
