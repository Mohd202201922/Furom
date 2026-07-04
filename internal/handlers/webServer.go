package handlers

import (
	"fmt"
	"forum/internal/storage"
	"log"
	"net/http"
	"time"
)

func InitServer() {

	go func() {
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			storage.CleanExpiredSessions()
			log.Println("Cleaned expired sessions")
		}
	}()

	// Initialize Database
	storage.InitDB()
	storage.ClearDatabase() // Only use if you want to wipe the DB
	storage.CreateTables()
	storage.InsertSampleData()

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("ui/static"))))

	// Page Handlers
	http.HandleFunc("/", mainPageHandler)
	http.HandleFunc("/category", categoryHandler)
	http.HandleFunc("/post", postPageHandler)
	http.HandleFunc("/createdPosts", createdPostsPageHandler)
	http.HandleFunc("/likedPosts", likedPostsPageHandler)
	http.HandleFunc("/newPost", newPostHandler)

	// Login/Signup Page Handlers
	http.HandleFunc("/loginPage", loginPageHandler)
	http.HandleFunc("/login", loginHandler)
	http.HandleFunc("/joinPage", joinPageHandler)
	http.HandleFunc("/join", joinHandler)
	http.HandleFunc("/logout", logoutHandler)

	// Action Handlers
	http.HandleFunc("/rate", rateHandler)
	http.HandleFunc("/createPost", createPostHandler)

	fmt.Println("Server Started on http://localhost:8080/")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
