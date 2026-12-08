package main

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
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

func throwError(w http.ResponseWriter, statusCode int, errorMessage string) {
	w.WriteHeader(statusCode)
	w.Write([]byte(errorMessage))
}

func throwSearchErrorResponse(w http.ResponseWriter, statusCode int, errorMessage string) {
	w.WriteHeader(statusCode)
	jsonError, _ := json.Marshal(SearchErrorResponse{Error: errorMessage})
	w.Write([]byte(jsonError))
}

func getUserName(user *UserXML) string {
	return user.FirstName + " " + user.LastName
}

func isValidUser(user *UserXML, query string) bool {
	if strings.Contains(user.Name, query) || strings.Contains(user.About, query) {
		return true
	}

	return false
}

func GetQueryUsers(query string) ([]UserXML, error) {
	var user UserXML
	var result = make([]UserXML, 0, 35)

	file, err := os.Open("dataset.xml")
	if err != nil {
		return nil, fmt.Errorf("Error while opening file")
	}
	defer file.Close()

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
			user.Name = getUserName(&user)
			if isValidUser(&user, query) {
				result = append(result, user)
			}
		}
	}
	return result, nil
}

func sortUsers(users []UserXML, r *http.Request) ([]UserXML, error) {
	orderField := r.FormValue("order_field")
	orderBy := r.FormValue("order_by")

	if orderField != "Id" && orderField != "Age" && orderField != "Name" && orderField != "" {
		return nil, fmt.Errorf("ErrorBadOrderField")
	}

	if orderBy != "0" && orderBy != "-1" && orderBy != "1" && orderBy != "" {
		return nil, fmt.Errorf("ErrorBadOrderBy")
	}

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

	return users, nil
}

func getPage(users []UserXML, r *http.Request) ([]UserXML, error) {
	limit, _ := strconv.Atoi(r.FormValue("limit"))

	offset, _ := strconv.Atoi(r.FormValue("offset"))

	if offset < 0 || offset > len(users) {
		return nil, fmt.Errorf("Invalid offset size")
	}

	if limit <= 0 || limit > len(users)-offset {
		limit = len(users) - offset
	}

	if offset+limit > len(users) {
		return nil, fmt.Errorf("Invalid offset and limit range combination")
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

	query := r.FormValue("query")
	result, err := GetQueryUsers(query)
	if err != nil {
		throwError(w, http.StatusInternalServerError, fmt.Sprintln("getQueryResult error: ", err))
		return
	}

	result, err = sortUsers(result, r)
	if err != nil {
		throwSearchErrorResponse(w, http.StatusBadRequest, fmt.Sprint(err))
		return
	}

	result, err = getPage(result, r)
	if err != nil {
		throwError(w, http.StatusBadRequest, fmt.Sprintln("getPage error: ", err))
		return
	}

	data, err := json.Marshal(result)
	if err != nil {
		throwError(w, http.StatusInternalServerError, fmt.Sprintln("error while marshalling", err))
		return
	}

	w.Write(data)
}

func TimeoutServer(w http.ResponseWriter, r *http.Request) {
	time.Sleep(2 * time.Second)
}

func ServerWithInternalError(w http.ResponseWriter, r *http.Request) {
	throwError(w, http.StatusInternalServerError, fmt.Sprintln("Internal error"))
}

func ServerWithWrongResponse(w http.ResponseWriter, r *http.Request) {
	wrongResultJSON, _ := json.Marshal("wrong result json")
	w.Write([]byte(wrongResultJSON))
}

func StartServer() {
	srv := &http.Server{
		Addr:    ":8080",
		Handler: http.HandlerFunc(SearchServer),
	}
	fmt.Println("starting server at :8080")
	srv.ListenAndServe()
}
