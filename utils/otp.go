package utils

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"net/smtp"
	"sync"
	"time"
)

type OTPData struct {
	Code      string
	ExpiresAt time.Time
}

var otpStore = struct {
	sync.RWMutex
	store map[string]OTPData
}{store: make(map[string]OTPData)}

// GenerateOTP generates a numeric OTP
func GenerateOTP(length int) string {
	digits := "0123456789"
	otp := make([]byte, length)
	for i := 0; i < length; i++ {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(digits))))
		otp[i] = digits[n.Int64()]
	}
	return string(otp)
}

// Store OTP with expiry
func StoreOTP(phone, otp string, expiryMinutes int) {
	otpStore.Lock()
	defer otpStore.Unlock()
	otpStore.store[phone] = OTPData{
		Code:      otp,
		ExpiresAt: time.Now().Add(time.Duration(expiryMinutes) * time.Minute),
	}
}

// Verify OTP
func VerifyOTP(phone, otp string) bool {
	otpStore.RLock()
	data, exists := otpStore.store[phone]
	otpStore.RUnlock()

	if !exists || data.Code != otp || time.Now().After(data.ExpiresAt) {
		return false
	}

	otpStore.Lock()
	delete(otpStore.store, phone) // remove after successful verification
	otpStore.Unlock()

	return true
}

var (
	SMTPHost    = "smtp.gmail.com"      // or your SMTP host
	SMTPPort    = "587"                 // SMTP port
	EmailSender = "youremail@gmail.com" // sender email
	EmailPass   = "your_email_password" // app password or SMTP password
)

// SendEmail sends a simple email with a subject and message
func SendEmail(to, message string) error {
	auth := smtp.PlainAuth("", EmailSender, EmailPass, SMTPHost)

	subject := "Subject: OTP Verification\n"
	body := fmt.Sprintf("Hello,\n\n%s\n\nThis OTP will expire in 5 minutes.", message)
	msg := []byte(subject + "\n" + body)

	err := smtp.SendMail(SMTPHost+":"+SMTPPort, auth, EmailSender, []string{to}, msg)
	if err != nil {
		fmt.Println("Error sending email:", err)
		return err
	}

	fmt.Println("Email sent successfully to:", to)
	return nil
}
