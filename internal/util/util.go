package util

import (
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"forum/internal/models"
	"forum/internal/storage"
	"log"
	"net/http"
	"net/mail"
	"time"
)

// ====================
// ID Generators
// ====================

func GenerateUUID(username string) string {
	ts := time.Now().Format(time.RFC3339Nano)
	sum := sha1.Sum([]byte(username + "|" + ts))

	// take first 16 bytes
	b := make([]byte, 16)
	copy(b, sum[:16])

	hexstr := hex.EncodeToString(b)

	// Format as 8-4-4-4-12
	return fmt.Sprintf("%s-%s-%s-%s-%s",
		hexstr[0:8], hexstr[8:12], hexstr[12:16], hexstr[16:20], hexstr[20:32])
}

// ====================
// Global Cookie Setter
// ====================

func GlobalSetCookie(w http.ResponseWriter, uuid string) {
	cookie := http.Cookie{
		Name:     "sessionCookie",
		Value:    uuid,
		Path:     "/",
		Expires:  time.Now().Add(24 * time.Hour),
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	}

	http.SetCookie(w, &cookie)
}

func GlobalGetCookie(w http.ResponseWriter, r *http.Request) *http.Cookie {
	cookie, err := r.Cookie("sessionCookie")

	if err != nil {
		if err == http.ErrNoCookie {
			return &http.Cookie{Name: "none"}
		} else {
			fmt.Fprintf(w, "Error getting cookie: %v\n", err)
		}
	}

	return cookie
}

func GetUserFromCookie(w http.ResponseWriter, r *http.Request) models.User {

	cookie := GlobalGetCookie(w, r)
	userPtr, err := storage.GetUserBySession(cookie.Value)
	if err != nil {
		log.Printf("Session error: %v", err)
		return models.User{}
	}

	if userPtr == nil {
		return models.User{}
	}

	return *userPtr
}

// ====================
// Login Pages
// ====================

func CheckEmail(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil
}

func CheckPassword(pass string, passC string) bool {

	if len(pass) < 8 || pass != passC {
		return false
	}

	return true
}

// ====================
// Encryption
// ====================

func HashPassword(password string) string {

	hash := sha256.Sum256([]byte(password))
	hashHex := hex.EncodeToString(hash[:])

	return hashHex
}
