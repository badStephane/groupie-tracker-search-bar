package handlers

import (
	"encoding/json"
	"errors"
	"io/ioutil"
	"net/http"
	"regexp"
)

var Artist []MyArtist
var Location MyLocation
var Dates MyDate
var Relation MyRelation

// geting artist data
func GetArtistData() error {
	resp, err := http.Get(baseUrl + "/artists")
	if err != nil {
		return errors.New("error by get")
	}
	defer resp.Body.Close()

	bytes, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return errors.New("error by ReadAll")
	}
	json.Unmarshal(bytes, &Artist)
	return nil
}

// geting dates data
func GetDatesData() error {
	resp, err := http.Get(baseUrl + "/dates")
	if err != nil {
		return errors.New("error by get")
	}
	defer resp.Body.Close()

	bytes, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return errors.New("error by ReadAll")
	}
	json.Unmarshal(bytes, &Dates)
	return nil
}

// geting locations data
func GetLocationsData() error {
	resp, err := http.Get(baseUrl + "/locations")
	if err != nil {
		return errors.New("error by get")
	}
	defer resp.Body.Close()

	bytes, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return errors.New("error by ReadAll")
	}
	json.Unmarshal(bytes, &Location)
	return nil
}

// geting locations data
func GetRelationData() error {
	resp, err := http.Get(baseUrl + "/relation")
	if err != nil {
		return errors.New("error by get")
	}
	defer resp.Body.Close()

	bytes, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return errors.New("error by ReadAll")
	}
	json.Unmarshal(bytes, &Relation)
	return nil
}

func FormatterLoc(data MyLocation) MyLocation {
	re := regexp.MustCompile(`(\-)|(\_)`)
	for _, v := range data.Index {
		for i := 0; i < len(v.Locations); i++ {
			v.Locations[i] = re.ReplaceAllString(v.Locations[i], " ")
		}
	}
	return data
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

func Formatter(data MyDate) MyDate {
	re := regexp.MustCompile(`(\*)`)
	for _, v := range data.Index {
		for i := 0; i < len(v.Dates); i++ {
			v.Dates[i] = re.ReplaceAllString(v.Dates[i], " ")
		}
	}
	return data
}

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
