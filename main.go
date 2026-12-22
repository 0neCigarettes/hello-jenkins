package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello World v2, deploy otomatis dari webhook!")
	})
	log.Println("listen :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
