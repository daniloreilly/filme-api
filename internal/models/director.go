package models

import "gorm.io/gorm"

type Director struct {
	gorm.Model
	Name        string
	Nationality string
	Movies      []Movie
}
