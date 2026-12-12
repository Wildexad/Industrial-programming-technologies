package dto

type CreateNoteReq struct {
	Title   string `json:"title" example:"Первая заметка"`
	Content string `json:"content" example:"Это тест"`
}

type UpdateNoteReq struct {
	Title   *string `json:"title,omitempty" example:"Обновлённая"`
	Content *string `json:"content,omitempty" example:"Обновлённый контент"`
}
