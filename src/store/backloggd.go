package store

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"

	"astuart.co/goq"
)

type Genre struct {
	Url  string
	Name string
}

type Author struct {
	Url  string
	Name string
}

type GameDetails struct {
	Url          string
	Script       string   `goquery:"script[type^=application/ld+json]"`
	Title        string   `goquery:"title"`
	Description  string   `goquery:"meta[itemprop^=description],[content]"`
	Cover        string   `goquery:"meta[itemprop^=image],[content]"`
	Rating       string   `goquery:".mx-auto#score h1.text-center"`
	AuthorNames  []string `goquery:"#title:first-child .pl-lg-1  a"`
	AuthorUrls   []string `goquery:"#title:first-child .pl-lg-1  a,[href]"`
	Authors      []Author
	GenreNames   []string `goquery:".genre-tag  a"`
	GenreUrls    []string `goquery:".genre-tag  a,[href]"`
	Genres       []Genre
	PlayCount    string
	PlayingCount string
	ReviewCount  string
	LogCounts    []string `goquery:".log-counters p.mb-0"`
	ReviewsLabel string   `goquery:"#game-reviews .small-link"`
}

type GameSuggestion struct {
	Value string
	Data  GameSuggestionData `json:"data"`
}

type GameSuggestionData struct {
	Slug  string
	Title string
	Year  string
	Id    int64
}

type GameSearchSuggestions struct {
	Suggestions []GameSuggestion `json:"suggestions"`
}

type FavoriteGame struct {
	Url  string
	Name string
}

type UserInfo struct {
	Url              string
	Avatar           string   `goquery:".avatar img,[src]"`
	Name             string   `goquery:"#profile-header .main-header"`
	ProfileStats     []string `goquery:"#profile-stats h1"`
	FavoritePaths    []string `goquery:"#profile-favorites a.cover-link,[href]"`
	FavoriteNames    []string `goquery:"#profile-favorites .game-text-centered"`
	Favorites        []FavoriteGame
	TotalPlayedCount string
	YearPlayedCount  string
}

func FetchGameDetails(slug string) (*GameDetails, error) {
	url := "https://backloggd.com/games/" + slug
	req, reqErr := http.NewRequest("GET", url, nil)
	if reqErr != nil {
		return nil, reqErr
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:129.0) Gecko/20100101 Firefox/129.0")
	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	if res.StatusCode != http.StatusOK {
		return nil, errors.New("status code error: " + string(res.StatusCode))
	}
	gameDetails := &GameDetails{Url: url}
	err = goq.NewDecoder(res.Body).Decode(&gameDetails)
	if err != nil {
		return nil, err
	}
	gameDetails.PlayCount = gameDetails.LogCounts[0]
	gameDetails.PlayingCount = gameDetails.LogCounts[1]
	gameDetails.ReviewCount = regexp.MustCompile("[0-9]+").FindString(gameDetails.ReviewsLabel)
	gameDetails.Genres = make([]Genre, len(gameDetails.GenreNames))
	for i := range gameDetails.GenreNames {
		genre := Genre{"https://backloggd.com" + gameDetails.GenreUrls[i], gameDetails.GenreNames[i]}
		gameDetails.Genres[i] = genre
	}
	gameDetails.Authors = make([]Author, len(gameDetails.AuthorNames))
	for i := range gameDetails.AuthorNames {
		author := Author{"https://backloggd.com" + gameDetails.AuthorUrls[i], gameDetails.AuthorNames[i]}
		gameDetails.Authors[i] = author
	}
	return gameDetails, nil
}

func SearchGames(name string) (*GameSearchSuggestions, error) {
	url := "https://backloggd.com/autocomplete.json?query=" + url.QueryEscape(name)

	req, reqErr := http.NewRequest("GET", url, nil)
	if reqErr != nil {
		return nil, reqErr
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:129.0) Gecko/20100101 Firefox/129.0")
	client := &http.Client{}
	res, httpErr := client.Do(req)
	if httpErr != nil {
		return nil, httpErr
	}

	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, errors.New("status code error: " + string(res.StatusCode))
	}
	body, readerErr := io.ReadAll(res.Body)
	if readerErr != nil {
		return nil, readerErr
	}

	var gameSearchResult GameSearchSuggestions
	err := json.Unmarshal(body, &gameSearchResult)
	if err != nil {
		return nil, err
	}

	return &gameSearchResult, nil
}

func FindUserInfo(account string) (*UserInfo, error) {
	url := "https://backloggd.com/u/" + account
	req, reqErr := http.NewRequest("GET", url, nil)
	if reqErr != nil {
		return nil, reqErr
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:129.0) Gecko/20100101 Firefox/129.0")
	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, errors.New("status code error: " + string(res.StatusCode))
	}
	userInfo := &UserInfo{Url: url}
	err = goq.NewDecoder(res.Body).Decode(userInfo)
	if err != nil {
		return nil, err
	}
	userInfo.TotalPlayedCount = userInfo.ProfileStats[0]
	userInfo.YearPlayedCount = userInfo.ProfileStats[1]
	userInfo.Favorites = make([]FavoriteGame, len(userInfo.FavoriteNames))
	for i := range userInfo.Favorites {
		favorite := FavoriteGame{"https://backloggd.com" + userInfo.FavoritePaths[i], userInfo.FavoriteNames[i]}
		userInfo.Favorites[i] = favorite
	}
	return userInfo, nil
}
