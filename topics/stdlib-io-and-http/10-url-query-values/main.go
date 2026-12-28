package main

import (
	"fmt"
	"net/url"
)

func main() {
	u, _ := url.Parse("https://example.com/search?q=go&q=1&page=2")
	fmt.Println(u.Query().Get("q"), u.Query()["q"], u.Query().Get("page"))
	fmt.Println(u.Host, u.Path)
}
