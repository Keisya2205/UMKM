package repository

import (
	"database/sql"
	"errors"
	"log" // Diperlukan untuk logging error SQL
	"UMKM/models" 
)

// Definisikan Interface ProdukRepository
type ProdukRepository interface { 
	GetAllProduk() ([]models.Produk, error)
	GetProdukByID(id int) (models.Produk, error)
	SaveProduk(p models.Produk) (models.Produk, error)
	UpdateProduk(id int, p models.Produk) (models.Produk, error)
	SoftDeleteProduk(id int) error
}

// Struct implementasi nyata (Postgres)
type postgresProdukRepo struct { 
	DB *sql.DB 
}

// Constructor
func NewPostgresProdukRepository(db *sql.DB) ProdukRepository { 
	return &postgresProdukRepo{DB: db}
}

// 1. FIX Kritis: Implementasi GetAllProduk (Membaca data dari PostgreSQL)
func (r *postgresProdukRepo) GetAllProduk() ([]models.Produk, error) {
	// Query harus mencakup SEMUA kolom yang ada di struct models.Produk Anda
	query := `SELECT id, nama_produk, kategori_id, harga, stok, deskripsi, is_active FROM products WHERE is_active = TRUE AND stok > 0`

	rows, err := r.DB.Query(query)
	if err != nil {
		log.Println("SQL GetAllProduk ERROR:", err) 
		return nil, err 
	}
	defer rows.Close()

	var produkList []models.Produk

	for rows.Next() {
		var p models.Produk
		// CRITICAL: Urutan dan tipe data di Scan harus SAMA PERSIS dengan Query SELECT
		if err := rows.Scan(
			&p.ID,
			&p.NamaProduk,
			&p.KategoriID,  // Int
			&p.Harga,
			&p.Stok,
			&p.Deskripsi,   // String
			&p.IsActive,    // Boolean
		); err != nil {
			log.Println("Rows Scan Error:", err) 
			return nil, err 
		}
		produkList = append(produkList, p)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	
	// Mengembalikan list yang terisi data
	return produkList, nil 
}

// 2. Implementasi SaveProduk (Menulis data ke PostgreSQL)
func (r *postgresProdukRepo) SaveProduk(p models.Produk) (models.Produk, error) {
    var lastInsertId int
    
    query := `INSERT INTO products 
                (nama_produk, kategori_id, harga, stok, deskripsi, is_active) 
              VALUES 
                ($1, $2, $3, $4, $5, $6) 
              RETURNING id` // Digunakan untuk mendapatkan ID yang baru dibuat

    err := r.DB.QueryRow(query, 
        p.NamaProduk, p.KategoriID, p.Harga, p.Stok, p.Deskripsi, p.IsActive,
    ).Scan(&lastInsertId)

    if err != nil {
        log.Println("SQL SaveProduk ERROR:", err) 
        return p, err
    }
    p.ID = lastInsertId
    return p, nil
}

// 3. Implementasi GetProdukByID (Baca 1 data)
func (r *postgresProdukRepo) GetProdukByID(id int) (models.Produk, error) { 
    var p models.Produk
    query := `SELECT id, nama_produk, kategori_id, harga, stok, deskripsi, is_active FROM products WHERE id = $1`
    
    err := r.DB.QueryRow(query, id).Scan(
        &p.ID, &p.NamaProduk, &p.KategoriID, &p.Harga, &p.Stok, &p.Deskripsi, &p.IsActive,
    )

    if err != nil {
        if err == sql.ErrNoRows {
            return models.Produk{}, errors.New("produk tidak ditemukan")
        }
        return models.Produk{}, err
    }
    return p, nil
}

// 4. Implementasi UpdateProduk (Update data)
func (r *postgresProdukRepo) UpdateProduk(id int, p models.Produk) (models.Produk, error) { 
    query := `UPDATE products SET nama_produk=$2, kategori_id=$3, harga=$4, stok=$5, deskripsi=$6, is_active=$7 WHERE id=$1`
    
    result, err := r.DB.Exec(query, 
        id, p.NamaProduk, p.KategoriID, p.Harga, p.Stok, p.Deskripsi, p.IsActive,
    )
    if err != nil { return p, err }
    if rows, _ := result.RowsAffected(); rows == 0 { return p, errors.New("produk tidak ditemukan") }
    return p, nil
}

// 5. Implementasi SoftDeleteProduk (Delete logis)
func (r *postgresProdukRepo) SoftDeleteProduk(id int) error { 
    query := `UPDATE products SET is_active=FALSE WHERE id=$1`
    result, err := r.DB.Exec(query, id)
    if err != nil { return err }
    if rows, _ := result.RowsAffected(); rows == 0 { return errors.New("produk tidak ditemukan") }
    return nil
}