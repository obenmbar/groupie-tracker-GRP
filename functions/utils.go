package functions

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

const (
	url               = "https://groupietrackers.herokuapp.com/api/artists"
	CreationDateMin   = 1958
	CreationDateMax   = 2015
	FirstAlbumDateMin = 1963
	FirstAlbumDateMax = 2018
	MaxMembers        = 8
)

type FilterInfo struct {
	CreationDate   Range
	FirstAlbumDate Range
	MemberNumber   []int
	Location       []string
}

type Range struct {
	Min int
	Max int
}

type Artist struct {
	ID           int      `json:"id"`
	Image        string   `json:"image"`
	Name         string   `json:"name"`
	Members      []string `json:"members"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
	Locations    string   `json:"locations"`
	ConcertDates string   `json:"concertDates"`
	Relations    string   `json:"relations"`
}

type Location struct {
	Locations []string `json:"locations"`
}

type Date struct {
	Dates []string `json:"dates"`
}

type Relation struct {
	DatesLocations map[string][]string `json:"datesLocations"`
}

type All struct {
	Artist   Artist
	Location Location
	Dates    Date
	Relation Relation
}

type ErrorPage struct {
	Code    int
	Message string
}

func FetchJson(url string, target any) error {
	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("failed to get url'sdata")
	}

	defer resp.Body.Close()

	err2 := json.NewDecoder(resp.Body).Decode(target)
	if err2 != nil {
		return fmt.Errorf("failed to fetch data")
	}

	return nil
}

func GetDetails(url string) (All, error) {
	var artist Artist
	err := FetchJson(url, &artist)
	if err != nil {
		return All{}, err
	}

	var location Location
	err1 := FetchJson(artist.Locations, &location)
	if err1 != nil {
		return All{}, err1
	}

	var dates Date
	err2 := FetchJson(artist.ConcertDates, &dates)
	if err2 != nil {
		return All{}, err2
	}

	var relation Relation
	err3 := FetchJson(artist.Relations, &relation)
	if err3 != nil {
		return All{}, err3
	}

	return All{
		Artist:   artist,
		Location: location,
		Dates:    dates,
		Relation: relation,
	}, nil
}

func GetFilterInfo(r *http.Request) (FilterInfo, error) {
	r.ParseForm()

	Cmin, err1 := GetDate(r.FormValue("creationFrom"), "Cmin")
	Cmax, err2 := GetDate(r.FormValue("creationTo"), "Cmax")
	Fmin, err3 := GetDate(r.FormValue("albumFrom"), "Fmin")
	Fmax, err4 := GetDate(r.FormValue("albumTo"), "Fmax")

	if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
		return FilterInfo{}, err1
	}

	memberNumber, err := GetMemberNumber(r.Form["members"])
	if err != nil {
		return FilterInfo{}, err1
	}

	location := r.FormValue("location")
	noSpaces := strings.Join(strings.Fields(location), " ")
	locations := strings.Split(noSpaces, ",")

	return FilterInfo{
		CreationDate:   Range{Cmin, Cmax},
		FirstAlbumDate: Range{Fmin, Fmax},
		MemberNumber:   memberNumber,
		Location:       locations,
	}, nil
}

func GetMemberNumber(sliceStr []string) ([]int, error) {
	if len(sliceStr) == 0 {
		return []int{}, nil
	}

	memberNumber := []int{}
	max := 0

	for _, number := range sliceStr {
		n, err := strconv.Atoi(number)
		if err != nil {
			return nil, err
		}
		if n > max {
			max = n
		}

		if n == 4 {
			for i := 4; i <= MaxMembers; i++ {
				memberNumber = append(memberNumber, i)
			}
			continue
		}

		memberNumber = append(memberNumber, n)
	}

	fmt.Println(memberNumber)
	return memberNumber, nil
}

func GetDate(dateStr string, Type string) (int, error) {
	if dateStr == "" {
		switch Type {
		case "Cmin":
			return CreationDateMin, nil
		case "Cmax":
			return CreationDateMax, nil
		case "Fmin":
			return FirstAlbumDateMin, nil
		case "Fmax":
			return FirstAlbumDateMax, nil
		}
	}

	date, err := strconv.Atoi(dateStr)
	if err != nil {
		return 0, err
	}

	return date, nil
}

func GetFilteredData(info *FilterInfo, artists *[]Artist) []Artist {
	var filtered []Artist

	noFilters := info.CreationDate.Min == CreationDateMin &&
		info.CreationDate.Max == CreationDateMax &&
		info.FirstAlbumDate.Min == FirstAlbumDateMin &&
		info.FirstAlbumDate.Max == FirstAlbumDateMax &&
		len(info.MemberNumber) == 0 &&
		len(info.Location) == 0

	if noFilters {
		return *artists
	}

	for _, artist := range *artists {

		if artist.CreationDate < info.CreationDate.Min || artist.CreationDate > info.CreationDate.Max {
			continue
		}

		albumParts := strings.Split(artist.FirstAlbum, "-")

		albumYear, _ := strconv.Atoi(albumParts[2])

		if albumYear < info.FirstAlbumDate.Min || albumYear > info.FirstAlbumDate.Max {
			continue
		}

		matchMembers := len(info.MemberNumber) == 0
		if !matchMembers {
			for _, number := range info.MemberNumber {
				if len(artist.Members) == number {
					matchMembers = true
					break
				}
			}
		}
		if !matchMembers {
			continue
		}

		filtered = append(filtered, artist)
	}

	return filtered
}