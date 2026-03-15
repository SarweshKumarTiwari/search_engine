package models

type PageMetadata struct {
	Url         string   `json:"url"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Keywords    []string `json:"keywords"`
	Links       []string `json:"links"`
}

type SearchResult struct {
	Word  string `form:"word" binding:"required"`
	Limit int    `form:"limit,default=10"`
	Page  int    `form:"page,default=1"`
}
type Response struct {
	Status  string      `json:"status"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}
