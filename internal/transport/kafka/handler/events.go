package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/segmentio/kafka-go"
)

// HandlePostCreated обработчик события создания поста
func (h *EventHandler) HandlePostCreated(ctx context.Context, msg kafka.Message) error {
	var data struct {
		PostID   int64  `json:"post_id"`
		Title    string `json:"title"`
		AuthorID int64  `json:"author_id"`
	}

	err := json.Unmarshal(msg.Value, &data)
	if err != nil {
		return fmt.Errorf("handlePostCreated unmarshal: %w", err)
	}

	slog.InfoContext(ctx, "обработано событие создания поста",
		"post_id", data.PostID,
		"title", data.Title,
		"author_id", data.AuthorID,
	)

	return nil
}

// HandlePostUpdated обработчик события обновления поста
func (h *EventHandler) HandlePostUpdated(ctx context.Context, msg kafka.Message) error {
	var data struct {
		PostID int64  `json:"post_id"`
		Title  string `json:"title"`
	}

	err := json.Unmarshal(msg.Value, &data)
	if err != nil {
		return fmt.Errorf("handlePostUpdated unmarshal: %w", err)
	}

	slog.InfoContext(ctx, "обработано событие обновления поста",
		"post_id", data.PostID,
		"title", data.Title,
	)

	return nil
}

// HandleCommentCreated обработчик события создания комментария
func (h *EventHandler) HandleCommentCreated(ctx context.Context, msg kafka.Message) error {
	var data struct {
		CommentID  int64  `json:"comment_id"`
		PostID     int64  `json:"post_id"`
		AuthorName string `json:"author_name"`
	}

	err := json.Unmarshal(msg.Value, &data)
	if err != nil {
		return fmt.Errorf("handleCommentCreated unmarshal: %w", err)
	}

	slog.InfoContext(ctx, "обработано событие создания комментария",
		"comment_id", data.CommentID,
		"post_id", data.PostID,
		"author_name", data.AuthorName,
	)

	return nil
}
