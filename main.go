package main

import (
"encoding/json"
"net/http"
"github.com/gorilla/mux"
"os"
"log"
)


type Book struct {

ID string `json:"id"`
Title string `json:"title"`
Author string `json:"author"`
}


var books []Book

func getBooks(w http.ResponseWriter, r *http.Request) {

w.Header().Set("Content-Type", "application/json")
json.NewEncoder(w).Encode(books)

}


func main() {
r := mux.NewRouter()

books = append(books, Book{ID: "1", Title: "Go Basics", Author: "Alice"})
books = append(books, Book{ID: "2", Title: "Go REST API's", Author: "Bob"})

r.HandleFunc("/api/books",getBooks).Methods("GET")

port := os.Getenv("PORT")
if port == "" {
	port = "8080"
}
log.Printf("Starting server on port %s", port)

http.ListenAndServe(":"+port, r)


}