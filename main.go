package main

import (
	"log"
	"net/http"
)

func main() {
	start()
}

func start() {
	http.Handle("/", http.FileServer(http.Dir("./")))

	log.Fatal(http.ListenAndServe(":3000", nil))
}
