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
	
	for _, i := range events {
		eventType := i.Type
		if eventType == "PushEvent" {
			fmt.Println("Pushed to", i.Repo.Name)
		} else if eventType == "WatchEvent" {
			fmt.Println("Starred", i.Repo.Name)
		} else if eventType == "CreateEvent" {
			fmt.Println("Created something in", i.Repo.Name)
		} else {
			fmt.Println("Did", eventType, "in", i.Repo.Name)
		}
	}
}


