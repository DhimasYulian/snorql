// Command serve is a tiny static file server for the docs site, so contributors
// need only Go: `go run ./playground/serve -dir site`.
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
)

func main() {
	addr := flag.String("addr", "localhost:8080", "listen address")
	dir := flag.String("dir", "site", "directory to serve")
	flag.Parse()

	fs := http.FileServer(http.Dir(*dir))
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store") // always fresh while developing
		fs.ServeHTTP(w, r)
	})

	fmt.Printf("Serving %s at http://%s\n", *dir, *addr)
	log.Fatal(http.ListenAndServe(*addr, h))
}
