package groupieBar

import (
	"fmt"
	"net/http"
	"strconv"
	"text/template"
)

func ViewHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	num, err := strconv.Atoi(id)
	if err != nil {
		fmt.Printf("err: %v\n", err)
		return
	}
	if num < 1 || num > len(AllArtists) {
		// error 400 bad request
		ErrorHandler(w, r, http.StatusBadRequest, "")
		return
	}
	tmpl, err := template.ParseFiles("Templates/view.html")
	if err != nil {
		// error 500 internal server error
		ErrorHandler(w, r, http.StatusInternalServerError, "")
		fmt.Printf("err: %v\n", err)
		return
	}
	tmpl.Execute(w, AllArtists[num-1])
}
