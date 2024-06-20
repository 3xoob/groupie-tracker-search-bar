package groupieBar

import (
	"fmt"
	"net/http"
	"text/template"
)

func MainHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		// error 404
		ErrorHandler(w, r, http.StatusNotFound, "")
		return
	}
	tmpl, err := template.ParseFiles("Templates/index.html")
	if err != nil {
		// error 500
		ErrorHandler(w, r, http.StatusInternalServerError, "")
		fmt.Printf("err: %v\n", err)
		return
	}
	Flocation, Falbum, Fcreation := Filter(AllArtists)

	AllData := ArtistPageData{
		Artists:            AllArtists,
		SearchLocations:    Flocation,
		SearchCreationDate: Fcreation,
		SearchFirstAlbum:   Falbum,
	}

	tmpl.Execute(w, AllData)
}
