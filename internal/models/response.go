package models

type APIResponse struct {
	Success bool `json:"success"`
	Message string `json:"message"`
	Data interface{} `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
}

type AuthResponse struct {
    Token string `json:"token"`
    User  *User  `json:"user"`
}

type PaginatedResponse struct {
    Data       interface{} `json:"data"`
    Page       int         `json:"page"`
    Limit      int         `json:"limit"`
    TotalCount int64       `json:"total_count"`
    TotalPages int         `json:"total_pages"`
}

