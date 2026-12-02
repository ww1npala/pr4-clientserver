package handler

import (
	"deviceregistry/internal/domain"
	"deviceregistry/internal/repository"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/go-chi/chi/v5"
)

type DeviceHandler struct {
	repo  repository.DeviceRepository
	idSeq atomic.Int64
}

func NewDeviceHandler(repo repository.DeviceRepository) *DeviceHandler {
	return &DeviceHandler{repo: repo}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func (h *DeviceHandler) ListDevices(w http.ResponseWriter, r *http.Request) {
	devices := h.repo.GetAll()
	writeJSON(w, http.StatusOK, devices)
}

func (h *DeviceHandler) CreateDevice(w http.ResponseWriter, r *http.Request) {
	var req domain.Device
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON payload"})
		return
	}

	if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.IPAddress) == "" || strings.TrimSpace(req.Type) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "fields name, ip_address, and type are required"})
		return
	}

	if strings.TrimSpace(req.Status) == "" {
		req.Status = "offline"
	}

	req.ID = fmt.Sprintf("dev-%03d", h.idSeq.Add(1))
	req.UpdatedAt = time.Now()

	if err := h.repo.Create(req); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create device"})
		return
	}

	writeJSON(w, http.StatusCreated, req)
}

func (h *DeviceHandler) GetDevice(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	device, exists := h.repo.GetByID(id)
	if !exists {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "device not found"})
		return
	}
	writeJSON(w, http.StatusOK, device)
}

func (h *DeviceHandler) UpdateDevice(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req domain.Device
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON payload"})
		return
	}

	if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.IPAddress) == "" || strings.TrimSpace(req.Type) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "fields name, ip_address, and type are required"})
		return
	}

	if strings.TrimSpace(req.Status) == "" {
		req.Status = "offline"
	}

	req.ID = id
	req.UpdatedAt = time.Now()

	if !h.repo.Update(id, req) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "device not found"})
		return
	}

	writeJSON(w, http.StatusOK, req)
}

func (h *DeviceHandler) DeleteDevice(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !h.repo.Delete(id) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "device not found"})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
