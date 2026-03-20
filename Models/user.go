package models

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

type Data struct {
	Name string `json:"name"`
	Role string `json:"role"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type RegisterUser struct {
	Email    string `json:"email"`
	Passcode string `json:"passcode"`
}
