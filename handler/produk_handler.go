package handler

import (
	"net/http"
	"encoding/json"
	"UMKM/service"
	"UMKM/models"
)

type ProdukHandler struct { Service service.ProdukService }

// Method ini memanggil GetActiveProductsForCustomer (sudah dijamin ada di interface)
func (h *ProdukHandler) GetCustomerProduk(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    list, _ := h.Service.GetActiveProductsForCustomer() // FIX MissingFieldOrMethod
    json.NewEncoder(w).Encode(list)
}

// Method ini memanggil ValidateAndSave (sudah dijamin ada di interface)
func (h *ProdukHandler) AddProdukAdmin(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    var input models.Produk
    if json.NewDecoder(r.Body).Decode(&input) != nil { http.Error(w, "Invalid input", http.StatusBadRequest); return }
    h.Service.ValidateAndSave(input) // FIX MissingFieldOrMethod
    w.WriteHeader(http.StatusCreated)
}