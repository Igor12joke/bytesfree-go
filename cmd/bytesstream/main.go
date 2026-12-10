package main

import (
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/userui/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "data/httpdata.html")
	})
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "data/httpdata.html")
	})
	log.Println("bytesstream (:8765) — HTML only")

	http.HandleFunc("/admin/", func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || user != "admin" || pass != "1tzn0ty0urzz" {
			w.Header().Set("WWW-Authenticate", `Basic realm="BytesFree Admin"`)
			http.Error(w, "unauthorized", 401)
			return
		}
		http.ServeFile(w, r, "data/admin.html")
	})

	log.Fatal(http.ListenAndServe("0.0.0.0:8765", nil))
}
