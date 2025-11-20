package models

// Perbaikan syntax: Struct Kategori harus dideklarasikan di sini
type Kategori struct { // FIX expected declaration, found 'I' syntax
	ID   int    `json:"id"`
	Nama string `json:"nama"`
}