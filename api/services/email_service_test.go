package services

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// startFakeSMTP starts a minimal SMTP server on a random port and returns host+port.
// It accepts exactly one connection and responds to the standard SMTP AUTH PLAIN flow.
func startFakeSMTP(t *testing.T) (host, port string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)

	addr := ln.Addr().String()
	parts := strings.SplitN(addr, ":", 2)
	host, port = parts[0], parts[1]

	t.Cleanup(func() { _ = ln.Close() })

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()

		_, _ = fmt.Fprintf(conn, "220 localhost ESMTP test\r\n")
		scanner := bufio.NewScanner(conn)
		inData := false
		for scanner.Scan() {
			line := scanner.Text()
			switch {
			case inData:
				if line == "." {
					_, _ = fmt.Fprintf(conn, "250 OK\r\n")
					inData = false
				}
			case strings.HasPrefix(line, "EHLO"), strings.HasPrefix(line, "HELO"):
				_, _ = fmt.Fprintf(conn, "250-localhost\r\n250 AUTH PLAIN LOGIN\r\n")
			case strings.HasPrefix(line, "AUTH"):
				_, _ = fmt.Fprintf(conn, "235 2.7.0 Authentication successful\r\n")
			case strings.HasPrefix(line, "MAIL FROM"):
				_, _ = fmt.Fprintf(conn, "250 OK\r\n")
			case strings.HasPrefix(line, "RCPT TO"):
				_, _ = fmt.Fprintf(conn, "250 OK\r\n")
			case line == "DATA":
				_, _ = fmt.Fprintf(conn, "354 Start mail input; end with <CRLF>.<CRLF>\r\n")
				inData = true
			case strings.HasPrefix(line, "QUIT"):
				_, _ = fmt.Fprintf(conn, "221 Bye\r\n")
				return
			}
		}
	}()

	return host, port
}

func TestNewEmailService_MissingConfig(t *testing.T) {
	require.NoError(t, os.Unsetenv("EMAIL_FROM"))
	require.NoError(t, os.Unsetenv("SMTP_HOST"))
	require.NoError(t, os.Unsetenv("SMTP_PORT"))

	svc, err := NewEmailService()
	assert.Nil(t, svc)
	assert.Error(t, err)
}

func TestNewEmailService_Success(t *testing.T) {
	t.Setenv("EMAIL_FROM", "test@example.com")
	t.Setenv("SMTP_HOST", "smtp.example.com")
	t.Setenv("SMTP_PORT", "587")

	svc, err := NewEmailService()
	require.NoError(t, err)
	assert.NotNil(t, svc)
}

func TestSendPasswordResetEmail_Success(t *testing.T) {
	host, port := startFakeSMTP(t)
	t.Setenv("FRONTEND_URL", "http://localhost:3000")

	svc := &EmailService{
		from:     "noreply@test.com",
		password: "testpass",
		smtpHost: host,
		smtpPort: port,
	}

	err := svc.SendPasswordResetEmail("user@test.com", "my-reset-token")
	assert.NoError(t, err)
}

func TestSendPasswordResetEmail_ConnectionFailed(t *testing.T) {
	svc := &EmailService{
		from:     "noreply@test.com",
		smtpHost: "127.0.0.1",
		smtpPort: "1", // port 1 — connection refused
	}

	err := svc.SendPasswordResetEmail("user@test.com", "token")
	assert.Error(t, err)
}
