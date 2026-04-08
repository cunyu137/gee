package main

import (
	"day3_router/gee"
	"fmt"
	"net/http"
)

func main() {
	r := gee.New()
	handlerCalled := false

	r.GET("/hello/:name", func(c *gee.Context) {
		handlerCalled = true
		fmt.Printf("Handler called! Params: %v\n", c.Params)
		fmt.Printf("Path: %s\n", c.Path)
	})

	// Create a mock request
	req, _ := http.NewRequest("GET", "/hello/geektutu", nil)

	// Create a mock response writer
	w := &mockResponseWriter{}

	// Create context
	c := gee.NewContext(w, req)

	// Call the router directly
	r.Router().Handle(c)

	if handlerCalled {
		fmt.Println("SUCCESS: Handler was called!")
	} else {
		fmt.Println("FAILURE: Handler was NOT called!")
	}
}

type mockResponseWriter struct {
	headers http.Header
}

func (m *mockResponseWriter) Header() http.Header {
	if m.headers == nil {
		m.headers = make(http.Header)
	}
	return m.headers
}

func (m *mockResponseWriter) Write(data []byte) (int, error) {
	fmt.Printf("Response: %s", string(data))
	return len(data), nil
}

func (m *mockResponseWriter) WriteHeader(statusCode int) {
	fmt.Printf("Status: %d\n", statusCode)
}