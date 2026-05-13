package articles

type Article struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
}

type ArticleListItem struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type UpdateArticle struct{
	Title       *string `json:"title"`
	Description *string `json:"description,omitempty"`
}
