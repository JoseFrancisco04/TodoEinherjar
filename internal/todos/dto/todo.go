package dto

import (
	"time"

	"github.com/JoseFrancisco04/internal/todos/model"
)

type CreateTodo struct {
	Title   string `json:"title" validate:"required,min=1,max=140"`
	Content string `json:"content" validate:"required"`
}

func (r CreateTodo) ToModel() model.Todo{
	return model.Todo{
		Title:   r.Title,
		Content: r.Content,
	}
}

type UpdateTodo struct {
	Title   string `json:"title" validate:"required,min=1,max=140"`
	Content string `json:"content" validate:"required"`
	Done    bool   `json:"done"`
}

func (r UpdateTodo) ToModel(id string) model.Todo {

	return model.Todo{
		ID:      id,
		Title:   r.Title,
		Content: r.Content,
		Done:    r.Done,
	}

}

type Todo struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	UserID    string    `json:"user_id"`
}

func FromTodo(t model.Todo) Todo {
	return Todo{
		ID:        t.ID,
		Title:     t.Title,
		Done:      t.Done,
		Content:   t.Content,
		CreatedAt: t.CreatedAt,
		UpdatedAt: t.UpdateAt,
		UserID:    t.UserID,
	}
}

type TodoList struct {
	Todos []Todo `json:"todos"`
	Count int    `json:"count"`
}

func FromTodos(ts []model.Todo) TodoList {

	todos := make([]Todo, 0, len(ts))

	for _, t := range ts {
		todos = append(todos, FromTodo(t))
	}

	return TodoList{
		Todos: todos,
		Count: len(todos),
	}
}
