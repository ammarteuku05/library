package entity

import (
	"time"
)

type Books struct {
	ID                string    `json:"id" gorm:"primaryKey"`
	Status            string    `json:"status"`
	Title             string    `json:"title"`
	YearOfPublication int       `json:"year_of_publication"`
	ISBN              string    `json:"isbn"`
	Description       string    `json:"description"`
	Genre             string    `json:"genre"`
	Pages             int       `json:"pages"`
	Language          string    `json:"language"`
	Publisher         string    `json:"publisher"`
	Amount            int       `json:"amount"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
	DeletedAt         *int      `json:"-"`
}

const (
	StatusBookActive   = "active"
	StatusBookDeactive = "deactive"
)
