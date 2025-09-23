package entity

import "time"

type TypeUser string

const (
	UserType  TypeUser = "user"
	AdminType TypeUser = "admin"
)

type User struct {
	Id        string   `json:"id"`
	FullName  string   `json:"full_name"`
	Password  string   `json:"password"`
	Email     string   `json:"email"`
	Role      TypeUser `json:"role"`
	CreatedAt time.Time
	UpdatedAt time.Time
}
