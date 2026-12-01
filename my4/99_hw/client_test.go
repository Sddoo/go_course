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

func TestFindUsers(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(SearchServer))
	sc := SearchClient{
		AccessToken: ServerToken,
		URL:         ts.URL,
	}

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
				Query:      "Boyd Wolf",
				OrderField: "",
				OrderBy:    OrderByAsc,
				Limit:      10,
				Offset:     0,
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
