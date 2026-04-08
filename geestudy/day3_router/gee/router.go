package gee

import (
	"fmt"
	"net/http"
	"strings"
)

type router struct {
	roots    map[string]*node
	handlers map[string]HandlerFunc
}

func newRouter() *router {
	return &router{
		roots:    make(map[string]*node),
		handlers: make(map[string]HandlerFunc),
	}
}

func parsePattern(pattern string) []string { //拆分路径保存在 []string 	并返回[]string
	vs := strings.Split(pattern, "/")

	parts := make([]string, 0)
	for _, item := range vs {
		if item != "" {
			parts = append(parts, item)
			if item[0] == '*' {
				break
			}
		}
	}
	return parts
}

func (r *router) addRoute(method string, pattern string, handler HandlerFunc) {
	parts := parsePattern(pattern)

	key := method + "-" + pattern
	fmt.Println("Adding route:", method, pattern, "with key:", key)
	_, ok := r.roots[method]
	if !ok {
		r.roots[method] = &node{}
	}
	r.roots[method].insert(pattern, parts, 0)
	r.handlers[key] = handler
	fmt.Println("Route added successfully, total handlers:", len(r.handlers))
}

func (r *router) GetRoute(method string, path string) (*node, map[string]string) {
	searchParts := parsePattern(path)
	params := make(map[string]string)
	root, ok := r.roots[method]

	if !ok {
		return nil, nil
	}

	n := root.search(searchParts, 0)

	if n != nil {
		parts := parsePattern(n.Pattern)
		for index, part := range parts {
			if part[0] == ':' {
				params[part[1:]] = searchParts[index]
			}
			if part[0] == '*' && len(part) > 1 {
				params[part[1:]] = strings.Join(searchParts[index:], "/")
				break
			}
		}
		return n, params
	}
	return nil, nil
}

func (r *router) Handle(c *Context) {
	fmt.Println("Handling request:", c.Method, c.Path)
	n, params := r.GetRoute(c.Method, c.Path)
	if n != nil {
		fmt.Println("Found route:", n.Pattern)
		c.Params = params
		key := c.Method + "-" + n.Pattern
		fmt.Println("Looking for handler with key:", key)
		fmt.Println("Available handlers:")
		for k := range r.handlers {
			fmt.Println("  ", k)
		}
		if handler, exists := r.handlers[key]; exists {
			fmt.Println("Found handler for key:", key)
			handler(c)
		} else {
			fmt.Println("Handler not found for key:", key)
			c.String(http.StatusNotFound, "404 NOT FOUND:%s\n", c.Path)
		}
	} else {
		fmt.Println("Route not found for path:", c.Path)
		c.String(http.StatusNotFound, "404 NOT FOUND:%s\n", c.Path)
	}
}
