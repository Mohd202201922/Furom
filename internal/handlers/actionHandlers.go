package handlers

import (
	"forum/internal/models"
	"forum/internal/storage"
	"forum/internal/util"
	"html/template"
	"log"
	"net/http"
	"strconv"
)

func rateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		handleError(w, http.StatusMethodNotAllowed)
		return
	}

	activeUser := util.GetUserFromCookie(w, r)
	if activeUser.UserID == "" {
		http.Redirect(w, r, "/loginPage", http.StatusSeeOther)
		return
	}

	itemType := r.FormValue("type") // "post" or "comment"
	idStr := r.FormValue("id")
	actionStr := r.FormValue("action") // "1" for Like, "-1" for Dislike

	id, _ := strconv.Atoi(idStr)
	action, _ := strconv.Atoi(actionStr)

	var err error
	if itemType == "post" {
		err = storage.RatePost(activeUser.UserID, id, action)
	} else if itemType == "comment" {
		err = storage.RateComment(activeUser.UserID, id, action)
	}

	if err != nil {
		log.Printf("Rate error: %v", err)
		handleError(w, http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, r.Header.Get("Referer"), http.StatusSeeOther)
}

func createPostHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		handleError(w, http.StatusMethodNotAllowed)
		return
	}

	var data models.MainPageData

	cats, err := storage.GetAllCategories()
	if err != nil {
		handleError(w, http.StatusInternalServerError)
		return
	}

	activeUser := util.GetUserFromCookie(w, r)
	if activeUser.UserID == "" {
		http.Redirect(w, r, "/loginPage", http.StatusSeeOther)
		return
	}

	title := r.FormValue("Title")
	content := r.FormValue("PostText")
	categories := r.Form["categories"]

	if title == "" {
		data = models.MainPageData{
			BasePageData: models.BasePageData{
				Title:        "Create New Post",
				User:         activeUser,
				ErrorMessage: "Title cannot be blank!",
			},
			Categories: cats,
		}

		tmpl, err := template.ParseFiles("ui/html/newPost.html")
		if err != nil {
			handleError(w, http.StatusInternalServerError)
			return
		}

		tmpl.Execute(w, data)
		return
	} else if len(title) > 50 {
		data = models.MainPageData{
			BasePageData: models.BasePageData{
				Title:        "Create New Post",
				User:         activeUser,
				ErrorMessage: "Title cannot be more than 50 characters!",
			},
			Categories: cats,
		}
		tmpl, err := template.ParseFiles("ui/html/newPost.html")
		if err != nil {
			handleError(w, http.StatusInternalServerError)
			return
		}

		tmpl.Execute(w, data)
		return
	}

	if content == "" {
		data = models.MainPageData{
			BasePageData: models.BasePageData{
				Title:        "Create New Post",
				User:         activeUser,
				ErrorMessage: "Post Body cannot be blank!",
			},
			Categories: cats,
		}
		tmpl, err := template.ParseFiles("ui/html/newPost.html")
		if err != nil {
			handleError(w, http.StatusInternalServerError)
			return
		}

		tmpl.Execute(w, data)
		return
	} else if len(content) >= 500 {
		data = models.MainPageData{
			BasePageData: models.BasePageData{
				Title:        "Create New Post",
				User:         activeUser,
				ErrorMessage: "Body cannot be more than 500 characters!",
			},
			Categories: cats,
		}
		tmpl, err := template.ParseFiles("ui/html/newPost.html")
		if err != nil {
			handleError(w, http.StatusInternalServerError)
			return
		}

		tmpl.Execute(w, data)
		return
	}

	if len(categories) == 0 {

		// Refresh the page
		// Needs all the data again
		data = models.MainPageData{
			BasePageData: models.BasePageData{
				Title:        "Create New Post",
				User:         activeUser,
				ErrorMessage: "Please Select at least one category!",
			},
			Categories: cats,
		}

		tmpl, err := template.ParseFiles("ui/html/newPost.html")
		if err != nil {
			handleError(w, http.StatusInternalServerError)
			return
		}

		tmpl.Execute(w, data)
		return
	}

	err = storage.InsertPost(activeUser.UserID, title, content, categories)
	if err != nil {
		log.Printf("Error creating post: %v", err)
		handleError(w, http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/createdPosts", http.StatusSeeOther)
}
