package models

type Response struct {
	Message string `json:"message"`
	Status  int    `json:"status"`
}

type TopQuery struct {
	Query string `json:"query"`
	Score int    `json:"score"`
}

type SearchRequest struct {
	Query string `json:"query"`
}
