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

func SearchNotFoundHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("./templates/searchnotfound.html")
	if err != nil {
		ErrorHandler(404, w, r)
	}

	err = tmpl.Execute(w, nil)
	if err != nil {
		ErrorHandler(500, w, r)
	}

}

func DateDetails(w http.ResponseWriter, r *http.Request) {
	input := strings.ToLower(r.URL.Query()["date"][0])
	if len(input) != 0{
		input = input[1:]
	}
	var concernedArtists []MyArtist
	var artistsIndex []int
	var err error

	tmpl, err := template.ParseFiles("./templates/datelocdetails.html")
	if err != nil {
		ErrorHandler(500, w, r)
		return
	}

	err = GetArtistData()
	if err != nil {
		ErrorHandler(500, w, r)
		return
	}
	err = GetDatesData()
	if err != nil {
		ErrorHandler(500, w, r)
		return
	}
	for index, value := range Dates.Index {
		for _, date := range value.Dates{
			if strings.Contains(strings.ToLower(date), input) {
				artistsIndex = append(artistsIndex, index)
			}
		}
	}
	for i, value := range Artist {
		for index := range artistsIndex {
			if i == index {
				concernedArtists = append(concernedArtists, value)
				continue
			}
		}
	}
	if len(concernedArtists) == 0 {
		SearchNotFoundHandler(w, r)
		return
	}
	err = tmpl.Execute(w, concernedArtists)
	if err != nil {
		ErrorHandler(500, w, r)
	}
}

func LocDetails(w http.ResponseWriter, r *http.Request) {
	input := strings.ToLower(r.URL.Query()["location"][0])
	var concernedArtists []MyArtist
	var artistsIndex []int
	var err error

	tmpl, err := template.ParseFiles("./templates/datelocdetails.html")
	if err != nil {
		ErrorHandler(500, w, r)
		return
	}

	err = GetArtistData()
	if err != nil {
		ErrorHandler(500, w, r)
		return
	}
	err = GetLocationsData()
	if err != nil {
		ErrorHandler(500, w, r)
		return
	}
	for index, value := range Location.Index {
		for _, loc := range value.Locations {
			if strings.Contains(strings.ToLower(loc), input) {
				artistsIndex = append(artistsIndex, index)
			}
		}
	}
	for i, value := range Artist {
		for index := range artistsIndex {
			if i == index {
				concernedArtists = append(concernedArtists, value)
				continue
			}
		}
	}
	if len(concernedArtists) == 0 {
		SearchNotFoundHandler(w, r)
		return
	}
	err = tmpl.Execute(w, concernedArtists)
	if err != nil {
		ErrorHandler(500, w, r)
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
	// data := Formatter(Dates)
	// data = RemoveDuplicateDate(data)
	data := RemoveDuplicateDate(Dates)

	err = tmpl.Execute(w, data)
	if err != nil {
		ErrorHandler(500, w, r)
	}

}

// func Formatter(data MyDate) MyDate {
// 	re := regexp.MustCompile(`(\*)`)
// 	for _, v := range data.Index {
// 		for i := 0; i < len(v.Dates); i++ {
// 			v.Dates[i] = re.ReplaceAllString(v.Dates[i], " ")
// 		}
// 	}
// 	return data
// }

func RemoveDuplicateDate(data MyDate) MyDate {
	DateMap := make(map[string]bool)

	for i := 0; i < len(data.Index); i++ {
		date := data.Index[i].Dates[:0]

		for _, location := range data.Index[i].Dates {
			if !DateMap[location] {
				date = append(date, location)
				DateMap[location] = true
			}
		}
		data.Index[i].Dates = date
	}
	return data
}

func LocationHandler(w http.ResponseWriter, r *http.Request) {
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
	//data := FormatterLoc(Location)
	//data = RemoveDuplicateLoc(data)
	data := RemoveDuplicateLoc(Location)

	err = tmpl.Execute(w, data)
	if err != nil {
		ErrorHandler(500, w, r)
	}
}
func RemoveDuplicateLoc(data MyLocation) MyLocation {
	locMap := make(map[string]bool)

	for i := 0; i < len(data.Index); i++ {
		locations := data.Index[i].Locations[:0]

		for _, location := range data.Index[i].Locations {
			if !locMap[location] {
				locations = append(locations, location)
				locMap[location] = true
			}
		}
		data.Index[i].Locations = locations
	}
	return data
}

//	func FormatterLoc(data MyLocation) MyLocation {
//		re := regexp.MustCompile(`(\-)|(\_)`)
//		for _, v := range data.Index {
//			for i := 0; i < len(v.Locations); i++ {
//				v.Locations[i] = re.ReplaceAllString(v.Locations[i], " ")
//			}
//		}
//		return data
//	}
func SearchHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("./templates/artist.html")
	if err != nil {
		ErrorHandler(500, w, r)
		return
	}

	input := strings.ToLower(r.FormValue("bar"))
	var elem int
	pageToHandle := ""
	var find bool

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
			if strings.Contains(strings.ToLower(content.Name), input) || strings.Contains(strings.ToLower(member), input) || strings.Contains(strings.ToLower(content.FirstAlbum), input) {
				elem = id
				pageToHandle = "artist"
				find = true
				break
			}
		}
	}
	if !find {
		url := "http://localhost:8080/location/locationdetails/?location=" + input
		http.Redirect(w, r, url, http.StatusFound)

	}

	if pageToHandle == "artist" {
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
	} else if pageToHandle == "location" {

	} else {
		SearchNotFoundHandler(w, r)
		return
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
	}
	err = GetLocationsData()
	if err != nil {
		ErrorHandler(500, w, r)
	}

	pageData := PageData{
		Artist:   Artist,
		Location: Location,
	}

	err = tmpl.Execute(w, pageData)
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
	w.WriteHeader(num)
	t.Execute(w, err{ErrorNumber: num, ErrorData: text, ErrorDescription: description})
}
