package main

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
)

var ServerToken = "123"

type UserXML struct {
	Id        int    `xml:"id"`
	FirstName string `xml:"first_name"`
	LastName  string `xml:"last_name"`
	Age       int    `xml:"age"`
	About     string `xml:"about"`

	Gender string `xml:"gender"`
	Name   string `xml:"name"`
}

func getUserName(user *UserXML) string {
	return user.FirstName + " " + user.LastName
}

func isValidUser(user *UserXML, r *http.Request) bool {
	query := r.FormValue("query")

	if strings.Contains(getUserName(user), query) || strings.Contains(user.About, query) {
		user.Name = getUserName(user)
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

func sortUsers(users []UserXML, r *http.Request) []UserXML {
	orderField := r.FormValue("order_field")
	orderBy := r.FormValue("order_by")

	if orderBy != "0" {
		slices.SortFunc(users, func(userA UserXML, userB UserXML) int {
			if orderField == "Id" || orderField == "Age" {
				var a, b int

				if orderField == "Id" {
					a, b = userA.Id, userB.Id
				} else {
					a, b = userA.Age, userB.Age
				}

				if orderBy == "1" {
					return b - a
				} else {
					return a - b
				}
			} else {
				a, b := getUserName(&userA), getUserName(&userB)
				if orderBy == "1" {
					return strings.Compare(b, a)
				} else {
					return strings.Compare(a, b)
				}
			}
		})
	}

	return users
}

func getPage(users []UserXML, r *http.Request) ([]UserXML, error) {
	limit, _ := strconv.Atoi(r.FormValue("limit"))

	offset, _ := strconv.Atoi(r.FormValue("offset"))

	if offset < 0 || offset > len(users) {
		return nil, fmt.Errorf("Invalid offset size")
	}

	if limit == 0 || limit > len(users)-offset {
		limit = len(users) - offset
	}

	if offset+limit > len(users) {
		return nil, fmt.Errorf("Invalid offset and range combination")
	}

	return users[offset : offset+limit], nil
}

func SearchServer(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	token := r.Header.Get("AccessToken")
	if token != ServerToken {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	file, err := os.Open("dataset.xml")
	if err != nil {
		log.Fatal("Error while opening file")
	}
	defer file.Close()

	result, err := getQueryResult(file, r)
	if err != nil {
		log.Fatal("getQueryResult error: ", err)
	}
	result = sortUsers(result, r)
	result, err = getPage(result, r)
	if err != nil {
		log.Fatal("getPage error: ", err)
	}

	data, err := json.Marshal(result)
	if err != nil {
		log.Fatal("error while marshalling: ", err)
	}
	w.Write(data)
}

func StartServer() {
	http.HandleFunc("/", SearchServer)
	fmt.Println("starting server at :8080")
	http.ListenAndServe(":8080", nil)
}

// func main() {
// 	SearchServer()
// 	sc := SearchClient{
// 		AccessToken: serverToken,
// 		URL:         "http://localhost:8080",
// 	}
// 	req := SearchRequest{
// 		Query:      "Boyd Wolf",
// 		OrderField: "",
// 		OrderBy:    OrderByAsc,
// 		Limit:      10,
// 		Offset:     0,
// 	}
// 	resp, err := sc.FindUsers(req)
// 	fmt.Println("response", resp, err)
// }
