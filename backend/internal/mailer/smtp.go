package mailer

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"
	"time"
)

type SMTP struct {
	Host, Port, From, Username, Password string
	RequireTLS                           bool
}

func (m SMTP) SendCode(ctx context.Context, recipient, code string) error {
	dialer := net.Dialer{Timeout: 5 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(m.Host, m.Port))
	if err != nil {
		return fmt.Errorf("mail connection unavailable")
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(8 * time.Second))
	client, err := smtp.NewClient(conn, m.Host)
	if err != nil {
		return fmt.Errorf("mail service unavailable")
	}
	defer client.Close()
	if ok, _ := client.Extension("STARTTLS"); ok {
		if err = client.StartTLS(&tls.Config{ServerName: m.Host, MinVersion: tls.VersionTLS12}); err != nil {
			return fmt.Errorf("mail TLS unavailable")
		}
	} else if m.RequireTLS {
		return fmt.Errorf("mail TLS required")
	}
	if m.Username != "" {
		if err = client.Auth(smtp.PlainAuth("", m.Username, m.Password, m.Host)); err != nil {
			return fmt.Errorf("mail authentication unavailable")
		}
	}
	if err = client.Mail(m.From); err != nil {
		return err
	}
	if err = client.Rcpt(recipient); err != nil {
		return err
	}
	writer, err := client.Data()
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(writer, "From: %s\r\nTo: %s\r\nSubject: Your fufu sign-in code\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\nYour sign-in code is %s. It expires in 10 minutes.\r\nIf you did not request this, you can ignore this email.\r\n", m.From, recipient, code)
	if err != nil {
		return err
	}
	if err = writer.Close(); err != nil {
		return err
	}
	return client.Quit()
}
