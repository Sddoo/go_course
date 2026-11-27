package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
)

// dataset, err := io.ReadAll(file)
// if err != nil {
// 	log.Fatal("Error while reading file")
// }

// var users UsersXML
// xml.Unmarshal(dataset, &users)
// fmt.Println(users)

var serverToken = "123"

type UserXML struct {
	Id        int    `xml:"id"`
	FirstName string `xml:"first_name"`
	LastName  string `xml:"last_name"`
	Age       int    `xml:"age"`
	About     string `xml:"about"`
}

type UsersXML struct {
	Users []UserXML `xml:"row"`
}

func isValidUser(user *UserXML, form url.Values) bool {

}

func getQueryResult(file io.Reader, form url.Values) ([]UserXML, error) {
	var user UserXML
	var result = make([]UserXML, 0, 35)
	d := xml.NewDecoder(file)

	for {
		token, err := d.Token()
		if err != nil {
			break
		}
		start, ok := token.(xml.StartElement)
		if !ok || start.Name.Local != "row" {
			return nil, fmt.Errorf("Invalid token: %w", err)
		}
		err = d.DecodeElement(&user, &start)
		if err != nil {
			return nil, fmt.Errorf("Error while decoding: %w", err)
		}

		if isValidUser(&user, form) {
			result = append(result, user)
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
	r.ParseForm()

	file, err := os.Open("dataset.xml")
	if err != nil {
		log.Fatal("Error while opening file")
	}
	defer file.Close()

	result, err := getQueryResult(file, r.Form)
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
		Query:      "test",
		OrderField: "",
		OrderBy:    OrderByAsc,
		Limit:      10,
		Offset:     0,
	}
	resp, err := sc.FindUsers(req)
	fmt.Println(resp, err)
}
