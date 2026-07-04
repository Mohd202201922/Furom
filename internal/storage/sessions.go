package storage

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"forum/internal/models"
	"time"
)

func CreateSession(userID string) (string, error) {

	token := generateSessionToken()

	expiresAt := time.Now().Add(24 * time.Hour)

	models.DB.Exec("DELETE FROM sessions WHERE userId = ?", userID)

	_, err := models.DB.Exec("INSERT INTO sessions (uuid, userId, expiresAt) VALUES (?, ?, ?)",
		token, userID, expiresAt)

	return token, err
}

func GetUserBySession(token string) (*models.User, error) {
	var user models.User
	var expiresAt time.Time

	row := models.DB.QueryRow(`
        SELECT u.userId, u.userName, u.email, s.expiresAt 
        FROM sessions s
        JOIN users u ON s.userId = u.userId
        WHERE s.uuid = ?`, token)

	err := row.Scan(&user.UserID, &user.UserName, &user.Email, &expiresAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Session not found
		}
		return nil, err
	}

	if time.Now().After(expiresAt) {
		DeleteSession(token)
		return nil, nil
	}

	return &user, nil
}

func DeleteSession(token string) error {
	_, err := models.DB.Exec("DELETE FROM sessions WHERE uuid = ?", token)
	return err
}

func CleanExpiredSessions() {
	models.DB.Exec("DELETE FROM sessions WHERE expiresAt < ?", time.Now())
}

// ===========================================================
// Helper Functions
// ===========================================================

func generateSessionToken() string {
	b := make([]byte, 16) // 16 bytes = 32 hex characters
	rand.Read(b)
	return hex.EncodeToString(b)
}
