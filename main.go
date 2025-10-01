package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/shovon/prettyld"
)

const bindAddress = ":8081"

type Actor struct {
	Type string          `json:"@type"`
	Id   string          `json:"@id"`
	Name prettyld.String `json:"https://www.w3.org/ns/activitystreams#name"`
}

func actor(w http.ResponseWriter, r *http.Request) {

	actor := Actor{
		Type: "https://www.w3.org/ns/activitystreams#Person",
		Id:   fmt.Sprintf("http://localhost%s/actor", bindAddress),
		Name: "Sal",
	}

	payload, err := prettyld.WithContext("https://www.w3.org/ns/activitystreams").MarshalCompactJSONLD(actor, nil)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte("Something failed"))
		return
	}

	w.Header().Set("Content-Type", "application/activity+json")
	w.Write(payload)
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /actor", actor)

	log.Printf("Listening on %s", bindAddress)
	log.Fatal(http.ListenAndServe(bindAddress, mux))
}
