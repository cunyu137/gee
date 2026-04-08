package main

import (
	"fmt"
	"log"
	"net/http"
)

type Engine struct{}

func (this *Engine) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	switch req.URL.Path {
	case "/":
		fmt.Fprintf(w, "URL.Path = %q", req.URL.Path)
		fmt.Println("___________________")
	case "/hello":
		for k, v := range req.Header {
			fmt.Fprintf(w, "Header[%q]=%q\n", k, v)
		}
	default:
		fmt.Fprintf(w, "404 not found %s\n", req.URL)

	}

}

func main() {
	e := new(Engine)
	log.Fatal(http.ListenAndServe(":9999", e))

}
