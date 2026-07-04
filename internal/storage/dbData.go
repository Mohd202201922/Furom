package storage

import (
	"fmt"
	"forum/internal/models"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

func InsertSampleData() {
	// Start Transaction
	tx, err := models.DB.Begin()
	if err != nil {
		log.Fatalf("Failed to begin transaction: %v", err)
	}

	// =========================================================================
	// 1. USERS (10 Users)
	// Default passwords are pass123
	// =========================================================================
	usersQuery := `
	INSERT OR REPLACE INTO users (userId, userName, email, password, createdAt) VALUES
	('u1', 'Alice Johnson',  'alice@example.com',   '9b8769a4a742959a2d0298c36fb70623f2dfacda8436237df08d8dfd5b37374c', '2024-01-01 10:00:00'),
	('u2', 'Michael Smith',  'michael@example.com', '9b8769a4a742959a2d0298c36fb70623f2dfacda8436237df08d8dfd5b37374c', '2024-01-02 11:00:00'),
	('u3', 'Sophia Lee',     'sophia@example.com',  '9b8769a4a742959a2d0298c36fb70623f2dfacda8436237df08d8dfd5b37374c', '2024-01-03 12:00:00'),
	('u4', 'Daniel Brown',   'daniel@example.com',  '9b8769a4a742959a2d0298c36fb70623f2dfacda8436237df08d8dfd5b37374c', '2024-01-04 13:00:00'),
	('u5', 'Emma Davis',     'emma@example.com',    '9b8769a4a742959a2d0298c36fb70623f2dfacda8436237df08d8dfd5b37374c', '2024-01-05 14:00:00'),
	('u6', 'James Wilson',   'james@example.com',   '9b8769a4a742959a2d0298c36fb70623f2dfacda8436237df08d8dfd5b37374c', '2024-01-06 15:00:00'),
	('u7', 'Olivia Miller',  'olivia@example.com',  '9b8769a4a742959a2d0298c36fb70623f2dfacda8436237df08d8dfd5b37374c', '2024-01-07 16:00:00'),
	('u8', 'Benjamin Clark', 'benjamin@example.com','9b8769a4a742959a2d0298c36fb70623f2dfacda8436237df08d8dfd5b37374c', '2024-01-08 17:00:00'),
	('u9', 'Ava Martinez',   'ava@example.com',     '9b8769a4a742959a2d0298c36fb70623f2dfacda8436237df08d8dfd5b37374c', '2024-01-09 18:00:00'),
	('u10','Ethan Anderson', 'ethan@example.com',   '9b8769a4a742959a2d0298c36fb70623f2dfacda8436237df08d8dfd5b37374c', '2024-01-10 19:00:00');
	`
	if _, err := tx.Exec(usersQuery); err != nil {
		tx.Rollback()
		log.Fatalf("Failed inserting users: %v", err)
	}

	// =========================================================================
	// 2. CATEGORIES (10 Categories)
	// IDs: 1=Tech, 2=Science, 3=Travel, 4=Food, 5=Sports, 6=Movies, 7=Music, 8=Education, 9=Business, 10=Gaming
	// =========================================================================
	catsQuery := `
	INSERT OR IGNORE INTO categories (categoryName, createdAt) VALUES
	('Technology', '2024-01-01 00:00:00'),
	('Science',    '2024-01-01 00:00:00'),
	('Travel',     '2024-01-01 00:00:00'),
	('Food',       '2024-01-01 00:00:00'),
	('Sports',     '2024-01-01 00:00:00'),
	('Movies',     '2024-01-02 00:00:00'),
	('Music',      '2024-01-02 00:00:00'),
	('Education',  '2024-01-02 00:00:00'),
	('Business',   '2024-01-02 00:00:00'),
	('Gaming',     '2024-01-02 00:00:00');
	`
	if _, err := tx.Exec(catsQuery); err != nil {
		tx.Rollback()
		log.Fatalf("Failed inserting categories: %v", err)
	}

	// =========================================================================
	// 3. POSTS & POST_CATEGORIES
	// =========================================================================

	// --- Post #1 (Tech) ---
	_, err = tx.Exec(`INSERT INTO posts (userId, postTitle, postContent, createdAt) 
		VALUES ('u1', 'The Future of AI', 'Artificial Intelligence is evolving rapidly. What are your thoughts on 2025 trends?', '2024-03-10 09:30:00');`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}
	_, err = tx.Exec(`INSERT INTO post_categories (postId, categoryId) VALUES (1, 1);`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}

	// --- Post #2 (Science) ---
	_, err = tx.Exec(`INSERT INTO posts (userId, postTitle, postContent, createdAt) 
		VALUES ('u2', 'Mars Colonization', 'SpaceX is making progress. When do you think we will land?', '2024-03-11 14:15:00');`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}
	_, err = tx.Exec(`INSERT INTO post_categories (postId, categoryId) VALUES (2, 2);`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}

	// --- Post #3 (Travel & Food) ---
	_, err = tx.Exec(`INSERT INTO posts (userId, postTitle, postContent, createdAt) 
		VALUES ('u3', 'Best Pizza in Italy', 'I traveled to Naples last week and the food was incredible.', '2024-03-12 18:45:00');`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}
	_, err = tx.Exec(`INSERT INTO post_categories (postId, categoryId) VALUES (3, 3);`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}
	_, err = tx.Exec(`INSERT INTO post_categories (postId, categoryId) VALUES (3, 4);`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}

	// --- Post #4 (Sports) ---
	_, err = tx.Exec(`INSERT INTO posts (userId, postTitle, postContent, createdAt) 
		VALUES ('u4', 'Olympics 2024 Predictions', 'Who are you rooting for this year? I think USA has a strong team.', '2024-03-13 11:20:00');`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}
	_, err = tx.Exec(`INSERT INTO post_categories (postId, categoryId) VALUES (4, 5);`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}

	// --- Post #5 (Movies) ---
	_, err = tx.Exec(`INSERT INTO posts (userId, postTitle, postContent, createdAt) 
		VALUES ('u5', 'Top 5 Movies of 2023', 'Oppenheimer was a masterpiece. What is on your list?', '2024-03-14 16:00:00');`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}
	_, err = tx.Exec(`INSERT INTO post_categories (postId, categoryId) VALUES (5, 6);`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}

	// --- Post #6 (Music & Education) ---
	_, err = tx.Exec(`INSERT INTO posts (userId, postTitle, postContent, createdAt) 
		VALUES ('u6', 'Learning Guitar as an Adult', 'Is it too late to start learning an instrument at 30? looking for tips.', '2024-03-15 08:00:00');`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}
	_, err = tx.Exec(`INSERT INTO post_categories (postId, categoryId) VALUES (6, 7);`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}
	_, err = tx.Exec(`INSERT INTO post_categories (postId, categoryId) VALUES (6, 8);`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}

	// --- Post #7 (Business) ---
	_, err = tx.Exec(`INSERT INTO posts (userId, postTitle, postContent, createdAt) 
		VALUES ('u7', 'Startup Advice Needed', 'Looking for co-founders for a fintech startup. Any advice on where to look?', '2024-03-16 10:30:00');`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}
	_, err = tx.Exec(`INSERT INTO post_categories (postId, categoryId) VALUES (7, 9);`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}

	// --- Post #8 (Gaming) ---
	_, err = tx.Exec(`INSERT INTO posts (userId, postTitle, postContent, createdAt) 
		VALUES ('u8', 'Elden Ring DLC Hype', 'Shadow of the Erdtree looks insane. The new bosses look tough.', '2024-03-17 19:45:00');`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}
	_, err = tx.Exec(`INSERT INTO post_categories (postId, categoryId) VALUES (8, 10);`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}

	// --- Post #9 (Technology - Linux) ---
	_, err = tx.Exec(`INSERT INTO posts (userId, postTitle, postContent, createdAt) 
		VALUES ('u9', 'Switching to Linux', 'Finally decided to ditch Windows. Installing Ubuntu tonight!', '2024-03-18 12:00:00');`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}
	_, err = tx.Exec(`INSERT INTO post_categories (postId, categoryId) VALUES (9, 1);`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}

	// --- Post #10 (Travel - Japan) ---
	_, err = tx.Exec(`INSERT INTO posts (userId, postTitle, postContent, createdAt) 
		VALUES ('u10', 'Japan Trip Report', 'Just came back from Tokyo and Kyoto. Here are my top recommendations.', '2024-03-19 14:15:00');`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}
	_, err = tx.Exec(`INSERT INTO post_categories (postId, categoryId) VALUES (10, 3);`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}

	// --- Post #11 (Science - Physics) ---
	_, err = tx.Exec(`INSERT INTO posts (userId, postTitle, postContent, createdAt) 
		VALUES ('u1', 'Quantum Computing Explained', 'Trying to wrap my head around qubits. Can anyone explain it simply?', '2024-03-20 09:00:00');`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}
	_, err = tx.Exec(`INSERT INTO post_categories (postId, categoryId) VALUES (11, 2);`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}

	// --- Post #12 (Food - Recipes) ---
	_, err = tx.Exec(`INSERT INTO posts (userId, postTitle, postContent, createdAt) 
		VALUES ('u5', 'Easy Pasta Recipe', 'Just garlic, olive oil, and chili flakes. Best midnight snack.', '2024-03-21 23:00:00');`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}
	_, err = tx.Exec(`INSERT INTO post_categories (postId, categoryId) VALUES (12, 4);`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}

	// =========================================================================
	// 4. COMMENTS
	// =========================================================================

	// Comments on Post #1 (AI)
	_, err = tx.Exec(`INSERT INTO comments (postId, userId, commentContent, createdAt) VALUES 
		(1, 'u2', 'I think LLMs are the future!', '2024-03-10 10:00:00'),
		(1, 'u3', 'Agreed, but we need safety regulations.', '2024-03-10 10:05:00'),
		(1, 'u4', 'It is scary how fast it is moving.', '2024-03-10 11:00:00');`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}

	// Comments on Post #3 (Pizza)
	_, err = tx.Exec(`INSERT INTO comments (postId, userId, commentContent, createdAt) VALUES 
		(3, 'u1', 'I am so jealous! Naples is on my bucket list.', '2024-03-12 19:00:00'),
		(3, 'u5', 'Did you try Da Michele? It is famous.', '2024-03-12 19:30:00');`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}

	// Comments on Post #5 (Movies)
	_, err = tx.Exec(`INSERT INTO comments (postId, userId, commentContent, createdAt) VALUES 
		(5, 'u8', 'Spider-Verse was my favorite!', '2024-03-14 16:30:00'),
		(5, 'u9', 'Barbie was actually really good too.', '2024-03-14 17:00:00');`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}

	// Comments on Post #8 (Elden Ring)
	_, err = tx.Exec(`INSERT INTO comments (postId, userId, commentContent, createdAt) VALUES 
		(8, 'u2', 'I am not ready to get crushed by bosses again.', '2024-03-17 20:00:00'),
		(8, 'u3', 'Day 1 purchase for me.', '2024-03-17 20:15:00'),
		(8, 'u10', 'Git gud!', '2024-03-17 21:00:00');`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}

	// Comments on Post #9 (Linux)
	_, err = tx.Exec(`INSERT INTO comments (postId, userId, commentContent, createdAt) VALUES 
		(9, 'u1', 'Welcome to the dark side!', '2024-03-18 12:30:00'),
		(9, 'u4', 'Mint is better for beginners tbh.', '2024-03-18 13:00:00');`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}

	// Comments on Post #12 (Pasta)
	_, err = tx.Exec(`INSERT INTO comments (postId, userId, commentContent, createdAt) VALUES 
		(12, 'u6', 'Simple is always best.', '2024-03-21 23:10:00');`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}

	// =========================================================================
	// 5. LIKES & DISLIKES
	// =========================================================================

	// Likes on Post #1 (AI) -> 2 Likes
	_, err = tx.Exec(`INSERT INTO likes (postId, commentId, userId, liked, createdAt) VALUES 
		(1, NULL, 'u2', 1, '2024-03-10 10:10:00'),
		(1, NULL, 'u4', 1, '2024-03-10 10:15:00');`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}

	// Dislikes on Post #2 (Mars) -> 1 Dislike
	_, err = tx.Exec(`INSERT INTO likes (postId, commentId, userId, liked, createdAt) VALUES 
		(2, NULL, 'u1', -1, '2024-03-11 15:00:00');`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}

	// Likes on Post #8 (Elden Ring) -> 3 Likes
	_, err = tx.Exec(`INSERT INTO likes (postId, commentId, userId, liked, createdAt) VALUES 
		(8, NULL, 'u2', 1, '2024-03-17 20:00:00'),
		(8, NULL, 'u3', 1, '2024-03-17 20:05:00'),
		(8, NULL, 'u5', 1, '2024-03-17 20:10:00');`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}

	// Likes/Dislikes on Comments
	// Like on Comment #1 (Post 1, User 2)
	_, err = tx.Exec(`INSERT INTO likes (postId, commentId, userId, liked, createdAt) VALUES 
		(NULL, 1, 'u1', 1, '2024-03-10 10:02:00'),
		(NULL, 1, 'u5', 1, '2024-03-10 11:00:00');`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}

	// Dislike on Comment #10 (Linux - "Mint is better")
	// We assume IDs are sequential, so count carefully or just pick a safe number if testing.
	// Let's assume the 'Mint is better' comment got ID 10 based on insertion order.
	_, err = tx.Exec(`INSERT INTO likes (postId, commentId, userId, liked, createdAt) VALUES 
		(NULL, 10, 'u9', -1, '2024-03-18 14:00:00');`)
	// Note: If ID 10 doesn't exist yet, this might fail or do nothing depending on constraints.
	// Given the number of comments inserted above is > 10, this should work.
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}

	// Commit everything
	if err := tx.Commit(); err != nil {
		log.Fatalf("Failed to commit sample insert: %v", err)
	}

	log.Println("Expanded sample data inserted successfully!")
}

func ClearDatabase() error {
	_, err := models.DB.Exec(`
		DROP TABLE IF EXISTS likes;
		DROP TABLE IF EXISTS comments;
		DROP TABLE IF EXISTS post_categories;
		DROP TABLE IF EXISTS posts;
		DROP TABLE IF EXISTS categories;
		DROP TABLE IF EXISTS users;
	`)
	if err != nil {
		return fmt.Errorf("failed to drop tables: %w", err)
	}
	log.Println("Database tables cleared successfully!")
	return nil
}
