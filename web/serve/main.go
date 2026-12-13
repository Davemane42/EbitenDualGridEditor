// Command serve hosts the static web editor locally.
//
// Build the WASM engine first, then run it from the repository root:
//
//	sh web/scripts/build-wasm.sh
//	go run ./web/serve
package main

import (
	"flag"
	"log"
	"mime"
	"net/http"
)

func main() {
	addr := flag.String("addr", ":8080", "address to listen on")
	dir := flag.String("dir", "web", "directory to serve")
	flag.Parse()

	if err := mime.AddExtensionType(".wasm", "application/wasm"); err != nil {
		log.Printf("register wasm MIME type: %v", err)
	}

	log.Printf("Serving %s at http://localhost%s", *dir, *addr)
	log.Fatal(http.ListenAndServe(*addr, http.FileServer(http.Dir(*dir))))
}
