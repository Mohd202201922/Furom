package storage

import (
	"forum/internal/models"
	"log"
)

func GetAllPosts() ([]models.Post, error) {
	rows, err := models.DB.Query(`
    SELECT 
		p.postId, 
		p.postTitle,
		u.userId, 
		u.userName, 
		p.createdAt
    FROM posts p
    JOIN users u ON p.userId = u.userId                 
    ORDER BY p.createdAt DESC;
`)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var cv models.Post
		err := rows.Scan(&cv.PostID, &cv.PostTitle, &cv.UserID, &cv.UserName, &cv.CreatedAt)
		cv.CreatedAt = convertTime(cv.CreatedAt)
		if err != nil {
			log.Println("Scan error:", err)
			continue
		}

		var replyCount int
		err = models.DB.QueryRow("SELECT COUNT(postId) FROM comments WHERE postId = ? ", cv.PostID).Scan(&replyCount)
		if err != nil {
			log.Printf("Error counting comments for post %d: %v", cv.PostID, err)
			cv.Replies = 0
		} else {
			cv.Replies = replyCount
		}

		posts = append(posts, cv)
	}

	return posts, rows.Err()
}

func GetCreatedPosts(userId string) ([]models.Post, error) {
	rows, err := models.DB.Query(`
    SELECT 
		p.postId, 
		p.postTitle,
		u.userId, 
		u.userName, 
		p.createdAt
    FROM posts p
    JOIN users u ON p.userId = u.userId
    WHERE p.userId = ?                   
    ORDER BY p.createdAt DESC;
`, userId)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var cv models.Post
		err := rows.Scan(&cv.PostID, &cv.PostTitle, &cv.UserID, &cv.UserName, &cv.CreatedAt)
		cv.CreatedAt = convertTime(cv.CreatedAt)
		if err != nil {
			log.Println("Scan error:", err)
			continue
		}

		var replyCount int
		err = models.DB.QueryRow("SELECT COUNT(postId) FROM comments WHERE postId = ? ", cv.PostID).Scan(&replyCount)
		if err != nil {
			log.Printf("Error counting comments for post %d: %v", cv.PostID, err)
			cv.Replies = 0
		} else {
			cv.Replies = replyCount
		}

		posts = append(posts, cv)
	}

	return posts, rows.Err()
}

func GetLikedPosts(userId string) ([]models.Post, error) {
	rows, err := models.DB.Query(`
    SELECT 
		p.postId, 
		p.postTitle,
		u.userId, 
		u.userName, 
		p.createdAt
    FROM posts p
    JOIN likes l ON p.postId = l.postId
    JOIN users u ON p.userId = u.userId
    WHERE l.userId = ?         
    AND l.liked = 1                  
    ORDER BY l.createdAt DESC;
`, userId)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var cv models.Post
		err := rows.Scan(&cv.PostID, &cv.PostTitle, &cv.UserID, &cv.UserName, &cv.CreatedAt)
		cv.CreatedAt = convertTime(cv.CreatedAt)
		if err != nil {
			log.Println("Scan error:", err)
			continue
		}

		var replyCount int
		err = models.DB.QueryRow("SELECT COUNT(postId) FROM comments WHERE postId = ? ", cv.PostID).Scan(&replyCount)
		if err != nil {
			log.Printf("Error counting comments for post %d: %v", cv.PostID, err)
			cv.Replies = 0
		} else {
			cv.Replies = replyCount
		}

		posts = append(posts, cv)
	}
	return posts, rows.Err()
}

func GetPostContent(postId string) (models.Post, error) {
	row := models.DB.QueryRow(`
		SELECT 
		p.postId, p.postTitle, u.userName, p.postContent, p.createdAt
		FROM posts p
		JOIN users u ON u.userId = p.userId
		WHERE p.postId =?;
		`, postId)

	var post models.Post
	err := row.Scan(&post.PostID, &post.PostTitle, &post.UserName, &post.PostContent, &post.CreatedAt)
	if err != nil {
		log.Printf("%v", err)
		return post, err
	}
	post.CreatedAt = convertTime(post.CreatedAt)

	err = models.DB.QueryRow(`
        SELECT 
            COALESCE(SUM(CASE WHEN liked = 1 THEN 1 ELSE 0 END), 0) as likes,
            COALESCE(SUM(CASE WHEN liked = -1 THEN 1 ELSE 0 END), 0) as dislikes
        FROM likes 
        WHERE postId = ?`, postId).Scan(&post.LikeCount, &post.DislikeCount)

	if err != nil {
		post.LikeCount = 0
		post.DislikeCount = 0
	}

	post.Categories, err = getPostCategories(post.PostID)
	if err != nil {
		log.Printf("Error fetching categories for post %s: %v", postId, err)
	}

	return post, nil
}

func InsertPost(userID, postTitle, postContent string, categoryIDs []string) error {

	tx, err := models.DB.Begin()
	if err != nil {
		return err
	}

	res, err := tx.Exec(`INSERT INTO posts (userId, postTitle, postContent, createdAt) VALUES (?, ?, ?, datetime('now'))`, userID, postTitle, postContent)
	if err != nil {
		tx.Rollback()
		return err
	}

	postID, err := res.LastInsertId()
	if err != nil {
		tx.Rollback()
		return err
	}

	stmt, err := tx.Prepare(`INSERT INTO post_categories (postId, categoryId) VALUES (?, ?)`)
	if err != nil {
		tx.Rollback()
		return err
	}
	defer stmt.Close()

	for _, catID := range categoryIDs {
		_, err = stmt.Exec(postID, catID)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}
