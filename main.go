package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

// version은 push마다 바꿔 어떤 커밋이 응답하는지 확인한다.
const version = "v1"

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "liftoff sample app %s\n", version)
	})
	log.Printf("listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
