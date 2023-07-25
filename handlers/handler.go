package handlers

import (
	"net/http"
	"path"
	"strconv"
	"strings"
	"text/template"
)

// erro struc
type err struct {
	ErrorNumber      int
	ErrorData        string
	ErrorDescription string
}

func LocationHandler(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/location":
		err1 := GetLocationsData()
	if err1 != nil {
		ErrorHandler(500, w, r)
		return
	}
	tmpl, err := template.ParseFiles("./templates/location.html")
	if err != nil {
		ErrorHandler(500, w, r)
		return
	}
	data := FormatterLoc(Location)
	data = RemoveDuplicateLoc(data)

	err = tmpl.Execute(w, data)
	if err != nil {
		ErrorHandler(500, w, r)
	}
case "/location/artist":
	ArtistLocationsHandler(w, r)
default:
	ErrorHandler(404, w, r)
}
	}
	


func ArtistLocationsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		location := r.FormValue("location")
		err1 := GetLocationsData()
		if err1 != nil {
			ErrorHandler(500, w, r)
			return
		}
		data := FormatterLoc(Location)
		ids, verif := SearchLocation(data, location)
		if verif > 0 {
			Artist, err := GetartistByID(ids)
			if err != nil {
				ErrorHandler(500, w, r)
				return
			}
			temp, err := template.ParseFiles("templates/locationdetails.html")
			if err != nil {
				ErrorHandler(500, w, r)
				return
			}
			locationData := LocationData{
				Location: strings.ToUpper(location),
				Artistes: Artist,
			}
			err = temp.Execute(w, locationData)
			if err != nil {
				ErrorHandler(500, w, r)
				return
			}
		} else {
			ErrorHandler(400, w, r)
			return
		}
	} else {
		ErrorHandler(405, w, r)
		return
	}
}

func DateHandler(w http.ResponseWriter, r *http.Request) {
	err1 := GetDatesData()
	if err1 != nil {
		ErrorHandler(500, w, r)
		return
	}
	tmpl, err := template.ParseFiles("./templates/date.html")
	if err != nil {
		ErrorHandler(500, w, r)
		return
	}
	data := Formatter(Dates)
	data = RemoveDuplicateDate(data)

	err = tmpl.Execute(w, data)
	if err != nil {
		ErrorHandler(500, w, r)
	}

}

func DateLocation(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		date := r.FormValue("date")
		err1 := GetDatesData()
		if err1 != nil {
			ErrorHandler(500, w, r)
			return
		}
		data := Formatter(Dates)
		ids, verif := SearchDates(data, date)
		if verif > 0 {
			location, err := GetLocationByID(ids)
			if err != nil {
				ErrorHandler(500, w, r)
				return
			}
			location = FormatterLocbyDate(location)
			temp, err := template.ParseFiles("templates/datedetails.html")
			if err != nil {
				ErrorHandler(500, w, r)
				return
			}
			DateLocationData := DateLocationData{
				Date:     date,
				Location: location,
			}
			err = temp.Execute(w, DateLocationData)
			if err != nil {
				ErrorHandler(500, w, r)
				return
			}
		} else {
			ErrorHandler(400, w, r)
			return
		}
	} else {
		ErrorHandler(405, w, r)
		return
	}
}

func SearchHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("./templates/artist.html")
	if err != nil {
		ErrorHandler(500, w, r)
		return
	}
	input := r.FormValue("bar")
	var elem int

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

	for id, content := range Artist {
		for _, member := range content.Members {
			if input == content.Name || input == member || input == content.FirstAlbum {
				elem = id
				break
			}
		}

	}

	artists := ArtistDetails{
		ID:           elem,
		Image:        Artist[elem].Image,
		Name:         Artist[elem].Name,
		Members:      Artist[elem].Members,
		FirstAlbum:   Artist[elem].FirstAlbum,
		CreationDate: Artist[elem].CreationDate,
		Relation:     Relation.Index[elem].DatesLocations,
	}

	err = tmpl.Execute(w, artists)
	if err != nil {
		ErrorHandler(500, w, r)
	}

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
	if r.Method != "GET" {
		ErrorHandler(405, w, r)
		return
	}
	switch r.URL.Path {
	case "/":
		tmpl, err := template.ParseFiles("./templates/index.html")
		if err != nil {
			ErrorHandler(500, w, r)
			return
		}
		err = GetArtistData()
		if err != nil {
			ErrorHandler(500, w, r)
		}

		err = tmpl.Execute(w, Artist)
		if err != nil {
			ErrorHandler(500, w, r)
			return
		}
	case "/artist/":
		ArtistHandler(w, r)
	case "/location":
		LocationHandler(w, r)
	case "/location/artiste":
		ArtistLocationsHandler(w, r)
	case "/date":
		DateHandler(w, r)
	case "/date/location":
		DateLocation(w, r)
	default:
		ErrorHandler(404, w, r)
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
	w.WriteHeader(num)
	t.Execute(w, err{ErrorNumber: num, ErrorData: text, ErrorDescription: description})
}
