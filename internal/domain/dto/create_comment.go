package dto

type CreateCommentRequest struct {
	PostID     int64  `json:"post_id"`
	AuthorName string `json:"author_name"`
	Content    string `json:"content"`
}
