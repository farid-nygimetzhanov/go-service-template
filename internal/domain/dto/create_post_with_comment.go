package dto

// CreatePostWithCommentRequest — запрос на создание поста с первым комментарием
type CreatePostWithCommentRequest struct {
	Title          string `json:"title"`
	Content        string `json:"content"`
	AuthorID       int64  `json:"author_id"`
	Status         string `json:"status"`
	CommentAuthor  string `json:"comment_author"`
	CommentContent string `json:"comment_content"`
}
