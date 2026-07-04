package handlers

import (
	"forum/internal/models"
	"forum/internal/storage"
	"forum/internal/util"
	"html/template"
	"log"
	"net/http"
)

func mainPageHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		handleError(w, http.StatusNotFound)
		return
	}

	cats, err := storage.GetAllCategories()
	if err != nil {
		log.Printf("Error fetching categories: %v", err)
		handleError(w, http.StatusInternalServerError)
		return
	}

	catID := r.URL.Query().Get("category_id")
	var posts []models.Post

	switch {
	case catID != "":
		posts, err = storage.GetPostsByCat(catID)

	default:
		// Default: Show All Posts
		posts, err = storage.GetAllPosts()
	}

	activeUser := util.GetUserFromCookie(w, r)
	data := models.MainPageData{
		BasePageData: models.BasePageData{
			Title: "Home",
			User:  activeUser,
		},
		Posts:      posts,
		Categories: cats,
	}

	tmpl, err := template.ParseFiles("ui/html/mainPage.html")
	if err != nil {
		log.Printf("Error parsing mainPage.html: %v", err)
		handleError(w, http.StatusInternalServerError)
		return
	}

	if err := tmpl.Execute(w, data); err != nil {
		log.Printf("Error executing mainPage.html template: %v", err)
		handleError(w, http.StatusInternalServerError)
	}
}

func categoryHandler(w http.ResponseWriter, r *http.Request) {
	// Get ID from URL query string
	id := r.URL.Query().Get("id")
	if id == "" {
		handleError(w, http.StatusNotFound)
		return
	}

	cats, err := storage.GetCategoryPosts(id)
	if err != nil {
		log.Printf("Error fetching category posts: %v", err)
		handleError(w, http.StatusInternalServerError)
		return
	}

	categoryName, err := storage.GetCategoryNameByID(id)
	if err != nil {
		log.Printf("Error fetching category name for ID %s: %v", id, err)
		handleError(w, http.StatusInternalServerError)
		return
	}

	activeUser := util.GetUserFromCookie(w, r)
	data := models.CategoryPageData{
		BasePageData: models.BasePageData{
			Title: categoryName,
			User:  activeUser,
		},
		CategoryName: categoryName,
		Posts:        cats,
	}

	tmpl, err := template.ParseFiles("ui/html/category.html")
	if err != nil {
		log.Printf("Error parsing category.html: %v", err)
		handleError(w, http.StatusInternalServerError)
		return
	}
	if err := tmpl.Execute(w, data); err != nil {
		log.Printf("Error executing category.html: %v", err)
		handleError(w, http.StatusInternalServerError)
	}
}

func postPageHandler(w http.ResponseWriter, r *http.Request) {

	var id string

	if r.Method == "POST" {
		id = r.FormValue("id")
		commentContent := r.FormValue("commentContent")

		activeUser := util.GetUserFromCookie(w, r)
		if activeUser.UserID == "" {
			http.Redirect(w, r, "/loginPage", http.StatusSeeOther)
			return
		}

		if commentContent != "" {

			err := storage.InsertComment(id, activeUser.UserID, commentContent)
			if err != nil {
				log.Printf("Error inserting comment: %v", err)
				handleError(w, http.StatusInternalServerError)
				return
			}
		}

		http.Redirect(w, r, "/post?id="+id, http.StatusSeeOther)
		return

	} else {
		id = r.URL.Query().Get("id")
	}

	if id == "" {
		handleError(w, http.StatusNotFound)
		return
	}

	post, err := storage.GetPostContent(id)
	if err != nil {
		log.Printf("Error fetching post content: %v", err)
		handleError(w, http.StatusInternalServerError)
		return
	}

	comments, err := storage.GetComments(id)
	if err != nil {
		log.Printf("Error fetching comments: %v", err)
		handleError(w, http.StatusInternalServerError)
		return
	}

	activeUser := util.GetUserFromCookie(w, r)
	data := models.PostPageData{
		BasePageData: models.BasePageData{
			Title: post.PostTitle,
			User:  activeUser,
		},
		Post:     post,
		Comments: comments,
	}

	tmpl, err := template.ParseFiles("ui/html/post.html")
	if err != nil {
		log.Printf("Error parsing post.html: %v", err)
		handleError(w, http.StatusInternalServerError)
		return
	}

	if err := tmpl.Execute(w, data); err != nil {
		log.Printf("Error executing post.html: %v", err)
		handleError(w, http.StatusInternalServerError)
	}
}

func createdPostsPageHandler(w http.ResponseWriter, r *http.Request) {
	activeUser := util.GetUserFromCookie(w, r)
	// If no user is logged in, redirect or show error
	if activeUser.UserID == "" {
		http.Redirect(w, r, "/loginPage", http.StatusSeeOther)
		return
	}

	posts, err := storage.GetCreatedPosts(activeUser.UserID)
	if err != nil {
		log.Printf("Error fetching created posts: %v", err)
		handleError(w, http.StatusInternalServerError)
		return
	}

	data := models.UserPostsPageData{
		BasePageData: models.BasePageData{
			Title: "Created Posts",
			User:  activeUser,
		},
		Posts: posts,
	}

	tmpl, err := template.ParseFiles("ui/html/createdPosts.html")
	if err != nil {
		log.Printf("Error parsing createdPosts.html: %v", err)
		handleError(w, http.StatusInternalServerError)
		return
	}
	if err := tmpl.Execute(w, data); err != nil {
		log.Printf("Error executing createdPosts.html: %v", err)
		handleError(w, http.StatusInternalServerError)
	}
}

func likedPostsPageHandler(w http.ResponseWriter, r *http.Request) {
	activeUser := util.GetUserFromCookie(w, r)
	if activeUser.UserID == "" {
		http.Redirect(w, r, "/loginPage", http.StatusSeeOther)
		return
	}

	posts, err := storage.GetLikedPosts(activeUser.UserID)
	if err != nil {
		log.Printf("Error fetching liked posts: %v", err)
		handleError(w, http.StatusInternalServerError)
		return
	}

	data := models.UserPostsPageData{
		BasePageData: models.BasePageData{
			Title: "Liked Posts",
			User:  activeUser,
		},
		Posts: posts,
	}

	tmpl, err := template.ParseFiles("ui/html/likedPosts.html")
	if err != nil {
		log.Printf("Error parsing likedPosts.html: %v", err)
		handleError(w, http.StatusInternalServerError)
		return
	}
	if err := tmpl.Execute(w, data); err != nil {
		log.Printf("Error executing likedPosts.html: %v", err)
		handleError(w, http.StatusInternalServerError)
	}
}

func newPostHandler(w http.ResponseWriter, r *http.Request) {
	activeUser := util.GetUserFromCookie(w, r)
	if activeUser.UserID == "" {
		http.Redirect(w, r, "/loginPage", http.StatusSeeOther)
		return
	}

	cats, err := storage.GetAllCategories()
	if err != nil {
		log.Printf("Error fetching categories: %v", err)
		handleError(w, http.StatusInternalServerError)
		return
	}

	data := models.MainPageData{
		BasePageData: models.BasePageData{
			Title: "Create New Post",
			User:  activeUser,
		},
		Categories: cats,
	}

	tmpl, err := template.ParseFiles("ui/html/newPost.html")
	if err != nil {
		log.Printf("Error parsing newPost.html: %v", err)
		handleError(w, http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, data)
}
