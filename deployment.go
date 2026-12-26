package main

import (
	"context"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
	"unicode"
	"unicode/utf8"
)

type deploymentIssue struct {
	Chinese string
	English string
	Example string `json:"-"`
}

func booleanIssue(key string, fallback bool) deploymentIssue {
	return deploymentIssue{key + " 应为 true 或 false", key + " must be true or false", fmt.Sprintf("%s=%t", key, fallback)}
}

func rangeIssue(key string, low, high, fallback int) deploymentIssue {
	return deploymentIssue{
		fmt.Sprintf("%s 应为 %d 至 %d 之间的整数", key, low, high),
		fmt.Sprintf("%s must be an integer from %d to %d", key, low, high),
		fmt.Sprintf("%s=%d", key, fallback),
	}
}

type deploymentConfigError struct{ Issues []deploymentIssue }

func (e *deploymentConfigError) Error() string {
	var messages []string
	for _, issue := range e.Issues {
		messages = append(messages, issue.Chinese+" / "+issue.English)
	}
	return strings.Join(messages, "; ")
}

func deploymentIssues(c RuntimeConfig) []deploymentIssue {
	var issues []deploymentIssue
	if c.AdminPassword == "" {
		issues = append(issues, deploymentIssue{"WZXJDSSH_ADMIN_PASSWORD 为必填项，至少 8 个字符且不含空白", "WZXJDSSH_ADMIN_PASSWORD is required (at least 8 characters, no whitespace)", ""})
	} else {
		if utf8.RuneCountInString(c.AdminPassword) < 8 {
			issues = append(issues, deploymentIssue{"WZXJDSSH_ADMIN_PASSWORD 长度不足 8 个字符", "WZXJDSSH_ADMIN_PASSWORD must contain at least 8 characters", ""})
		}
		if strings.ContainsFunc(c.AdminPassword, unicode.IsSpace) || strings.ContainsRune(c.AdminPassword, '\ufeff') {
			issues = append(issues, deploymentIssue{"WZXJDSSH_ADMIN_PASSWORD 含有空白字符", "WZXJDSSH_ADMIN_PASSWORD must not contain whitespace", ""})
		}
	}
	if strings.ContainsFunc(c.AdminUsername, unicode.IsSpace) || strings.ContainsRune(c.AdminUsername, '\ufeff') {
		issues = append(issues, deploymentIssue{"WZXJDSSH_ADMIN_USERNAME 含有空白字符", "WZXJDSSH_ADMIN_USERNAME must not contain whitespace", "WZXJDSSH_ADMIN_USERNAME=admin"})
	}
	if len(c.AdminUsername) > 128 {
		issues = append(issues, deploymentIssue{"WZXJDSSH_ADMIN_USERNAME 不得超过 128 字节", "WZXJDSSH_ADMIN_USERNAME must not exceed 128 bytes", "WZXJDSSH_ADMIN_USERNAME=admin"})
	}
	return issues
}

func logDeploymentPaused(logger *log.Logger, issues []deploymentIssue) {
	var message strings.Builder
	message.WriteString("ERROR 启动已暂停：请完善编排环境参数。 / Startup paused: complete the Compose environment configuration.")
	for _, issue := range issues {
		fmt.Fprintf(&message, "\n  %s\n  %s", issue.Chinese, issue.English)
	}
	message.WriteString("\n  保存配置并重新创建容器。 / Save the configuration and recreate the container.")
	logger.Print(message.String())
}

func waitDeploymentPaused(ctx context.Context, logger *log.Logger, issues []deploymentIssue, ticks <-chan time.Time) {
	logDeploymentPaused(logger, issues)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticks:
			logDeploymentPaused(logger, issues)
		}
	}
}

func deploymentHandler(c RuntimeConfig, issues []deploymentIssue) http.Handler {
	page := template.Must(template.New("deployment").Parse(string(mustDeploymentPage())))
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw.Header().Set("Cache-Control", "no-store")
		rw.Header().Set("X-Content-Type-Options", "nosniff")
		rw.Header().Set("Referrer-Policy", "no-referrer")
		rw.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
		base := c.WebBasePath
		if r.URL.Path == base && base != "" {
			http.Redirect(rw, r, base+"/", http.StatusPermanentRedirect)
			return
		}
		if !strings.HasPrefix(r.URL.Path, base+"/") {
			http.NotFound(rw, r)
			return
		}
		path := strings.TrimPrefix(r.URL.Path, base)
		if r.Method == http.MethodGet || r.Method == http.MethodHead {
			switch path {
			case "/style.css", "/theme.js", "/i18n.js", "/deployment.js", "/logo.svg", "/logo-light.svg", "/favicon.svg", "/favicon.ico", "/apple-touch-icon.png":
				data, err := webFiles.ReadFile("web" + path)
				if err != nil {
					http.NotFound(rw, r)
					return
				}
				kind := "application/javascript; charset=utf-8"
				if path == "/style.css" {
					kind = "text/css; charset=utf-8"
				} else if strings.HasSuffix(path, ".svg") {
					kind = "image/svg+xml"
				} else if strings.HasSuffix(path, ".ico") {
					kind = "image/x-icon"
				} else if strings.HasSuffix(path, ".png") {
					kind = "image/png"
				}
				rw.Header().Set("Content-Type", kind)
				if r.Method != http.MethodHead {
					rw.Write(data)
				}
				return
			case "/":
				rw.Header().Set("Content-Type", "text/html; charset=utf-8")
				// Let proxies pass the guidance page through. Only /healthz reports readiness.
				rw.WriteHeader(http.StatusOK)
				if r.Method != http.MethodHead {
					_ = page.Execute(rw, struct {
						Issues  []deploymentIssue
						Version string
					}{issues, version})
				}
				return
			}
		}
		if path == "/healthz" || strings.HasPrefix(path, "/api/") {
			sendJSON(rw, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "startup_paused", "issues": issues})
			return
		}
		http.NotFound(rw, r)
	})
}

func mustDeploymentPage() []byte {
	page, err := webFiles.ReadFile("web/deployment.html")
	if err != nil {
		panic(err) // Required embedded resource, checked at build time.
	}
	return page
}

func runDeploymentPaused(c RuntimeConfig, issues []deploymentIssue) int {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	logger := log.New(os.Stderr, "", log.LstdFlags)
	if c.WebEnabled {
		server := &http.Server{Handler: deploymentHandler(c, issues), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384}
		listener, err := net.Listen("tcp", c.WebListen)
		if err != nil {
			logger.Print("ERROR 配置提示页无法监听，请检查 Web 地址或端口。 / Cannot listen for the configuration page; check the Web address and port.")
		} else {
			go func() {
				if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
					logger.Print("ERROR 配置提示页已停止。 / Configuration page server stopped.")
				}
			}()
			defer func() {
				shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				if server.Shutdown(shutdown) != nil {
					_ = server.Close()
				}
			}()
		}
	}
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	waitDeploymentPaused(ctx, logger, issues, ticker.C)
	return 0
}
