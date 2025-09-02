package main

import (
	"log"
	"net/http"
)

func main() {
	fileServer := http.FileServer(http.Dir("./public"))
	mux := http.NewServeMux()
	mux.Handle("/", fileServer)
	mux.HandleFunc("/blog", func(w http.ResponseWriter, r *http.Request) {
		_, err := w.Write([]byte("Hello from blog"))
		if err != nil {
			return
		}
	})
	log.Fatal(http.ListenAndServe(":8080", mux))
}
