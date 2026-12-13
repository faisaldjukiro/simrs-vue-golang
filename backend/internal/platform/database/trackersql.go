package database

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"log"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"simrs-backend/internal/shared/auditctx"
)

const (
	batasPanjangSQLE  = 65000
	batasPanjangUsere = 20
	timeoutTrackerSQL = 2 * time.Second
	kapasitasAntrian  = 2048
)

type catatanTrackerSQL struct {
	sqle  string
	usere string
}

type trackerConnector struct {
	base     driver.Connector
	rawPool  *sql.DB
	antrian  chan []catatanTrackerSQL
	selesai  chan struct{}
	muTutup  sync.RWMutex
	tertutup bool
}

func newTrackerConnector(base driver.Connector) driver.Connector {
	rawPool := sql.OpenDB(base)
	rawPool.SetMaxOpenConns(4)
	rawPool.SetMaxIdleConns(2)
	tc := &trackerConnector{
		base:    base,
		rawPool: rawPool,
		antrian: make(chan []catatanTrackerSQL, kapasitasAntrian),
		selesai: make(chan struct{}),
	}
	go tc.jalankanWorker()
	return tc
}

func (c *trackerConnector) Connect(ctx context.Context) (driver.Conn, error) {
	conn, err := c.base.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return &trackerConn{base: conn, connector: c}, nil
}

func (c *trackerConnector) Driver() driver.Driver {
	return c.base.Driver()
}

func (c *trackerConnector) Close() error {
	c.muTutup.Lock()
	if !c.tertutup {
		c.tertutup = true
		close(c.antrian)
	}
	c.muTutup.Unlock()

	select {
	case <-c.selesai:
	case <-time.After(timeoutTrackerSQL):
	}

	if c.rawPool != nil {
		return c.rawPool.Close()
	}
	return nil
}

func (c *trackerConnector) kirimAsync(daftar []catatanTrackerSQL) {
	if len(daftar) == 0 {
		return
	}
	salinan := make([]catatanTrackerSQL, len(daftar))
	copy(salinan, daftar)

	c.muTutup.RLock()
	defer c.muTutup.RUnlock()
	if c.tertutup {
		return
	}
	select {
	case c.antrian <- salinan:
	default:
		log.Printf("antrian trackersql penuh (%d batch): log dilewati agar proses utama tetap berjalan", kapasitasAntrian)
	}
}

func (c *trackerConnector) jalankanWorker() {
	defer close(c.selesai)
	for daftar := range c.antrian {
		tulisDaftarTrackerSQL(c.rawPool, daftar)
	}
}

func tulisDaftarTrackerSQL(pool *sql.DB, daftar []catatanTrackerSQL) {
	if pool == nil || len(daftar) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeoutTrackerSQL)
	defer cancel()

	for _, item := range daftar {
		sqle := batasByteASCIIAtauLatin1(sanitasiLatin1(item.sqle), batasPanjangSQLE)
		if sqle == "" {
			continue
		}
		usere := normalisasiUsere(item.usere)
		if _, err := pool.ExecContext(
			ctx,
			`INSERT INTO trackersql (tanggal, sqle, usere) VALUES (NOW(), ?, ?)`,
			sqle, usere,
		); err != nil {
			log.Printf("trackersql gagal dicatat (%s): %v", usere, err)
		}
	}
}

type trackerConn struct {
	base      driver.Conn
	connector *trackerConnector
	inTx      bool
	txCtx     context.Context
	txBuffer  []catatanTrackerSQL
}

func (c *trackerConn) Prepare(query string) (driver.Stmt, error) {
	stmt, err := c.base.Prepare(query)
	if err != nil {
		return nil, err
	}
	return &trackerStmt{base: stmt, query: query, conn: c}, nil
}

func (c *trackerConn) PrepareContext(ctx context.Context, query string) (driver.Stmt, error) {
	var (
		stmt driver.Stmt
		err  error
	)
	if prepCtx, ok := c.base.(driver.ConnPrepareContext); ok {
		stmt, err = prepCtx.PrepareContext(ctx, query)
	} else {
		stmt, err = c.base.Prepare(query)
	}
	if err != nil {
		return nil, err
	}
	return &trackerStmt{base: stmt, query: query, conn: c}, nil
}

func (c *trackerConn) Close() error {
	c.txBuffer = nil
	c.inTx = false
	c.txCtx = nil
	return c.base.Close()
}

func (c *trackerConn) Begin() (driver.Tx, error) {
	return c.BeginTx(context.Background(), driver.TxOptions{})
}

func (c *trackerConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	var (
		tx  driver.Tx
		err error
	)
	if connTx, ok := c.base.(driver.ConnBeginTx); ok {
		tx, err = connTx.BeginTx(ctx, opts)
	} else {
		tx, err = c.base.Begin()
	}
	if err != nil {
		return nil, err
	}
	c.inTx = true
	c.txCtx = ctx
	c.txBuffer = nil
	return &trackerTx{base: tx, conn: c}, nil
}

