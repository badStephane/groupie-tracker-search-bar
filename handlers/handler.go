package handlers

import (
	"net/http"
	"path"
	"strconv"
	"text/template"
)

// error struct
type err struct {
	ErrorNumber      int
	ErrorData        string
	ErrorDescription string
}

// display information on a specific artist
func ArtistHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("./templates/artist.html")
	if err != nil {
		ErrorHandler(500, w, r)
		return
	}
	base := path.Base(r.URL.String())
	id, err := strconv.Atoi(base)
	if err != nil {
		ErrorHandler(404, w, r)
		return
	}
	id--

	err1 := GetArtistData()
	if err1 != nil {
		ErrorHandler(500, w, r)
		return
	}
	err2 := GetRelationData()
	if err2 != nil {
		ErrorHandler(500, w, r)
		return
	}
	if id < 0 || id > len(Artist) {
		ErrorHandler(400, w, r)
		return
	}

	artists := ArtistDetails{
		ID:           id,
		Image:        Artist[id].Image,
		Name:         Artist[id].Name,
		Members:      Artist[id].Members,
		FirstAlbum:   Artist[id].FirstAlbum,
		CreationDate: Artist[id].CreationDate,
		Relation:     Relation.Index[id].DatesLocations,
	}
	err = tmpl.Execute(w, artists)
	if err != nil {
		ErrorHandler(500, w, r)
	}
}

// load home page with all artists data
func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		ErrorHandler(404, w, r)
		return
	}
	tmpl, err := template.ParseFiles("./templates/index.html")
	if err != nil {
		ErrorHandler(500, w, r)
		return
	}
	if r.Method != "GET" {
		ErrorHandler(405, w, r)
		return
	}
	err = GetArtistData()
	if err != nil {
		ErrorHandler(500, w, r)
		return
	}

	err = tmpl.Execute(w, Artist)
	if err != nil {
		ErrorHandler(500, w, r)
		return
	}
}

// Handling all errors
func ErrorHandler(num int, w http.ResponseWriter, r *http.Request) {
	var text, description string
	switch num {
	case 405:
		text = "Bad Method"
		description = "The requested method is not allowed for this resource."
	case 400:
		text = "Bad Request."
		description = "Please check the informations you entered"
	case 404:
		text = "Not Found."
		description = "The page you are looking for cannot be found."
	case 500:
		text = "Internal Server Error."
		description = "Something unexpected happened on the server."
	}
	t, e := template.ParseFiles("./templates/error.html")
	if e != nil {
		http.Error(w, "Internal Server Error", 500)
		return
	}
	// w.WriteHeader(num)
	t.Execute(w, err{ErrorNumber: num, ErrorData: text, ErrorDescription: description})
}

// func SearchHandler(w http.ResponseWriter, r *http.Request) {
// 	if r.URL.Path != "/search" {
// 		ErrorHandler(404, w, r)
// 		return
// 	}
// 	if r.Method != "POST" {
// 		ErrorHandler(405, w, r)
// 		return
// 	}
// 	temp, err := template.ParseFiles("./templates/search.html")
// 	if err != nil {
// 		log.Println(err.Error())
// 		ErrorHandler(500, w, r)
// 		return
// 	}
// 	Search(r.FormValue("searching"))
// 	err = temp.Execute(w, FoundArtists)
// 	if err != nil {
// 		ErrorHandler(500, w, r)
// 		return
// 	}

// 	if err != nil {
// 		log.Println(err.Error())
// 		ErrorHandler(500, w, r)
// 		return
// 	}
// }
