package main

import "fmt"

type Comment struct {
	Author string
	Body   string
	Slug   string
	ID     int
}

func NewComment() *Comment {
	return &Comment{
		Author: "Vlad",
	}
}

func main() {
	cmt := new(Comment)
	fmt.Printf("%+v\n", cmt)

	cmt = NewComment()
	fmt.Printf("%+v\n", cmt)
}
