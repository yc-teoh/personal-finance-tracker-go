package models

import "time"

type User struct {
	ID           uint64     `json:"id"`
	Username     string     `json:"username"`
	Password     string     `json:"-"`
	Status       string     `json:"status"`
	AuthToken    *string    `json:"-"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	LastActiveAt *time.Time `json:"last_active_at"`
}

/*
	NOTE:

	`AuthToken and `LastActiveAt` are pointers here because they are nullable,
	which essentially work the same as Ruby/Rails' `nil`. It's just for Go's case,
	they have to be defined explicitly.

	In Go, if no pointer is defined, every empty variable will always be their "negative"
	equivalent (e.g., `""``, `false``, `0``), unlike Ruby/Rails which you get `nil`
	upon initialisation, if nothing gets assigned beforehand.

	Without pointers in this case, we can't tell whether the empty value is never
	set at all, or that is deliberately set as `nil` or equivalent.

	For example, `*string` means "point to a string". In this case, the `AuthToken` either
	points to an actual string somewhere (can be actual strings or ""), or points to
	nothing (i.e., `nil`). In other words, `AuthToken` having `nil` is made possible here.
*/
