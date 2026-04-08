package main

import (
	"base03/gee"
	"fmt"
	"net/http"
)

func main() {
	engine := gee.New()
	engine.GET("/", indexFunc)
	engine.GET("/hello", helloFunc)
	engine.Run(":9999")
}

func indexFunc(w http.ResponseWriter, req *http.Request) {
	fmt.Fprintf(w, "URL.Path = %q", req.URL.Path)
}

func helloFunc(w http.ResponseWriter, req *http.Request) {
	for k, v := range req.Header {
		fmt.Fprintf(w, "Header[%q]=%q\n", k, v)
	}
}
