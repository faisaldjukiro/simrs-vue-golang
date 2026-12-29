package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type EKlaim struct {
	BaseURL           string
	WSURL             string
	Key               string
	KodeTarif         string
	CoderNIK          string
	Mode              string
	IzinkanProduction bool
	HostDevelopment   []string
	Timeout           time.Duration
	Retry             int
}

func EKlaimConfig() (EKlaim, error) {
	timeout, err := eklaimTimeout()
	if err != nil {
		return EKlaim{}, err
	}

	retry, err := strconv.Atoi(valueOrDefault("EKLAIM_RETRY", valueOrDefault("EKLAM_RETRY", "3")))
	if err != nil || retry < 0 {
		return EKlaim{}, fmt.Errorf("EKLAIM_RETRY harus berupa angka positif")
	}

	mode := strings.ToLower(valueOrDefault("EKLAIM_MODE", "development"))
	if mode != "development" && mode != "production" {
		return EKlaim{}, fmt.Errorf("EKLAIM_MODE hanya boleh development atau production")
	}

	return EKlaim{
		BaseURL:           valueOrDefault("EKLAIM_BASE_URL", valueOrDefault("EKLAM_BASE_URL", "https://api-eklaim.kemkes.go.id")),
		WSURL:             strings.TrimSpace(os.Getenv("INACBG_URL_WS")),
		Key:               firstFilled("INACBG_KEY", "INACBGKEY", "EKLAIM_INACBG_KEY"),
		KodeTarif:         valueOrDefault("INACBG_KELAS", "BP"),
		CoderNIK:          firstFilled("INACBG_CODER_NIK", "CODER_NIK"),
		Mode:              mode,
		IzinkanProduction: strings.EqualFold(valueOrDefault("EKLAIM_ALLOW_PRODUCTION", "no"), "yes"),
		HostDevelopment:   daftarHost(valueOrDefault("EKLAIM_DEVELOPMENT_HOSTS", "")),
		Timeout:           timeout,
		Retry:             retry,
	}, nil
}

func (c EKlaim) ValidasiTarget() error {
	alamat, err := url.Parse(strings.TrimSpace(c.WSURL))
	if err != nil || alamat.Scheme == "" || alamat.Hostname() == "" {
		return fmt.Errorf("INACBG_URL_WS bukan URL yang valid")
	}
	if c.Mode == "production" {
		if !c.IzinkanProduction {
			return fmt.Errorf("target E-Klaim production diblokir; set EKLAIM_ALLOW_PRODUCTION=yes hanya pada server production")
		}
		return nil
	}
	host := strings.ToLower(alamat.Hostname())
	for _, diizinkan := range c.HostDevelopment {
		if host == diizinkan {
			return nil
		}
	}
	ip := net.ParseIP(host)
	if host == "localhost" || (ip != nil && (ip.IsLoopback() || ip.IsPrivate())) {
		return nil
	}
	return fmt.Errorf("mode development hanya boleh menuju localhost, IP private, atau EKLAIM_DEVELOPMENT_HOSTS; target %s diblokir", host)
}

func daftarHost(raw string) []string {
	hasil := make([]string, 0)
	for _, host := range strings.Split(raw, ",") {
		if host = strings.ToLower(strings.TrimSpace(host)); host != "" {
			hasil = append(hasil, host)
		}
	}
	return hasil
}

func (c EKlaim) WSEnabled() bool {
	return strings.TrimSpace(c.WSURL) != "" && strings.TrimSpace(c.Key) != ""
}

func eklaimTimeout() (time.Duration, error) {
	raw := valueOrDefault("EKLAIM_TIMEOUT", valueOrDefault("EKLAM_TIMEOUT", "60"))
	if durasi, err := time.ParseDuration(raw); err == nil && durasi > 0 {
		return durasi, nil
	}

	detik, err := strconv.Atoi(raw)
	if err != nil || detik <= 0 {
		return 0, fmt.Errorf("EKLAIM_TIMEOUT harus berupa durasi positif, contoh 60 atau 60s")
	}
	return time.Duration(detik) * time.Second, nil
}

func firstFilled(keys ...string) string {
	for _, key := range keys {
		if value := strings.TrimSpace(os.Getenv(key)); value != "" {
			return value
		}
	}
	return ""
}
