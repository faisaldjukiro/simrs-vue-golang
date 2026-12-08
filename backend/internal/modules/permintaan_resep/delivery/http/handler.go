package permintaanresephttp

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	modul "simrs-backend/internal/modules/permintaan_resep"
	"simrs-backend/internal/shared/httpresponse"
)

type Handler struct {
	layanan *modul.Layanan
}

func NewHandler(layanan *modul.Layanan) *Handler {
	return &Handler{layanan: layanan}
}

func (h *Handler) Register(g *gin.RouterGroup) {
	g.GET("", h.DaftarPermintaan)
	g.GET("/detail/:no_resep", h.DetailPermintaan)
	g.GET("/cari-obat", h.CariObat)
	g.POST("/validasi", h.ValidasiResep)
}

func (h *Handler) DaftarPermintaan(c *gin.Context) {
	f := modul.FilterPermintaan{
		TglMulai:       c.Query("tgl_mulai"),
		TglSelesai:     c.Query("tgl_selesai"),
		KdDokter:       c.Query("kd_dokter"),
		KdPoli:         c.Query("kd_poli"),
		Status:         c.Query("status"),
		JenisPelayanan: c.Query("jenis_pelayanan"),
		Keyword:        c.Query("keyword"),
	}

	daftar, err := h.layanan.DaftarPermintaan(c.Request.Context(), f)
	if err != nil {
		h.error(c, err)
		return
	}

	httpresponse.Success(c, http.StatusOK, daftar)
}

func (h *Handler) DetailPermintaan(c *gin.Context) {
	noResep := c.Param("no_resep")
	detail, err := h.layanan.DetailPermintaan(c.Request.Context(), noResep)
	if err != nil {
		h.error(c, err)
		return
	}

	httpresponse.Success(c, http.StatusOK, detail)
}

func (h *Handler) CariObat(c *gin.Context) {
	q := c.Query("q")
	kdBangsal := c.Query("kd_bangsal")

	hasil, err := h.layanan.CariObat(c.Request.Context(), q, kdBangsal)
	if err != nil {
		h.error(c, err)
		return
	}

	httpresponse.Success(c, http.StatusOK, hasil)
}

func (h *Handler) ValidasiResep(c *gin.Context) {
	var req modul.RequestValidasi
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresponse.Error(c, http.StatusBadRequest, "BAD_REQUEST", "Permintaan tidak valid: data tidak lengkap")
		return
	}

	// Ambil username / kode petugas jika login ada
	if petugas, ok := c.Get("username"); ok && req.Petugas == "" {
		if s, ok := petugas.(string); ok {
			req.Petugas = s
		}
	}

	if err := h.layanan.ValidasiResep(c.Request.Context(), req); err != nil {
		h.error(c, err)
		return
	}

	httpresponse.Success(c, http.StatusOK, gin.H{
		"pesan": "Resep berhasil divalidasi dan obat telah dicatat",
	})
}

func (h *Handler) error(c *gin.Context, err error) {
	switch {
	case errors.Is(err, modul.ErrResepTidakDitemukan):
		httpresponse.Error(c, http.StatusNotFound, "NOT_FOUND", "Resep dokter tidak ditemukan")
	case errors.Is(err, modul.ErrSudahDivalidasi):
		httpresponse.Error(c, http.StatusConflict, "CONFLICT", "Resep sudah pernah divalidasi sebelumnya")
	case errors.Is(err, modul.ErrPasienBPJSTanpaSEP):
		httpresponse.Error(c, http.StatusBadRequest, "SEP_REQUIRED", "Pasien BPJS belum memiliki No. SEP. Validasi tidak dapat dilanjutkan.")
	case errors.Is(err, modul.ErrBillingTerkunci):
		httpresponse.Error(c, http.StatusConflict, "BILLING_LOCKED", "Data billing pasien sudah terverifikasi atau kunjungan dibatalkan")
	default:
		httpresponse.Error(c, http.StatusInternalServerError, "SERVER_ERROR", err.Error())
	}
}
