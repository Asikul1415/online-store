package main

import (
	"log"
	"net/http"
)

func main() {
	start()
}

func start() {
	http.Handle("/", http.FileServer(http.Dir("./build")))
	http.Handle("/assets", http.FileServer(http.Dir("./build/assets")))

	log.Fatal(http.ListenAndServe(":3000", nil))
}
