package models
type Produk struct {
	ID          int    `json:"id"`
	NamaProduk  string `json:"nama_produk"`
	KategoriID  int    `json:"kategori_id"`
	Harga       int    `json:"harga"`
	Stok        int    `json:"stok"`
	Deskripsi   string `json:"deskripsi"`
	IsActive    bool   `json:"is_active"`
}