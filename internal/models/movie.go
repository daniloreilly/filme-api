package models

import "gorm.io/gorm"

type Movie struct {
	gorm.Model
	Title       string `json:"Title"`
	ReleaseYear int    `json:"ReleaseYear"`
	Description string `json:"Description"`
	Duration    int    `json:"Duration"`
	Genre       string `json:"Genre"`
	Nationality string `json:"Nationality"`
	DirectorID  uint   `json:"DirectorID"`
	Director    Director
}
