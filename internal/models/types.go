package models

import (
	"database/sql"
	"time"
)

var DB *sql.DB
var CurrentUser User

type BasePageData struct {
	Title        string
	User         User
	ErrorMessage string
}

type MainPageData struct {
	BasePageData
	Posts      []Post
	Categories []Category
}

type CategoryPageData struct {
	BasePageData
	CategoryName string
	Posts        []CategoryPosts
}

type PostPageData struct {
	BasePageData
	Post         Post
	CategoryID   int
	CategoryName string
	Comments     []Comment
}

type UserPostsPageData struct {
	BasePageData
	Posts   []Post
	Replies int
}

type CategoryPosts struct {
	PostID       int
	PostTitle    string
	UserID       string
	UserName     string
	Replies      int
	LikeCount    int
	DislikeCount int
	CreatedAt    string
}

type User struct {
	UserID    string
	UserName  string
	Email     string
	Password  string // should be hashed
	CreatedAt string
}

type Category struct {
	CategoryID   int
	CategoryName string
	CreatedAt    string
}

type Post struct {
	PostID       int
	Categories   []Category
	UserID       string
	UserName     string
	PostTitle    string
	PostContent  string
	Replies      int
	LikeCount    int
	DislikeCount int
	CreatedAt    string
}

type Comment struct {
	CommentID      int
	PostID         int
	UserID         string
	CommentContent string
	CreatedAt      string
	UserName       string
	LikeCount      int
	DislikeCount   int
}

type Like struct {
	LikeID    int
	PostID    *int // nil = comment like
	CommentID *int // nil = post like
	UserID    string
	Liked     int
	CreatedAt time.Time
}

type Session struct {
	SessionID string
	UserID    string
	ExpiresAt time.Time
}
