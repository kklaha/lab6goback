package utils

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"lab6bakc/models"
)

func GenerateRandomString(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}
func GenerateLogin() string {
	return "user_" + GenerateRandomString(3)
}
func GeneratePassword(n int) string {
	return GenerateRandomString(8)
}
func PasswordHashcode(password, login string) string {
	h := sha256.New()
	h.Write([]byte(login + password + models.PEPPER))
	return hex.EncodeToString(h.Sum(nil))
}
func VerifyPassword(password, login, hash string) bool {
	expected := PasswordHashcode(password, login)
	return subtle.ConstantTimeCompare([]byte(expected), []byte(hash)) == 1
}
func GenerateSessionToken() string {
	return GenerateRandomString(32)
}
func CheckAdminCredentials(login, password string) bool {
	if login != models.AdminUser {
		return false
	}
	if password != models.AdminPassword {
		return false
	}
	return true
}
