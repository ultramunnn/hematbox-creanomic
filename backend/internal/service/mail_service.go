package service

import (
	"fmt"
	"os"
	"strconv"

	gomail "gopkg.in/gomail.v2"
)

// SendResetEmail sends reset link via SMTP (Mailtrap)
func SendResetEmail(toEmail, token string) error {
	host := os.Getenv("MAIL_HOST")    // sandbox.smtp.mailtrap.io
	portStr := os.Getenv("MAIL_PORT") // 2525
	username := os.Getenv("MAIL_USERNAME")
	password := os.Getenv("MAIL_PASSWORD")
	frontendUrl := os.Getenv("FRONTEND_URL") // e.g. http://localhost:3000

	if portStr == "" {
		portStr = "2525"
	}
	port, _ := strconv.Atoi(portStr)

	resetLink := fmt.Sprintf("%s/reset-password?token=%s", frontendUrl, token)

	m := gomail.NewMessage()
	// From header: use a recognizable name/email; Mailtrap ignores but shows in inbox
	from := os.Getenv("MAIL_FROM")
	if from == "" {
		from = username // fallback
	}
	m.SetHeader("From", from)
	m.SetHeader("To", toEmail)
	m.SetHeader("Subject", "Reset Password")
	body := fmt.Sprintf("Klik link berikut untuk mereset password (berlaku 1 jam):\n\n%s\n\nJika bukan Anda, abaikan email ini.", resetLink)
	// HTML version (optional)
	htmlBody := fmt.Sprintf("<p>Klik link berikut untuk mereset password (berlaku 1 jam):</p><p><a href=\"%s\">%s</a></p>", resetLink, resetLink)
	m.SetBody("text/plain", body)
	m.AddAlternative("text/html", htmlBody)

	d := gomail.NewDialer(host, port, username, password)
	// Mailtrap supports unencrypted on 2525; if using other providers consider TLS config
	return d.DialAndSend(m)
}
