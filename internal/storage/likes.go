package storage

import (
	"database/sql"
	"forum/internal/models"
)

func RatePost(userID string, postID int, action int) error {
	var currentStatus int
	err := models.DB.QueryRow("SELECT liked FROM likes WHERE userId = ? AND postId = ?", userID, postID).Scan(&currentStatus)

	if err == sql.ErrNoRows {
		_, err := models.DB.Exec("INSERT INTO likes (userId, postId, liked, createdAt) VALUES (?, ?, ?, datetime('now'))", userID, postID, action)
		return err
	} else if err != nil {
		return err
	}

	if currentStatus == action {
		_, err = models.DB.Exec("DELETE FROM likes WHERE userId = ? AND postId = ?", userID, postID)
	} else {
		_, err = models.DB.Exec("UPDATE likes SET liked = ? WHERE userId = ? AND postId = ?", action, userID, postID)
	}
	return err
}

func RateComment(userID string, commentID int, action int) error {
	var currentStatus int
	err := models.DB.QueryRow("SELECT liked FROM likes WHERE userId = ? AND commentId = ?", userID, commentID).Scan(&currentStatus)

	if err == sql.ErrNoRows {
		_, err := models.DB.Exec("INSERT INTO likes (userId, commentId, liked, createdAt) VALUES (?, ?, ?, datetime('now'))", userID, commentID, action)
		return err
	} else if err != nil {
		return err
	}

	if currentStatus == action {
		_, err = models.DB.Exec("DELETE FROM likes WHERE userId = ? AND commentId = ?", userID, commentID)
	} else {
		_, err = models.DB.Exec("UPDATE likes SET liked = ? WHERE userId = ? AND commentId = ?", action, userID, commentID)
	}
	return err
}
