package permintaan_resep

import (
	"context"
	"strings"
	"time"
)

type Layanan struct {
	repo *Repositori
}

func NewLayanan(repo *Repositori) *Layanan {
	return &Layanan{repo: repo}
}

func (l *Layanan) DaftarPermintaan(ctx context.Context, f FilterPermintaan) ([]ItemPermintaanResep, error) {
	if f.TglMulai == "" {
		f.TglMulai = time.Now().Format("2006-01-02")
	}
	if f.TglSelesai == "" {
		f.TglSelesai = time.Now().Format("2006-01-02")
	}
	return l.repo.DaftarPermintaan(ctx, f)
}

func (l *Layanan) DetailPermintaan(ctx context.Context, noResep string) (*DetailPermintaanResep, error) {
	noResep = strings.TrimSpace(noResep)
	if noResep == "" {
		return nil, ErrResepTidakDitemukan
	}
	return l.repo.DetailPermintaan(ctx, noResep)
}

func (l *Layanan) CariObat(ctx context.Context, q, kdBangsal, posisi, kdPoli string) ([]ObatItem, error) {
	if len(strings.TrimSpace(q)) < 2 {
		return []ObatItem{}, nil
	}
	return l.repo.CariObat(ctx, q, kdBangsal, posisi, kdPoli)
}

func (l *Layanan) ValidasiResep(ctx context.Context, req RequestValidasi) error {
	req.NoResep = strings.TrimSpace(req.NoResep)
	req.NoRawat = strings.TrimSpace(req.NoRawat)
	if req.NoResep == "" || req.NoRawat == "" {
		return ErrResepTidakDitemukan
	}
	return l.repo.ValidasiResep(ctx, req)
}
