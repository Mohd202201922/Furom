package handlers

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
)

func handleError(w http.ResponseWriter, status int) {
	tmpl, err := template.ParseFiles("ui/html/error.html")
	if err != nil {
		http.Error(w, http.StatusText(status), status)
		return
	}

	w.WriteHeader(status)
	if err := tmpl.Execute(w, errorMessage(status)); err != nil {
		log.Printf("template execution error for status %d: %v", status, err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
	}
}

func errorMessage(status int) struct {
	Title string
	Text  string
} {
	var Text string
	var Title string
	switch status {
	case 400:
		Text = "The request could not be understood by the server, please try again."
		Title = "400 Bad Request"
	case 405:
		Text = "The request could not be understood by the server, please try again"
		Title = "405 Method Not Allowed"
	case 404:
		Text = "The request could not be found by the server, please try again"
		Title = "404 Not Found"
	case 500:
		Text = "Oops! Something went wrong on our end. Please try again later."
		Title = "500 Internal Server Error"
	default:
		Text = fmt.Sprintf("Unexpected status code: %d", status)
		Title = "Unknown Error"
	}
	return struct {
		Title string
		Text  string
	}{Title, Text}
}
