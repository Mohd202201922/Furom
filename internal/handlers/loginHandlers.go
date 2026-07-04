package handlers

import (
	"fmt"
	"forum/internal/models"
	"forum/internal/storage"
	"forum/internal/util"
	"html/template"
	"net/http"
	"time"
)

func loginPageHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("ui/html/login.html")

	activeUser := util.GetUserFromCookie(w, r)
	if (activeUser.UserID) != "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}

	if err != nil {
		handleError(w, http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, "")

}

func loginHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		handleError(w, http.StatusMethodNotAllowed)
		return
	}

	email := r.FormValue("email")
	password := r.FormValue("password")
	hashedPass := util.HashPassword(password)

	var user models.User
	err := storage.BringUser(email, hashedPass, &user)

	if err != nil {
		tmpl, err := template.ParseFiles("ui/html/login.html")
		if err != nil {
			handleError(w, http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, "Invalid email or password!")
	} else {

		sessionToken, err := storage.CreateSession(user.UserID)
		if err != nil {
			handleError(w, http.StatusInternalServerError)
			return
		}

		util.GlobalSetCookie(w, sessionToken)
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}

}

func joinPageHandler(w http.ResponseWriter, r *http.Request) {

	activeUser := util.GetUserFromCookie(w, r)
	if (activeUser.UserID) != "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}

	tmpl, err := template.ParseFiles("ui/html/join.html")
	if err != nil {
		handleError(w, http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, "")
}

func joinHandler(w http.ResponseWriter, r *http.Request) {
	// handle post request
	if r.Method != http.MethodPost {
		handleError(w, http.StatusMethodNotAllowed)
		return
	}

	tmpl, err := template.ParseFiles("ui/html/join.html")
	if err != nil {
		handleError(w, http.StatusInternalServerError)
		return
	}

	userName := r.FormValue("username")
	email := r.FormValue("email")
	password := r.FormValue("password")
	confirmPassword := r.FormValue("confirmPassword")

	// check blank fields
	if userName == "" {
		tmpl.Execute(w, "Username cannot be blank")
	} else if email == "" {
		tmpl.Execute(w, "Email cannot be blank")
	} else if password == "" {
		tmpl.Execute(w, "Password cannot be blank")
	}

	// check the email first
	if !util.CheckEmail(email) {
		tmpl.Execute(w, "Please enter a correct email!")
	}

	// check the password
	if util.CheckPassword(password, confirmPassword) {

		userID := util.GenerateUUID(userName)
		hashedPass := util.HashPassword(password)
		err := storage.InsertUser(userID, userName, email, hashedPass)
		if err != nil {
			fmt.Println("error")
			tmpl.Execute(w, "This email has been used before!")
		} else {
			sessionToken, err := storage.CreateSession(userID)
			if err != nil {
				handleError(w, http.StatusInternalServerError)
				return
			}

			util.GlobalSetCookie(w, sessionToken)
			http.Redirect(w, r, "/", http.StatusSeeOther)
		}

	} else {
		if len(password) < 8 {
			tmpl.Execute(w, "Password must be at least 8 characters long!")
		} else {
			tmpl.Execute(w, "Mismatched Passwords!")
		}
	}
}

func logoutHandler(w http.ResponseWriter, r *http.Request) {

	cookie, err := r.Cookie("sessionCookie")
	if err == nil {
		storage.DeleteSession(cookie.Value)
	}

	http.SetCookie(w, &http.Cookie{
		Name:    "sessionCookie",
		Value:   "",
		Expires: time.Now().Add(-1 * time.Hour),
		Path:    "/",
	})

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
