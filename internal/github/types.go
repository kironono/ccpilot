package github

import "time"

type Author struct {
	Login string `json:"login"`
}

type Issue struct {
	Number    int       `json:"number"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	URL       string    `json:"url"`
	State     string    `json:"state"`
	Labels    []Label   `json:"labels"`
	Author    Author    `json:"author"`
	CreatedAt time.Time `json:"createdAt"`
}

type Label struct {
	Name string `json:"name"`
}

type PullRequest struct {
	Number int    `json:"number"`
	URL    string `json:"url"`
	Title  string `json:"title"`
}
