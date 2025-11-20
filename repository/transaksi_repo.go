package repository

import (
	"database/sql"
	"errors"
	"UMKM/models"
)

type TransaksiRepository interface { 
	SaveTransaksi(t models.Transaksi) (models.Transaksi, error)
	GetTransaksiByID(id int) (models.Transaksi, error)
	UpdateStatus(id int, status string) (models.Transaksi, error)
}

type postgresTransaksiRepo struct { DB *sql.DB } // Struct Implementasi Nyata
func NewPostgresTransaksiRepository(db *sql.DB) TransaksiRepository { // Constructor
	return &postgresTransaksiRepo{DB: db}
}

// Implementasi Method (Stub SQL)
func (r *postgresTransaksiRepo) SaveTransaksi(t models.Transaksi) (models.Transaksi, error) { return t, nil }
func (r *postgresTransaksiRepo) GetTransaksiByID(id int) (models.Transaksi, error) { return models.Transaksi{}, errors.New("implementasi SQL dibutuhkan") }
func (r *postgresTransaksiRepo) UpdateStatus(id int, status string) (models.Transaksi, error) { return models.Transaksi{}, nil }