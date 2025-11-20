package models

// Perbaikan syntax: Struct User harus dideklarasikan
type User struct { // FIX expected declaration, found 'I' syntax
	ID       int    `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"` 
}