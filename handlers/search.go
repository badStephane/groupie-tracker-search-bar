package handlers

import (
	"strconv"
	"strings"
)

var FoundArtists []ArtistDetails

func Search(keyword string) {
	var found []ArtistDetails
	keyword = strings.ToLower(keyword)
	for i, v := range Artists {
		if strings.Contains(strings.ToLower(v.FirstAlbum), keyword) {
			found = append(found, Artists[i])
		}
		if strings.Contains(strings.ToLower(v.Name), keyword) {
			found = append(found, Artists[i])
		}
		if strings.Contains(strconv.Itoa(v.CreationDate), keyword) {
			found = append(found, Artists[i])
		}
		for _, k := range v.Members {
			if strings.Contains(strings.ToLower(k), keyword) {
				found = append(found, Artists[i])
			}
		}
		_, ok := v.Relation[keyword]
		if ok {
			found = append(found, Artists[i])
		}
		if !ok {
			for j := range Artists[i].Relation {
				if strings.Contains(strings.ToLower(j), keyword) {
					found = append(found, Artists[i])
					break
				}
			}
		}
	}
	FoundArtists = Unique(found)
}

func Unique(found []ArtistDetails) []ArtistDetails {
	newlist := []ArtistDetails{}
	for _, v := range found {
		if !FoundIn(newlist, v.ID) {
			newlist = append(newlist, v)
		}
	}
	return newlist
}

func FoundIn(newlist []ArtistDetails, ID int) bool {
	for _, v := range newlist {
		if v.ID == ID {
			return true
		}
	}
	return false
}
