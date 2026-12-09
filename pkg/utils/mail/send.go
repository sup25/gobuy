package mail

import (
	"fmt"
	"os"

	"gopkg.in/gomail.v2"
)

func SendVerificationEmail(toEmail, token string) error {
	m := gomail.NewMessage()
	m.SetHeader("From", os.Getenv("SMTP_FROM"))
	m.SetHeader("To", toEmail)
	m.SetHeader("Subject", "Verify your email")

	verifyLink := fmt.Sprintf("%s/verify-email?token=%s", os.Getenv("APP_BASE_URL"), token)
	m.SetBody("text/html", fmt.Sprintf("<p>Click to verify: <a href='%s'>Verify Email</a></p>", verifyLink))

	d := gomail.NewDialer(
		os.Getenv("SMTP_HOST"),
		587,
		os.Getenv("SMTP_USER"),
		os.Getenv("SMTP_PASS"),
	)

	return d.DialAndSend(m)
}

func SendPasswordResetEmail(toEmail, token string) error {
	m := gomail.NewMessage()
	m.SetHeader("From", os.Getenv("SMTP_FROM"))
	m.SetHeader("To", toEmail)
	m.SetHeader("Subject", "Reset your password")

	resetLink := fmt.Sprintf("%s/reset-password?token=%s", os.Getenv("APP_BASE_URL"), token)
	m.SetBody("text/html", fmt.Sprintf("<p>Click to reset your password: <a href='%s'>Reset Password</a></p>", resetLink))

	d := gomail.NewDialer(
		os.Getenv("SMTP_HOST"),
		587,
		os.Getenv("SMTP_USER"),
		os.Getenv("SMTP_PASS"),
	)

	return d.DialAndSend(m)
}