func (c *trackerConn) Ping(ctx context.Context) error {
	if pinger, ok := c.base.(driver.Pinger); ok {
		return pinger.Ping(ctx)
	}
	return nil
}

func (c *trackerConn) ResetSession(ctx context.Context) error {
	c.inTx = false
	c.txCtx = nil
	c.txBuffer = nil
	if resetter, ok := c.base.(driver.SessionResetter); ok {
		return resetter.ResetSession(ctx)
	}
	return nil
}

func (c *trackerConn) IsValid() bool {
	if validator, ok := c.base.(driver.Validator); ok {
		return validator.IsValid()
	}
	return true
}

func (c *trackerConn) CheckNamedValue(nv *driver.NamedValue) error {
	if checker, ok := c.base.(driver.NamedValueChecker); ok {
		return checker.CheckNamedValue(nv)
	}
	return nil
}

func (c *trackerConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	execer, ok := c.base.(driver.ExecerContext)
	if !ok {
		return nil, driver.ErrSkip
	}
	res, err := execer.ExecContext(ctx, query, args)
	if errors.Is(err, driver.ErrSkip) {
		return nil, driver.ErrSkip
	}
	if err != nil {
		return nil, err
	}
	c.catatJikaMutasi(ctx, query, args)
	return res, nil
}

func (c *trackerConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	queryer, ok := c.base.(driver.QueryerContext)
	if !ok {
		return nil, driver.ErrSkip
	}
	return queryer.QueryContext(ctx, query, args)
}

func (c *trackerConn) catatJikaMutasi(ctx context.Context, query string, args []driver.NamedValue) {
	sqle, pantas := formatSQLTracker(query, args)
	if !pantas {
		return
	}
	usere := auditctx.Usere(ctx)
	if usere == "" && c.inTx {
		usere = auditctx.Usere(c.txCtx)
	}
	entri := catatanTrackerSQL{
		sqle:  sqle,
		usere: normalisasiUsere(usere),
	}
	if c.inTx {
		c.txBuffer = append(c.txBuffer, entri)
		return
	}
	c.connector.kirimAsync([]catatanTrackerSQL{entri})
}

type trackerTx struct {
	base driver.Tx
	conn *trackerConn
}

func (t *trackerTx) Commit() error {
	pending := t.conn.txBuffer
	t.conn.txBuffer = nil
	t.conn.inTx = false
	t.conn.txCtx = nil

	if err := t.base.Commit(); err != nil {
		return err
	}
	t.conn.connector.kirimAsync(pending)
	return nil
}

func (t *trackerTx) Rollback() error {
	t.conn.txBuffer = nil
	t.conn.inTx = false
	t.conn.txCtx = nil
	return t.base.Rollback()
}

type trackerStmt struct {
	base  driver.Stmt
	query string
	conn  *trackerConn
}

func (s *trackerStmt) Close() error {
	return s.base.Close()
}

func (s *trackerStmt) NumInput() int {
	return s.base.NumInput()
}

func (s *trackerStmt) Exec(args []driver.Value) (driver.Result, error) {
	res, err := s.base.Exec(args)
	if err != nil {
		return nil, err
	}
	s.conn.catatJikaMutasi(context.Background(), s.query, konversiNamedArgs(args))
	return res, nil
}

func (s *trackerStmt) ExecContext(ctx context.Context, args []driver.NamedValue) (driver.Result, error) {
	var (
		res driver.Result
		err error
	)
	if execCtx, ok := s.base.(driver.StmtExecContext); ok {
		res, err = execCtx.ExecContext(ctx, args)
	} else {
		res, err = s.base.Exec(konversiValues(args))
	}
	if err != nil {
		return nil, err
	}
	s.conn.catatJikaMutasi(ctx, s.query, args)
	return res, nil
}

func (s *trackerStmt) Query(args []driver.Value) (driver.Rows, error) {
	return s.base.Query(args)
}

func (s *trackerStmt) QueryContext(ctx context.Context, args []driver.NamedValue) (driver.Rows, error) {
	if queryCtx, ok := s.base.(driver.StmtQueryContext); ok {
		return queryCtx.QueryContext(ctx, args)
	}
	return s.base.Query(konversiValues(args))
}

func (s *trackerStmt) CheckNamedValue(nv *driver.NamedValue) error {
	if checker, ok := s.base.(driver.NamedValueChecker); ok {
		return checker.CheckNamedValue(nv)
	}
	return s.conn.CheckNamedValue(nv)
}

