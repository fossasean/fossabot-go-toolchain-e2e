// Command titles prints the title of an HTML document read from standard input, and the title's
// SHA3-256 digest.
package main

import (
	"fmt"
	"os"

	"golang.org/x/crypto/sha3"
	"golang.org/x/net/html"
)

func main() {
	doc, err := html.Parse(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	text := title(doc)
	fmt.Printf("%s\n%x\n", text, sha3.Sum256([]byte(text)))
}

func title(n *html.Node) string {
	if n.Type == html.ElementNode && n.Data == "title" && n.FirstChild != nil {
		return n.FirstChild.Data
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if t := title(c); t != "" {
			return t
		}
	}
	return ""
}
