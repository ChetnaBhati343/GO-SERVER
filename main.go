/*
package main

import (

	"fmt"
	"log"
	"net/http"

)

	func formHandler(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			fmt.Fprintf(w, "ParseForm() err: %v", err)
			return
		}
		fmt.Fprint(w, "POST request successful")
		name := r.FormValue("name")
		address := r.FormValue("address")
		fmt.Fprintf(w, "Name = %s\n", name)
		fmt.Fprintf(w, "Address = %s\n", address)
	}

	func helloHandler(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/hello" {
			http.Error(w, "404 not found", http.StatusNotFound)
			return
		}
		if r.Method != "GET" {
			http.Error(w, "method is not supported", http.StatusNotFound)
			return
		}
		fmt.Fprintf(w, "hello!")
	}

	func main() {
		fileServer := http.FileServer(http.Dir("./static"))
		http.Handle("/", fileServer)
		http.HandleFunc("/form", formHandler)
		http.HandleFunc("/hello", helloHandler)

		fmt.Printf("Starting server at port 8080\n")
		if err := http.ListenAndServe(":8080", nil); err != nil {
			log.Fatal(err)
		}
	}
*/
package main

import (
	"fmt"
	"log"
	"net/http"
)

func formHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST requests are supported", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(
			w,
			fmt.Sprintf("ParseForm() error: %v", err),
			http.StatusBadRequest,
		)
		return
	}

	name := r.FormValue("name")
	address := r.FormValue("address")

	fmt.Fprintln(w, "POST request successful")
	fmt.Fprintf(w, "Name = %s\n", name)
	fmt.Fprintf(w, "Address = %s\n", address)
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/hello" {
		http.Error(w, "404 not found", http.StatusNotFound)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(
			w,
			"Method is not supported",
			http.StatusMethodNotAllowed,
		)
		return
	}

	fmt.Fprintln(w, "Hello!")
}

func main() {
	fileServer := http.FileServer(http.Dir("./static"))

	http.Handle("/", fileServer)
	http.HandleFunc("/form", formHandler)
	http.HandleFunc("/hello", helloHandler)

	fmt.Println("Starting server at http://127.0.0.1:8080")

	if err := http.ListenAndServe("127.0.0.1:8080", nil); err != nil {
		log.Fatal(err)
	}
}
