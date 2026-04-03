package main 

import (
	"fmt"
	"net/http"
	"encoding/json"
	"os"
	"io"
)

type Events struct {
	Type string `json:"type"`
	Repo struct {
		Name string `json:"name"`
	} `json:"repo"`
}

type key struct {
	EventType string 
	RepoName string
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("No user id given")
		return
	}

	user := os.Args[1]

	url := "https://api.github.com/users/" + user + "/events"

	resp, err := http.Get(url)

	if err != nil {
		panic(err)
	}

	defer resp.Body.Close()

	var events []Events
	body, e := io.ReadAll(resp.Body)
	if e != nil {
		fmt.Println("Error:", e)
		return
	}
	err = json.Unmarshal(body, &events)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	store := make(map[key]int)
	for _, i := range events {
		eventType := i.Type
		store[key{eventType, i.Repo.Name}]++
	}
	for k, v := range store {
		eventType := k.EventType
		repoName := k.RepoName
		if eventType == "PushEvent" {
			fmt.Println("Pushed", v, "times in", repoName)
		} else if eventType == "WatchEvent" {
			fmt.Println("Starred", repoName)
		} else if eventType == "CreateEvent" {
			fmt.Println("Created something", v, "times in", repoName)
		} else {
			fmt.Println("Did", eventType, v, "times in", repoName)
		}
	}
}


