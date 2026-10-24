package catatanpasienhttp

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"simrs-backend/internal/modules/autentikasi"
	"simrs-backend/internal/modules/catatan_pasien"
	"simrs-backend/internal/shared/httpresponse"
)

type Handler struct {
	repositori *catatan_pasien.Repositori
}

func NewHandler(repositori *catatan_pasien.Repositori) *Handler {
	return &Handler{repositori: repositori}
}

func (h *Handler) Register(g *gin.RouterGroup) {
	g.GET("", h.Daftar)
	g.POST("", h.Simpan)
	g.PUT("", h.Ubah)
	g.DELETE("", h.Hapus)
}

type PermintaanSimpan struct {
	NoRkmMedis  string `json:"no_rkm_medis"`
	NoRawat     string `json:"no_rawat"`
	Tanggal     string `json:"tanggal"`
	Jam         string `json:"jam"`
	TanggalLama string `json:"tanggal_lama"`
	JamLama     string `json:"jam_lama"`
	Catatan     string `json:"catatan"`
}

type PermintaanHapus struct {
	NoRkmMedis string `json:"no_rkm_medis"`
	NoRawat    string `json:"no_rawat"`
	Tanggal    string `json:"tanggal"`
	Jam        string `json:"jam"`
}

func (h *Handler) Daftar(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	noRkmMedis := c.Query("no_rkm_medis")
	noRawat := c.Query("no_rawat")

	data, err := h.repositori.Daftar(ctx, noRkmMedis, noRawat)
	if err != nil {
		if errors.Is(err, catatan_pasien.ErrValidasiNoRM) {
			httpresponse.Error(c, http.StatusBadRequest, "BAD_REQUEST", "Nomor rekam medis atau nomor rawat wajib diisi")
			return
		}
		if errors.Is(err, catatan_pasien.ErrPasienTidakAda) {
			httpresponse.Error(c, http.StatusNotFound, "NOT_FOUND", "Data pasien tidak ditemukan")
			return
		}
		httpresponse.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memuat catatan pasien: "+err.Error())
		return
	}

	httpresponse.Success(c, http.StatusOK, data)
}

func (h *Handler) Simpan(c *gin.Context) {
	v, _ := c.Get("authenticated_user")
	u, ok := v.(autentikasi.Pengguna)
	if !ok || u.ID == 0 {
		httpresponse.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "Sesi login tidak valid")
		return
	}

	var req PermintaanSimpan
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresponse.Error(c, http.StatusBadRequest, "BAD_REQUEST", "Format data catatan pasien tidak valid")
		return
	}

	noRkmMedis := req.NoRkmMedis
	if noRkmMedis == "" && req.NoRawat != "" {
		ctxCheck, cancelCheck := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancelCheck()
		data, err := h.repositori.Daftar(ctxCheck, "", req.NoRawat)
		if err == nil {
			noRkmMedis = data.NoRkmMedis
		}
	}

	if noRkmMedis == "" {
		httpresponse.Error(c, http.StatusBadRequest, "BAD_REQUEST", "Nomor rekam medis pasien wajib diisi")
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	item := catatan_pasien.ItemCatatanPasien{
		NoRkmMedis: noRkmMedis,
		Tanggal:    req.Tanggal,
		Jam:        req.Jam,
		Catatan:    req.Catatan,
	}

	if err := h.repositori.Simpan(ctx, item); err != nil {
		if errors.Is(err, catatan_pasien.ErrPasienTidakAda) {
			httpresponse.Error(c, http.StatusNotFound, "NOT_FOUND", "Data pasien tidak ditemukan")
			return
		}
		httpresponse.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menyimpan catatan pasien: "+err.Error())
		return
	}

	httpresponse.Success(c, http.StatusOK, gin.H{
		"pesan":        "Catatan pasien berhasil disimpan",
		"no_rkm_medis": noRkmMedis,
	})
}

func (h *Handler) Ubah(c *gin.Context) {
	v, _ := c.Get("authenticated_user")
	u, ok := v.(autentikasi.Pengguna)
	if !ok || u.ID == 0 {
		httpresponse.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "Sesi login tidak valid")
		return
	}

	var req PermintaanSimpan
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresponse.Error(c, http.StatusBadRequest, "BAD_REQUEST", "Format data catatan pasien tidak valid")
		return
	}

	noRkmMedis := req.NoRkmMedis
	if noRkmMedis == "" && req.NoRawat != "" {
		ctxCheck, cancelCheck := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancelCheck()
		data, err := h.repositori.Daftar(ctxCheck, "", req.NoRawat)
		if err == nil {
			noRkmMedis = data.NoRkmMedis
		}
	}

	if noRkmMedis == "" {
		httpresponse.Error(c, http.StatusBadRequest, "BAD_REQUEST", "Nomor rekam medis pasien wajib diisi")
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	if err := h.repositori.Ubah(ctx, noRkmMedis, req.TanggalLama, req.JamLama, req.Tanggal, req.Jam, req.Catatan); err != nil {
		if errors.Is(err, catatan_pasien.ErrPasienTidakAda) {
			httpresponse.Error(c, http.StatusNotFound, "NOT_FOUND", "Data pasien tidak ditemukan")
			return
		}
		httpresponse.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal memperbarui catatan pasien: "+err.Error())
		return
	}

	httpresponse.Success(c, http.StatusOK, gin.H{
		"pesan":        "Catatan pasien berhasil diperbarui",
		"no_rkm_medis": noRkmMedis,
	})
}

func (h *Handler) Hapus(c *gin.Context) {
	v, _ := c.Get("authenticated_user")
	u, ok := v.(autentikasi.Pengguna)
	if !ok || u.ID == 0 {
		httpresponse.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "Sesi login tidak valid")
		return
	}

	noRkmMedis := c.Query("no_rkm_medis")
	tanggal := c.Query("tanggal")
	jam := c.Query("jam")

	if noRkmMedis == "" || tanggal == "" || jam == "" {
		var req PermintaanHapus
		_ = c.ShouldBindJSON(&req)
		if noRkmMedis == "" {
			noRkmMedis = req.NoRkmMedis
		}
		if tanggal == "" {
			tanggal = req.Tanggal
		}
		if jam == "" {
			jam = req.Jam
		}
		if noRkmMedis == "" && req.NoRawat != "" {
			ctxCheck, cancelCheck := context.WithTimeout(c.Request.Context(), 5*time.Second)
			defer cancelCheck()
			data, err := h.repositori.Daftar(ctxCheck, "", req.NoRawat)
			if err == nil {
				noRkmMedis = data.NoRkmMedis
			}
		}
	}

	if noRkmMedis == "" || tanggal == "" || jam == "" {
		httpresponse.Error(c, http.StatusBadRequest, "BAD_REQUEST", "Nomor rekam medis, tanggal, dan jam catatan wajib diisi")
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	if err := h.repositori.Hapus(ctx, noRkmMedis, tanggal, jam); err != nil {
		if errors.Is(err, catatan_pasien.ErrCatatanTidakAda) {
			httpresponse.Error(c, http.StatusNotFound, "NOT_FOUND", "Catatan pasien tidak ditemukan atau sudah dihapus")
			return
		}
		httpresponse.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Gagal menghapus catatan pasien: "+err.Error())
		return
	}

	httpresponse.Success(c, http.StatusOK, gin.H{
		"pesan":        "Catatan pasien berhasil dihapus",
		"no_rkm_medis": noRkmMedis,
	})
}
