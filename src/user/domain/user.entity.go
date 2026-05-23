package domain

import "time"

type User struct {
	ID 				string
	Nickname	 	string
	Email 			string
	Password		string
	Salt			string
	CreatedAt		time.Time
}
