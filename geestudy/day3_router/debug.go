package main

import (
	"day3_router/gee"
	"fmt"
)

func main() {
	r := gee.New()
	r.GET("/hello/:name", func(c *gee.Context) {
		fmt.Printf("Handler called! Params: %v\n", c.Params)
		fmt.Printf("Path: %s\n", c.Path)
	})

	// Test the router directly
	router := r.Router()
	n, params := router.GetRoute("GET", "/hello/geektutu")
	if n != nil {
		fmt.Printf("Route found: %s\n", n.Pattern)
		fmt.Printf("Params: %v\n", params)
	} else {
		fmt.Println("Route not found!")
	}
}