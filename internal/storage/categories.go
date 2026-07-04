package storage

import (
	"fmt"
	"forum/internal/models"
	"log"
	"time"
)

func InsertCategory(CategoryName string) {
	insertCategory, err := models.DB.Prepare("INSERT INTO categories ( categoryName, createdAt ) values (?, ?)")
	if err != nil {
		return
	}

	_, err = insertCategory.Exec(CategoryName, time.Now())
	if err != nil {
		return
	}
	fmt.Println("New Category inserted successfully!")
}

func GetAllCategories() ([]models.Category, error) {
	rows, err := models.DB.Query("SELECT categoryId, categoryName, createdAt FROM categories")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cats []models.Category
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.CategoryID, &c.CategoryName, &c.CreatedAt); err != nil {
			return nil, err
		}
		c.CreatedAt = convertTime(c.CreatedAt)

		cats = append(cats, c)
	}
	return cats, rows.Err()
}

func GetPostsByCat(catId string) ([]models.Post, error) {
	rows, err := models.DB.Query(`
	SELECT 
	p.postId AS postId,
	p.postTitle AS postTitle,
	u.userId AS userId,
	u.userName AS userName,
	p.createdAt AS createdAt
	FROM posts p
	JOIN users u ON u.userId = p.userId
	JOIN post_categories pc ON pc.postId = p.postId 
	WHERE pc.categoryId=? 
	ORDER BY p.createdAt DESC;`, catId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var catPosts []models.Post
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

		// like counts
		// models.DB.QueryRow(`SELECT COALESCE(SUM(liked), 0) FROM likes WHERE postId = ?`, cv.PostID).Scan(&cv.LikeCount)

		catPosts = append(catPosts, cv)
	}

	return catPosts, err
}

func GetCategoryPosts(catId string) ([]models.CategoryPosts, error) {
	rows, err := models.DB.Query(`
	SELECT 
	p.postId AS postId,
	p.postTitle AS postTitle,
	u.userId AS userId,
	u.userName AS userName,
	p.createdAt AS createdAt
	FROM posts p
	JOIN users u ON u.userId = p.userId
	JOIN post_categories pc ON pc.postId = p.postId 
	WHERE pc.categoryId=? 
	ORDER BY p.createdAt DESC;`, catId)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var catPosts []models.CategoryPosts
	for rows.Next() {
		var cv models.CategoryPosts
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

		// like counts
		// models.DB.QueryRow(`SELECT COALESCE(SUM(liked), 0) FROM likes WHERE postId = ?`, cv.PostID).Scan(&cv.LikeCount)

		catPosts = append(catPosts, cv)
	}
	return catPosts, rows.Err()
}

func GetCategoryNameByID(categoryID string) (string, error) {
	var name string
	err := models.DB.QueryRow("SELECT categoryName FROM categories WHERE categoryId = ?", categoryID).Scan(&name)
	if err != nil {
		return "", err
	}
	return name, nil
}

// ===========================================================
// Helper Functions
// ===========================================================

// Helper function to get categories for a specific post
func getPostCategories(postID int) ([]models.Category, error) {
	rows, err := models.DB.Query(`
		SELECT c.categoryId, c.categoryName 
		FROM categories c
		JOIN post_categories pc ON c.categoryId = pc.categoryId
		WHERE pc.postId = ?`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cats []models.Category
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.CategoryID, &c.CategoryName); err != nil {
			continue
		}
		cats = append(cats, c)
	}
	return cats, nil
}
