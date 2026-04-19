package models

import "time"

type Schedule struct {
	ID        int64
	Date      time.Time
	GroupId   int
	Number    int
	Subgroup  int
	Subject   string
	Cabinet   string
	Teacher   string
	UpdatedAt time.Time
}

type Group struct {
	ID         int
	Name       string
	LinkNumber int
}
