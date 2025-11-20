package models
import "time"
type Transaksi struct {
	ID          int       `json:"id"`
	CustomerID  int       `json:"customer_id"`
	ProdukID    int       `json:"produk_id"`
	JumlahBeli  int       `json:"jumlah_beli"`
	TotalHarga  int       `json:"total_harga"`
	Status      string    `json:"status"`
	TanggalPesan time.Time `json:"tanggal_pesan"`
}