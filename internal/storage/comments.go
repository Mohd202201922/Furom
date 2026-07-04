package storage

import (
	"fmt"
	"forum/internal/models"
	"log"
	"time"
)

func InsertComment(postID, userID, commentContent string) error {

	_, err := models.DB.Exec("INSERT INTO comments (postId, userId, commentContent, createdAt) VALUES (?, ?, ?, ?)",
		postID, userID, commentContent, time.Now())

	fmt.Println("Comment inserted successfully!")
	return err
}

func GetComments(postId string) ([]models.Comment, error) {
	rows, err := models.DB.Query(`
		SELECT 
		c.commentId, 
		c.postId, 
		c.userId, 
		u.userName, 
		c.commentContent, 
		c.createdAt,
		COALESCE(SUM(CASE WHEN l.liked = 1 THEN 1 ELSE 0 END), 0) as likes,
		COALESCE(SUM(CASE WHEN l.liked = -1 THEN 1 ELSE 0 END), 0) as dislikes
		FROM comments c
		JOIN users u ON u.userId = c.userId
		LEFT JOIN likes l ON l.commentId = c.commentId
		WHERE c.postId = ?
		GROUP BY c.commentId
		ORDER BY c.createdAt ASC;
    `, postId)
	if err != nil {
		log.Printf("Error querying comments: %v", err)
		return nil, err
	}
	defer rows.Close()

	commentsArray := []models.Comment{}
	for rows.Next() {
		var comment models.Comment
		err := rows.Scan(&comment.CommentID, &comment.PostID, &comment.UserID, &comment.UserName, &comment.CommentContent, &comment.CreatedAt, &comment.LikeCount, &comment.DislikeCount)
		if err != nil {
			log.Printf("Scan error in fetchcomments: %v", err)
			continue
		}
		comment.CreatedAt = convertTime(comment.CreatedAt)
		commentsArray = append(commentsArray, comment)
	}
	return commentsArray, rows.Err()
}
