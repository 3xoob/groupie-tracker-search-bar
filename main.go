package main

import (
	"fmt"
	groupieBar "groupieBar/Functions"
	"log"
	"net/http"
	"time"
)

func init() {
	fmt.Println("starting the main function")
	before := time.Now()
	var apis groupieBar.APIS
	err := groupieBar.ExtractToStruct("https://groupietrackers.herokuapp.com/api", &apis)
	if err != nil {
		fmt.Printf("Error while extracting the main apis: %v\n", err)
		return
	}
	err = groupieBar.ExtractToStruct(apis.Artists, &groupieBar.AllArtists)
	if err != nil {
		fmt.Printf("Error while extracting the artists: %v\n", err)
		return
	}
	var locations groupieBar.Locations
	err = groupieBar.ExtractToStruct(apis.Locations, &locations)
	if err != nil {
		fmt.Printf("Error while extracting the locations: %v\n", err)
		return
	}
	var dates groupieBar.Dates
	err = groupieBar.ExtractToStruct(apis.Dates, &dates)
	if err != nil {
		fmt.Printf("Error while extracting the dates: %v\n", err)
		return
	}
	var relations groupieBar.Relation
	err = groupieBar.ExtractToStruct(apis.Relation, &relations)
	if err != nil {
		fmt.Printf("Error while extracting the relations: %v\n", err)
		return
	}
	for i, v := range locations.Index {
		groupieBar.AllArtists[i].LocationsForArtist = append(groupieBar.AllArtists[i].LocationsForArtist, v.Locations...)
		groupieBar.AllArtists[i].DatesForArtist = append(groupieBar.AllArtists[i].DatesForArtist, dates.Index[i].Dates...)
		groupieBar.AllArtists[i].RelationForArtist = relations.Index[i].Relation
	}
	fmt.Println(time.Since(before))
}

func main() {
	http.HandleFunc("/", groupieBar.MainHandler)
	http.HandleFunc("/view", groupieBar.ViewHandler)
	http.HandleFunc("/search", groupieBar.SearchHandler)
	http.Handle("/Templates/", http.StripPrefix("/Templates/", http.FileServer(http.Dir("Templates"))))
	http.Handle("/Style/", http.StripPrefix("/Style/", http.FileServer(http.Dir("Style"))))
	groupieBar.OpenBrowser("http://localhost:1221")
	fmt.Println("Starting server on http://localhost:1221/")
	log.Fatal(http.ListenAndServe(":1221", nil))
}
