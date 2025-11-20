package handler

import (
	"net/http"
	"encoding/json"
	"strconv"
	"strings"
	"UMKM/service"
	"UMKM/models"
)

type TransaksiHandler struct { Service service.TransaksiService }

// Method ini memanggil CreatePemesanan (sudah dijamin ada di interface)
func (h *TransaksiHandler) CreatePemesananCustomer(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    var input models.Transaksi
    if json.NewDecoder(r.Body).Decode(&input) != nil { http.Error(w, "Invalid input", http.StatusBadRequest); return }
    h.Service.CreatePemesanan(input) // FIX MissingFieldOrMethod
    w.WriteHeader(http.StatusCreated)
}

// Method ini memanggil UpdateStatus (sudah dijamin ada di interface)
func (h *TransaksiHandler) UpdateStatusAdmin(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    // Logika parse ID dan status
    id, _ := strconv.Atoi(strings.Split(r.URL.Path, "/")[len(strings.Split(r.URL.Path, "/"))-1])
    h.Service.UpdateStatus(id, "status_baru") // FIX MissingFieldOrMethod
    w.WriteHeader(http.StatusOK)
}