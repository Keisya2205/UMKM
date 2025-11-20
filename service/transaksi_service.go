package service

import (
	"errors" // FIX: Sekarang digunakan
	"time"
	"UMKM/models" 
	"UMKM/repository"
	"UMKM/utils"
)

type TransaksiService interface { 
	CreatePemesanan(t models.Transaksi) utils.Result[models.Transaksi] 
	UpdateStatus(id int, status string) utils.Result[models.Transaksi] 
}

type transaksiServiceImpl struct { 
	repoTrans repository.TransaksiRepository 
	repoProduk repository.ProdukRepository
}
func NewTransaksiService(repoTrans repository.TransaksiRepository, repoProduk repository.ProdukRepository) TransaksiService {
	return &transaksiServiceImpl{repoTrans: repoTrans, repoProduk: repoProduk} 
}

// Implementasi Method CreatePemesanan (Menggunakan errors.New())
func (s *transaksiServiceImpl) CreatePemesanan(t models.Transaksi) utils.Result[models.Transaksi] {
    
    // 1. Validasi Jumlah Beli (FIX UnusedImport)
    if t.JumlahBeli <= 0 { 
        // Menggunakan errors.New()
        return utils.NewFailure[models.Transaksi](errors.New("jumlah beli harus lebih dari nol"))
    }
    
    t.TanggalPesan = time.Now()
    
    // Side Effect: Simpan ke DB
    s.repoTrans.SaveTransaksi(t)
    
    return utils.NewSuccess(t)
}

// Implementasi Method UpdateStatus (Menggunakan errors.New())
func (s *transaksiServiceImpl) UpdateStatus(id int, status string) utils.Result[models.Transaksi] {
    
    // 1. Validasi Status Baru (FIX UnusedImport)
    if status == "" {
        // Menggunakan errors.New()
        return utils.NewFailure[models.Transaksi](errors.New("status tidak boleh kosong")) 
    }
    
    // Side Effect: Update ke DB
    s.repoTrans.UpdateStatus(id, status)
    
    return utils.NewSuccess(models.Transaksi{})
}