package main

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

type TestCase struct {
	ID      string
	SC      *SearchClient
	Request *SearchRequest
	Result  *SearchResponse
	IsError bool
}

func convertUsers(usersXML []UserXML) []User {
	allUsers := make([]User, len(usersXML))

	for i, user := range usersXML {
		allUsers[i].Id = user.Id
		allUsers[i].Name = user.Name
		allUsers[i].Age = user.Age
		allUsers[i].About = user.About
		allUsers[i].Gender = user.Gender
	}

	return allUsers
}

func TestFindUsers(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(SearchServer))
	sc := SearchClient{
		AccessToken: ServerToken,
		URL:         ts.URL,
	}
	allUsersXML, _ := GetQueryUsers("")
	allUsers := convertUsers(allUsersXML)

	cases := []TestCase{
		{
			ID: "wrong access token",
			SC: &SearchClient{
				AccessToken: "wrong access token",
				URL:         ts.URL,
			},
			Request: &SearchRequest{},
			Result:  nil,
			IsError: true,
		},
		{
			ID: "default",
			SC: &sc,
			Request: &SearchRequest{
				Query: "Boyd Wolf",
				Limit: 10, // при лимите 0 ломается
			},
			Result: &SearchResponse{
				Users: []User{{
					Id:     0,
					Name:   "Boyd Wolf",
					Age:    22,
					About:  "Nulla cillum enim voluptate consequat laborum esse excepteur occaecat commodo nostrud excepteur ut cupidatat. Occaecat minim incididunt ut proident ad sint nostrud ad laborum sint pariatur. Ut nulla commodo dolore officia. Consequat anim eiusmod amet commodo eiusmod deserunt culpa. Ea sit dolore nostrud cillum proident nisi mollit est Lorem pariatur. Lorem aute officia deserunt dolor nisi aliqua consequat nulla nostrud ipsum irure id deserunt dolore. Minim reprehenderit nulla exercitation labore ipsum.\n",
					Gender: "male",
				}},
			},
			IsError: false,
		},
		{
			ID: "negative limit",
			SC: &sc,
			Request: &SearchRequest{
				Limit: -5,
			},
			Result:  nil,
			IsError: true,
		},
		{
			ID: "negative offset",
			SC: &sc,
			Request: &SearchRequest{
				Offset: -5,
			},
			Result:  nil,
			IsError: true,
		},
		{
			ID: "huge limit",
			SC: &sc,
			Request: &SearchRequest{
				Limit: 45,
			},
			Result: &SearchResponse{
				Users:    allUsers[0:25],
				NextPage: true,
			},
			IsError: false,
		},
	}

	for caseNumber, item := range cases {
		resp, err := item.SC.FindUsers(*item.Request)
		if item.IsError && err == nil {
			t.Errorf("[%d] wrong result, expected error, got no error", caseNumber)
		} else if !reflect.DeepEqual(item.Result, resp) {
			t.Errorf("[%d] wrong result, expected %#v, got %#v", caseNumber, item.Result, resp)
		}
	}
}
