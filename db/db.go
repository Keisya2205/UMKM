package db

import (
	"database/sql"
	"fmt"
	"log"    
	
	_ "github.com/lib/pq" 
)

var DB *sql.DB

func InitDB() {
	// Ganti dengan kredensial PostgreSQL Anda yang sebenarnya
	connStr := "user=postgres password=keisyacantik22 dbname=umkm_jember sslmode=disable"
	
	var err error
	DB, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Gagal terhubung ke database:", err)
	}

	err = DB.Ping()
	if err != nil {
		log.Fatal("Database tidak merespons:", err)
	}
	fmt.Println("Database PostgreSQL berhasil terhubung.")
}