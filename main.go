package main

import (
	"fmt"
	"log"
	"net/http"
)

const (
	PORT = "8080"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Hello World")
	})

	log.Println("running on port:" + PORT)

	err := http.ListenAndServe(":"+PORT, nil)
	if err != nil {
		log.Printf("failed to run: %v\n", err)
	}
}
