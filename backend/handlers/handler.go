package handlers

import (
	asciiart "ascii-art-web/backend/ascii-art"
	"html/template"
	"net/http"
	"strings"
)

/*
function for initalizing the homepage
*/

func HandleIndex(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if path != "/" {
		http.Error(w, "Invalid pattern", http.StatusNotFound)
		return
	}
	if r.Method != http.MethodGet { //checking for method used
		http.Error(w, "Method is not allowed!", http.StatusBadRequest)
		return
	}

	http.ServeFile(w, r, "./frontend/front.html") //reads that html file and sends it to the browser
}

/* package http in its own handles each request in the new goroutine
that is why no need to add the work with the goroutines and channels there
*/

func HandlerSubmit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { //important check for the method used to send request. we accept only POST
		http.Error(w, "Method is not allowed", http.StatusBadRequest)
		return
	}

	text := r.FormValue("text") //receiving results from form

	if text == "" { //if input is empty
		http.Error(w, "Invalid Input", http.StatusNotFound)
		return
	}

	if len(text) > 200 {
		http.Error(w, "Invalid Input, try to shorten your text", http.StatusBadRequest)
		return
	}
	choice := r.FormValue("choice")
	if choice == "" { //if choice is empty, but it cant'be actually :)
		http.Error(w, "Invalid choice", http.StatusNotFound)
		return
	}
	if strings.TrimSpace(text) == "" { //if input is empty or consists from only newlines
		http.Error(w, "Invalid input, please avoid empty inputs or using only new lines", http.StatusBadRequest)
		return
	}

	symbols, err := asciiart.FileRead(choice) //getting the result of parsing the symbols from the file

	if err != nil { //checking for the error from parsing
		http.Error(w, "Internal Error", http.StatusInternalServerError)
		return
	}

	result := asciiart.PrintAscii(text, symbols) //getting the strung result for output

	tmpl, err := template.ParseFiles("./frontend/result.html") //reads and looks for {{.}}

	if err != nil { //if err appeared when reading
		http.Error(w, "Could not load template", http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, result) //replaces every go template {{.}} with the result got via printascii function

}
