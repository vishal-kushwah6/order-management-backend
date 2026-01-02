package dto

import "time"

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"massage"`
	Data    interface{} `json:"data"`
}

type ErrorResponse struct {
	Success bool        `json:"success"`
	Error   string      `json:"error"`
	Data    interface{} `json:"data"`
}

type RegisterResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

type PaginatedResponse struct {
	Success    bool        `json:"success"`
	NextCursur string      `json:"cursur"`
	Data       interface{} `json:"data"`
}
