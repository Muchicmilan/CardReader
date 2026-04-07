package models

import "time"

type Reading struct {
	Timestamp time.Time `json:"time"`
	Keycode   string    `json:"keycode"`
	Mac       string    `json:"mac"`
	Succeeded bool      `json:"succeeded"`
}

type User struct {
	Name    string `json:"name"`
	Keycode string `json:"keycode"`
	//Mac      string `json:"mac"`
	IsActive bool `json:"succeeded"`
}