func konversiNamedArgs(args []driver.Value) []driver.NamedValue {
	hasil := make([]driver.NamedValue, len(args))
	for i, v := range args {
		hasil[i] = driver.NamedValue{Ordinal: i + 1, Value: v}
	}
	return hasil
}

func konversiValues(args []driver.NamedValue) []driver.Value {
	hasil := make([]driver.Value, len(args))
	for i, v := range args {
		hasil[i] = v.Value
	}
	return hasil
}

func normalisasiUsere(usere string) string {
	usere = sanitasiLatin1(strings.TrimSpace(usere))
	if usere == "" {
		return "SIRAPI"
	}
	return batasByteASCIIAtauLatin1(usere, batasPanjangUsere)
}

// formatSQLTracker memformat statement mutasi SQL menjadi satu baris SQL utuh dengan
// seluruh placeholder `?` terisi nilainya, sesuai format kolom `trackersql.sqle` SIMRS.
func formatSQLTracker(query string, args []driver.NamedValue) (string, bool) {
	bersih := lewatiKomentarDepan(query)
	kataPertama, tabelTarget := ekstrakPerintahDanTarget(bersih)
	switch kataPertama {
	case "insert", "update", "delete":
	default:
		return "", false
	}
	if strings.EqualFold(tabelTarget, "trackersql") {
		return "", false
	}

	var b strings.Builder
	b.Grow(len(bersih) + len(args)*16)

	var (
		quoteChar     byte
		inLineComment bool
		inBlockComm   bool
		lastSpace     bool
		argIdx        int
	)

	n := len(bersih)
	for i := 0; i < n; i++ {
		ch := bersih[i]

		if inLineComment {
			if ch == '\n' {
				inLineComment = false
				if b.Len() > 0 && !lastSpace {
					b.WriteByte(' ')
					lastSpace = true
				}
			}
			continue
		}
		if inBlockComm {
			if ch == '*' && i+1 < n && bersih[i+1] == '/' {
				inBlockComm = false
				i++
				if b.Len() > 0 && !lastSpace {
					b.WriteByte(' ')
					lastSpace = true
				}
			}
			continue
		}

		if quoteChar != 0 {
			b.WriteByte(ch)
			if ch == '\\' && quoteChar != '`' && i+1 < n {
				i++
				b.WriteByte(bersih[i])
				continue
			}
			if ch == quoteChar {
				if i+1 < n && bersih[i+1] == quoteChar {
					i++
					b.WriteByte(bersih[i])
					continue
				}
				quoteChar = 0
			}
			lastSpace = false
			continue
		}

		if ch == '-' && i+2 < n && bersih[i+1] == '-' && (bersih[i+2] == ' ' || bersih[i+2] == '\t' || bersih[i+2] == '\n' || bersih[i+2] == '\r') {
			inLineComment = true
			i += 2
			continue
		}
		if ch == '/' && i+1 < n && bersih[i+1] == '*' {
			inBlockComm = true
			i++
			continue
		}

		if ch == '\'' || ch == '"' || ch == '`' {
			quoteChar = ch
			b.WriteByte(ch)
			lastSpace = false
			continue
		}

		if ch == '?' && argIdx < len(args) {
			b.WriteString(formatArgSQL(args[argIdx].Value))
			argIdx++
			lastSpace = false
			continue
		}

		if ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r' {
			if b.Len() > 0 && !lastSpace {
				b.WriteByte(' ')
				lastSpace = true
			}
			continue
		}

		if ch >= 'A' && ch <= 'Z' {
			ch += 'a' - 'A'
		}
		b.WriteByte(ch)
		lastSpace = false
	}

	hasil := strings.TrimSpace(b.String())
	if hasil == "" {
		return "", false
	}
	return hasil, true
}

func lewatiKomentarDepan(s string) string {
	for {
		s = strings.TrimSpace(s)
		if strings.HasPrefix(s, "--") {
			if idx := strings.IndexByte(s, '\n'); idx >= 0 {
				s = s[idx+1:]
				continue
			}
			return ""
		}
		if strings.HasPrefix(s, "/*") {
			if idx := strings.Index(s, "*/"); idx >= 0 {
				s = s[idx+2:]
				continue
			}
			return ""
		}
		return s
	}
}

