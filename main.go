package main

import (
	"fmt"
	"log"
	"net/http"
	
	"UMKM/db" 
	"UMKM/handler" 
	"UMKM/repository"
	"UMKM/service"
)

func main() {
	fmt.Println("Starting API Server on :8080...")

	// 1. Inisialisasi Database
	db.InitDB() 
	
	// 2. Inisialisasi Repository dengan koneksi DB nyata (*sql.DB)
	produkRepo := repository.NewPostgresProdukRepository(db.DB)
	transaksiRepo := repository.NewPostgresTransaksiRepository(db.DB) 

	// 3. Inisialisasi Service (Logika PF)
	produkService := service.NewProdukService(produkRepo)
	transaksiService := service.NewTransaksiService(transaksiRepo, produkRepo) 

	// 4. Inisialisasi Handler (First-Class Function)
	produkHandler := handler.ProdukHandler{Service: produkService}
	transaksiHandler := handler.TransaksiHandler{Service: transaksiService} 

	// 5. Routing
	http.HandleFunc("/api/v1/customer/produk", produkHandler.GetCustomerProduk) 
	http.HandleFunc("/api/v1/admin/produk", produkHandler.AddProdukAdmin) 
	http.HandleFunc("/api/v1/customer/transaksi", transaksiHandler.CreatePemesananCustomer) 
	http.HandleFunc("/api/v1/admin/transaksi/", transaksiHandler.UpdateStatusAdmin) 

	log.Fatal(http.ListenAndServe(":8080", nil)) 
}