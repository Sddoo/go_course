package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
)

var serverToken = "123"

type UserXML struct {
	Id        int    `xml:"id"`
	FirstName string `xml:"first_name"`
	LastName  string `xml:"last_name"`
	Age       int    `xml:"age"`
	About     string `xml:"about"`
}

func isValidUser(user *UserXML, r *http.Request) bool {
	query := r.FormValue("query")

	name := user.FirstName + " " + user.LastName
	if strings.Contains(name, query) || strings.Contains(user.About, query) {
		return true
	}

	return false
}

func getQueryResult(file io.Reader, r *http.Request) ([]UserXML, error) {
	var user UserXML
	var result = make([]UserXML, 0, 35)
	d := xml.NewDecoder(file)

	for {
		token, err := d.Token()
		if err != nil {
			break
		}

		if start, ok := token.(xml.StartElement); ok && start.Name.Local == "row" {
			err := d.DecodeElement(&user, &start)
			if err != nil {
				return nil, fmt.Errorf("Error while decoding: %w", err)
			}
			if isValidUser(&user, r) {
				result = append(result, user)
			}
		}
	}
	return result, nil
}

func handler(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	token := r.Header.Get("AccessToken")
	if token != serverToken {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	file, err := os.Open("dataset.xml")
	if err != nil {
		log.Fatal("Error while opening file")
	}
	defer file.Close()

	result, err := getQueryResult(file, r)
	fmt.Println(result)
}

func SearchServer() {
	http.HandleFunc("/", handler)
	fmt.Println("starting server at :8080")
	http.ListenAndServe(":8080", nil)
}

func main() {
	go SearchServer()
	sc := SearchClient{
		AccessToken: serverToken,
		URL:         "http://localhost:8080",
	}
	req := SearchRequest{
		Query:      "Boyd Wolf",
		OrderField: "",
		OrderBy:    OrderByAsc,
		Limit:      10,
		Offset:     0,
	}
	resp, err := sc.FindUsers(req)
	fmt.Println(resp, err)
}
