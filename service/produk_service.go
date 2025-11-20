package service

import (
	"errors"
	"UMKM/models" 
	"UMKM/repository"
	"UMKM/utils" 
)

type ProdukService interface { 
	GetActiveProductsForCustomer() ([]models.Produk, error) 
	ValidateAndSave(p models.Produk) utils.Result[models.Produk]
}
type produkServiceImpl struct { repo repository.ProdukRepository }
func NewProdukService(repo repository.ProdukRepository) ProdukService { return &produkServiceImpl{repo: repo} }

// Implementasi Method (Stub)
func (s *produkServiceImpl) GetActiveProductsForCustomer() ([]models.Produk, error) { return nil, nil }
func (s *produkServiceImpl) ValidateAndSave(p models.Produk) utils.Result[models.Produk] { 
    if p.NamaProduk == "" { return utils.NewFailure[models.Produk](errors.New("nama wajib diisi")) }
    saved, _ := s.repo.SaveProduk(p)
    return utils.NewSuccess(saved)
}