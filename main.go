package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"
)

type APIS struct {
	Artists   string `json:"artists"`
	Locations string `json:"locations"`
	Dates     string `json:"dates"`
	Relation  string `json:"relation"`
}

type Artists struct {
	ID                 int      `json:"id"`
	Image              string   `json:"image"`
	Name               string   `json:"name"`
	Members            []string `json:"members"`
	CreationDate       int      `json:"creationDate"`
	FirstAlbum         string   `json:"firstAlbum"`
	LocationsForArtist []string
	DatesForArtist     []string
	RelationForArtist  map[string][]string
}

type Locations struct {
	Index []struct {
		Locations []string `json:"locations"`
	} `json:"index"`
}

type Dates struct {
	Index []struct {
		Dates []string `json:"dates"`
	} `json:"index"`
}

type Relation struct {
	Index []struct {
		Relation map[string][]string `json:"datesLocations"`
	} `json:"index"`
}

type Suggestion struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

var AllArtists []Artists

func init() {
	fmt.Println("starting the main function")
	before := time.Now()
	var apis APIS
	err := ExtractToStruct("https://groupietrackers.herokuapp.com/api", &apis)
	if err != nil {
		fmt.Printf("Error while extracting the main apis: %v\n", err)
		return
	}
	err = ExtractToStruct(apis.Artists, &AllArtists)
	if err != nil {
		fmt.Printf("Error while extracting the artists: %v\n", err)
		return
	}
	var locations Locations
	err = ExtractToStruct(apis.Locations, &locations)
	if err != nil {
		fmt.Printf("Error while extracting the locations: %v\n", err)
		return
	}
	var dates Dates
	err = ExtractToStruct(apis.Dates, &dates)
	if err != nil {
		fmt.Printf("Error while extracting the dates: %v\n", err)
		return
	}
	var relations Relation
	err = ExtractToStruct(apis.Relation, &relations)
	if err != nil {
		fmt.Printf("Error while extracting the relations: %v\n", err)
		return
	}
	for i, v := range locations.Index {
		AllArtists[i].LocationsForArtist = append(AllArtists[i].LocationsForArtist, v.Locations...)
		AllArtists[i].DatesForArtist = append(AllArtists[i].DatesForArtist, dates.Index[i].Dates...)
		AllArtists[i].RelationForArtist = relations.Index[i].Relation
	}
	fmt.Println(time.Since(before))
}

func main() {
	http.HandleFunc("/", mainHandler)
	http.HandleFunc("/view", viewHandler)
	http.HandleFunc("/search", searchHandler)
	http.HandleFunc("/suggestions", suggestionHandler)
	http.Handle("/Templates/", http.StripPrefix("/Templates/", http.FileServer(http.Dir("Templates"))))
	openBrowser("http://localhost:1221")
	fmt.Println("Starting server on http://localhost:1221/")
	log.Fatal(http.ListenAndServe(":1221", nil))
}

func mainHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		ErrorHandler(w, r, http.StatusNotFound, "")
		return
	}
	tmpl, err := template.ParseFiles("Templates/index.html")
	if err != nil {
		ErrorHandler(w, r, http.StatusInternalServerError, "")
		fmt.Printf("err: %v\n", err)
		return
	}
	tmpl.Execute(w, AllArtists)
}

func viewHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	num, err := strconv.Atoi(id)
	if err != nil {
		fmt.Printf("err: %v\n", err)
		return
	}
	if num < 1 || num > len(AllArtists) {
		ErrorHandler(w, r, http.StatusBadRequest, "")
		return
	}
	tmpl, err := template.ParseFiles("Templates/view.html")
	if err != nil {
		ErrorHandler(w, r, http.StatusInternalServerError, "")
		fmt.Printf("err: %v\n", err)
		return
	}
	tmpl.Execute(w, AllArtists[num-1])
}

func searchHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("query")
	var results []Artists
	for _, artist := range AllArtists {
		if strings.Contains(strings.ToLower(artist.Name), strings.ToLower(query)) {
			results = append(results, artist)
		}
	}
	tmpl, err := template.ParseFiles("Templates/search.html")
	if err != nil {
		ErrorHandler(w, r, http.StatusInternalServerError, "")
		fmt.Printf("err: %v\n", err)
		return
	}
	tmpl.Execute(w, results)
}

func suggestionHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("query")
	query = strings.ToLower(query)
	var suggestions []Suggestion

	for _, artist := range AllArtists {
		if strings.Contains(strings.ToLower(artist.Name), query) {
			suggestions = append(suggestions, Suggestion{Name: artist.Name, Type: "artist/band"})
		}
		for _, member := range artist.Members {
			if strings.Contains(strings.ToLower(member), query) {
				suggestions = append(suggestions, Suggestion{Name: member, Type: "member"})
			}
		}
		for _, location := range artist.LocationsForArtist {
			if strings.Contains(strings.ToLower(location), query) {
				suggestions = append(suggestions, Suggestion{Name: location, Type: "location"})
			}
		}
		if strings.Contains(strings.ToLower(artist.FirstAlbum), query) {
			suggestions = append(suggestions, Suggestion{Name: artist.FirstAlbum, Type: "first album date"})
		}
		if strings.Contains(strconv.Itoa(artist.CreationDate), query) {
			suggestions = append(suggestions, Suggestion{Name: strconv.Itoa(artist.CreationDate), Type: "creation date"})
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(suggestions)
}

func ExtractToStruct(link string, v interface{}) error {
	resp, err := http.Get(link)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	return json.Unmarshal(bodyBytes, v)
}

func ErrorHandler(w http.ResponseWriter, r *http.Request, statusCode int, errM string) {
	var errorMessage string
	switch statusCode {
	case http.StatusNotFound:
		errorMessage = "Page not found"
	case http.StatusBadRequest:
		errorMessage = "Bad request"
		if errM != "" {
			errorMessage += ": " + errM
		}
	case http.StatusInternalServerError:
		errorMessage = "Internal server error"
	case http.StatusMethodNotAllowed:
		errorMessage = "Method not allowed"
	default:
		errorMessage = "Unexpected error"
	}
	data := struct {
		ErrorCode    int
		ErrorMessage string
	}{
		ErrorCode:    statusCode,
		ErrorMessage: errorMessage,
	}
	tmpl, err := template.ParseFiles("Templates/error.html")
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(statusCode)
	tmpl.Execute(w, data)
}

func openBrowser(url string) error {
	var cmd string
	var args []string
	switch runtime.GOOS {
	case "windows":
		cmd = "cmd"
		args = []string{"/c", "start"}
	case "darwin":
		cmd = "open"
	default:
		cmd = "xdg-open"
	}
	args = append(args, url)
	return exec.Command(cmd, args...).Start()
}
