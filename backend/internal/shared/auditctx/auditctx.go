package auditctx

import (
	"context"
	"strings"
)

type contextKey int

const keyUsere contextKey = iota

// WithUsere menyimpan identitas petugas/pengguna ke context.Context agar dapat
// dibaca oleh wrapper database SIMRS saat mencatat trackersql.
func WithUsere(ctx context.Context, usere string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	usere = strings.TrimSpace(usere)
	if usere == "" {
		return ctx
	}
	return context.WithValue(ctx, keyUsere, usere)
}

// Usere mengambil identitas pengguna dari context.Context jika tersedia.
func Usere(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	usere, ok := ctx.Value(keyUsere).(string)
	if !ok {
		return ""
	}
	return strings.TrimSpace(usere)
}
