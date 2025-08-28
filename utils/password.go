package utils

import (
	"golang.org/x/crypto/bcrypt"
)

// パスワードをハッシュ化する関数
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// ハッシュ化されたパスワードと平文のパスワードを比較する関数
func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}