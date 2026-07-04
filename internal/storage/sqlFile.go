package storage

import (
	"database/sql"
	"forum/internal/models"
	"log"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// ===========================================================
// Init for database
// ===========================================================

func InitDB() {
	var err error
	// Open the connection
	models.DB, err = sql.Open("sqlite3", "./database.db?_foreign_keys=on&parseTime=true")
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}

	// Verify the connection is actually alive
	if err = models.DB.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	log.Println("Database connection established successfully.")
}

func CreateTables() {
	var err error

	// Users table
	_, err = models.DB.Exec(`CREATE TABLE IF NOT EXISTS users (
		userId TEXT PRIMARY KEY ,
		userName TEXT NOT NULL ,
		email TEXT NOT NULL UNIQUE,
		password TEXT NOT NULL,
		createdAt DATETIME
		)`)
	if err != nil {
		log.Fatalf("Failed to create users table: %v", err)
	}

	// Categories table
	_, err = models.DB.Exec(`CREATE TABLE IF NOT EXISTS categories (
		categoryId INTEGER PRIMARY KEY AUTOINCREMENT,
		categoryName TEXT NOT NULL UNIQUE,
		createdAt DATETIME
	)`)
	if err != nil {
		log.Fatalf("Failed to create categories table: %v", err)
	}

	// Posts table
	_, err = models.DB.Exec(`CREATE TABLE IF NOT EXISTS posts (
		postId INTEGER PRIMARY KEY AUTOINCREMENT,
		userId TEXT,
		postTitle TEXT NOT NULL,
		postContent TEXT,
		createdAt DATETIME ,
		FOREIGN KEY (userId) REFERENCES users(userId) ON DELETE CASCADE)`)
	if err != nil {
		log.Fatalf("Failed to create posts table: %v", err)
	}

	// Comments table
	_, err = models.DB.Exec(`CREATE TABLE IF NOT EXISTS comments (
		commentId INTEGER PRIMARY KEY AUTOINCREMENT,
		postId INTEGER NOT NULL,
		userId TEXT NOT NULL,
		commentContent TEXT NOT NULL,
		createdAt DATETIME ,
		FOREIGN KEY (postId) REFERENCES posts(postId) ON DELETE CASCADE,
		FOREIGN KEY (userId) REFERENCES users(userId) ON DELETE CASCADE)`)
	if err != nil {
		log.Fatalf("Failed to create comments table: %v", err)
	}

	// Likes table (supports liking both posts and comments)
	_, err = models.DB.Exec(`CREATE TABLE IF NOT EXISTS likes (
    likeId INTEGER PRIMARY KEY AUTOINCREMENT,
    postId INTEGER NULL,
    commentId INTEGER NULL,
    userId TEXT NOT NULL,
    liked INTEGER NOT NULL,  
    createdAt DATETIME,
    FOREIGN KEY (postId) REFERENCES posts(postId) ON DELETE CASCADE,
    FOREIGN KEY (commentId) REFERENCES comments(commentId) ON DELETE CASCADE, 
    FOREIGN KEY (userId) REFERENCES users(userId) ON DELETE CASCADE,
    CHECK ( (postId IS NOT NULL AND commentId IS NULL) OR (postId IS NULL AND commentId IS NOT NULL) ),
		UNIQUE(postId, commentId, userId)
	);`)

	if err != nil {
		log.Fatalf("Failed to create likes table: %v", err)
	}

	_, err = models.DB.Exec(`CREATE TABLE IF NOT EXISTS post_categories (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    postId INTEGER,
    categoryId INTEGER,
    FOREIGN KEY (postId) REFERENCES posts(postId) ON DELETE CASCADE,
    FOREIGN KEY (categoryId) REFERENCES categories(categoryId) ON DELETE CASCADE
)`)
	if err != nil {
		log.Fatalf("Failed to create post_categories table: %v", err)
	}

	// We store a UUID (session token), the User it belongs to, and when it expires.
	_, err = models.DB.Exec(`CREATE TABLE IF NOT EXISTS sessions (
			uuid TEXT PRIMARY KEY,
			userId TEXT NOT NULL,
			expiresAt DATETIME NOT NULL,
			FOREIGN KEY (userId) REFERENCES users(userId) ON DELETE CASCADE
	)`)
	if err != nil {
		log.Fatalf("Failed to create sessions table: %v", err)
	}

}

// ===========================================================
// Helper Functions
// ===========================================================

func convertTime(CreatedAt string) string {
	strCreatedAt, _ := time.Parse(time.RFC3339, CreatedAt)

	now := time.Now()
	if strCreatedAt.Year() == now.Year() && strCreatedAt.YearDay() == now.YearDay() {
		return strCreatedAt.Format("3:04 PM")
	}

	return strCreatedAt.Format("2006-01-02 3:04 PM")
}