func ekstrakPerintahDanTarget(sqlText string) (string, string) {
	token := ambilTokenIdent(sqlText, 0)
	cmd := strings.ToLower(token.kata)
	if cmd == "" {
		return "", ""
	}
	pos := token.akhir

	switch cmd {
	case "insert":
		for i := 0; i < 3; i++ {
			berikut := ambilTokenIdent(sqlText, pos)
			if berikut.kata == "" {
				return cmd, ""
			}
			low := strings.ToLower(berikut.kata)
			if low == "ignore" || low == "into" || low == "low_priority" || low == "delayed" || low == "high_priority" {
				pos = berikut.akhir
				continue
			}
			return cmd, bersihkanNamaTabel(berikut.kata)
		}
	case "update":
		for i := 0; i < 2; i++ {
			berikut := ambilTokenIdent(sqlText, pos)
			if berikut.kata == "" {
				return cmd, ""
			}
			low := strings.ToLower(berikut.kata)
			if low == "ignore" || low == "low_priority" {
				pos = berikut.akhir
				continue
			}
			return cmd, bersihkanNamaTabel(berikut.kata)
		}
	case "delete":
		for i := 0; i < 3; i++ {
			berikut := ambilTokenIdent(sqlText, pos)
			if berikut.kata == "" {
				return cmd, ""
			}
			low := strings.ToLower(berikut.kata)
			if low == "from" || low == "ignore" || low == "quick" || low == "low_priority" {
				pos = berikut.akhir
				continue
			}
			return cmd, bersihkanNamaTabel(berikut.kata)
		}
	}
	return cmd, ""
}

type hasilToken struct {
	kata  string
	akhir int
}

func ambilTokenIdent(s string, mulai int) hasilToken {
	n := len(s)
	for mulai < n && (s[mulai] == ' ' || s[mulai] == '\t' || s[mulai] == '\n' || s[mulai] == '\r') {
		mulai++
	}
	if mulai >= n {
		return hasilToken{akhir: n}
	}
	akhir := mulai
	for akhir < n {
		c := s[akhir]
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '(' || c == ',' || c == ';' {
			break
		}
		akhir++
	}
	return hasilToken{kata: s[mulai:akhir], akhir: akhir}
}

func bersihkanNamaTabel(raw string) string {
	raw = strings.ReplaceAll(raw, "`", "")
	if dot := strings.LastIndexByte(raw, '.'); dot >= 0 {
		raw = raw[dot+1:]
	}
	return strings.TrimSpace(raw)
}

func formatArgSQL(v any) string {
	if v == nil {
		return "NULL"
	}
	switch val := v.(type) {
	case string:
		return kutipStringSQL(val)
	case []byte:
		return kutipStringSQL(string(val))
	case int:
		return strconv.Itoa(val)
	case int8:
		return strconv.FormatInt(int64(val), 10)
	case int16:
		return strconv.FormatInt(int64(val), 10)
	case int32:
		return strconv.FormatInt(int64(val), 10)
	case int64:
		return strconv.FormatInt(val, 10)
	case uint:
		return strconv.FormatUint(uint64(val), 10)
	case uint8:
		return strconv.FormatUint(uint64(val), 10)
	case uint16:
		return strconv.FormatUint(uint64(val), 10)
	case uint32:
		return strconv.FormatUint(uint64(val), 10)
	case uint64:
		return strconv.FormatUint(val, 10)
	case float32:
		f := float64(val)
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return "0"
		}
		return strconv.FormatFloat(f, 'f', -1, 32)
	case float64:
		if math.IsNaN(val) || math.IsInf(val, 0) {
			return "0"
		}
		return strconv.FormatFloat(val, 'f', -1, 64)
	case bool:
		if val {
			return "true"
		}
		return "false"
	case time.Time:
		return "'" + val.In(time.Local).Format("2006-01-02 15:04:05") + "'"
	default:
		return kutipStringSQL(fmt.Sprint(val))
	}
}

func kutipStringSQL(s string) string {
	var b strings.Builder
	b.Grow(len(s) + 2)
	b.WriteByte('\'')
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\'':
			b.WriteString("''")
		case '\\':
			b.WriteString("\\\\")
		case '\n':
			b.WriteString("\\n")
		case '\r':
			b.WriteString("\\r")
		case 0:
			b.WriteString("\\0")
		case 0x1a:
			b.WriteString("\\Z")
		default:
			b.WriteByte(s[i])
		}
	}
	b.WriteByte('\'')
	return b.String()
}

func sanitasiLatin1(s string) string {
	if s == "" {
		return ""
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch {
		case r == '\t' || r == '\n' || r == '\r':
			b.WriteByte(' ')
		case r < 0x20 || (r >= 0x7f && r <= 0x9f):
			continue
		case r <= 0xff:
			b.WriteRune(r)
		case r == '—' || r == '–' || r == '−':
			b.WriteByte('-')
		case r == '‘' || r == '’':
			b.WriteByte('\'')
		case r == '“' || r == '”':
			b.WriteByte('"')
		case unicode.IsSpace(r):
			b.WriteByte(' ')
		default:
			b.WriteByte('?')
		}
	}
	return strings.TrimSpace(b.String())
}

func batasByteASCIIAtauLatin1(s string, maks int) string {
	if len(s) <= maks {
		return s
	}
	cut := 0
	for i := range s {
		if i > maks {
			break
		}
		cut = i
	}
	if cut == 0 {
		return s[:maks]
	}
	return s[:cut]
}
