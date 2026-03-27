package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(os.Stdout, "--- %s %s\n", r.Method, r.URL)
	for name, values := range r.Header {
		for _, value := range values {
			fmt.Fprintf(os.Stdout, "%s: %s\n", name, value)
		}
	}
	if r.ContentLength != 0 {
		fmt.Fprintln(os.Stdout)
		io.Copy(os.Stdout, r.Body)
		fmt.Fprintln(os.Stdout)
	}
	w.WriteHeader(http.StatusOK)
}

func main() {
	addr := flag.String("addr", ":8000", "listen address")
	flag.Parse()

	http.HandleFunc("/", handler)
	log.Printf("Listening on %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, nil))
}
