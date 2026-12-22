package db

import (
	"crypto/subtle"
	"fmt"
	"strings"

	"github.com/yincongcyincong/MuseBot/utils"
	"golang.org/x/crypto/bcrypt"
)

const DefaultAdminPassword = "admin"

func HasDefaultPassword(u *User) bool {
	ok, _ := VerifyPassword(DefaultAdminPassword, u.Password)
	return ok
}

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash password fail: %w", err)
	}
	return string(hash), nil
}

func VerifyPassword(password, hash string) (ok bool, isLegacy bool) {
	if isLegacyMD5Hash(hash) {
		legacy := utils.MD5(password)
		match := subtle.ConstantTimeCompare([]byte(legacy), []byte(hash)) == 1
		return match, match
	}

	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil, false
}

func isLegacyMD5Hash(hash string) bool {
	return len(hash) == 32 && !strings.HasPrefix(hash, "$2")
}
