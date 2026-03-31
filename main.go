package main

import (
	"fmt"
	"log"
	"net/http"
)

func homePage(w http.ResponseWriter, r *http.Request) {
	// html := `<i>Hello World</i>`
	// w.Header().Set("Content-type", "text/html")
	// fmt.Fprintf(w, html)
	tmpl, err := template.ParselFiles("index.html")

	if err != nil {
		log.Println(err)
		return
	}

	err = tmpl.Execute(w, nil)
	if err != nil {
		log.Println(err)
		return
	}

}

func main() {
	var port = 8080
	http.HandleFunc("/", homePage)

	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("server error: ", err)
		return
	}

	log.Println("Starting web server on Port", port)
	http.ListenAndServe(":8080", nil)

}
