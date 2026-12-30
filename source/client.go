package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Status struct {
	State     string `json:"state"` // off, connecting, login, online, waiting, denied
	Message   string `json:"message"`
	Since     int64  `json:"since"`    // sejak kapan status ini berlaku
	RetryAt   int64  `json:"retryAt"`  // percobaan berikutnya
	Attempt   int    `json:"attempt"`  // percobaan gagal beruntun
	LastData  int64  `json:"lastData"` // data terakhir diterima
	Drops     int    `json:"drops"`    // koneksi putus sejak aplikasi dibuka
	Seq       int64  `json:"seq"`      // naik setiap ada baris baru
	EventSeq  int64  `json:"eventSeq"`
	DiskError string `json:"diskError"`
	Now       int64  `json:"now"`
}

type Client struct {
	mu     sync.Mutex
	st     Status
	cancel context.CancelFunc
	done   chan struct{}
	store  *Store
	ctl    sync.Mutex // satu Start/Stop pada satu waktu
}

var (
	errDenied = errors.New("login ditolak PABX")
	backoff   = []time.Duration{2 * time.Second, 5 * time.Second, 10 * time.Second, 20 * time.Second, 30 * time.Second}
	// Jeda lebih lama saat login ditolak supaya PABX tidak dibanjiri percobaan.
	deniedWait  = 60 * time.Second
	loginSettle = 4 * time.Second
)

func newClient(s *Store) *Client {
	return &Client{store: s, st: Status{State: "off", Since: time.Now().UnixMilli()}}
}

func (c *Client) Status() Status {
	c.mu.Lock()
	defer c.mu.Unlock()
	s := c.st
	s.Now = time.Now().UnixMilli()
	s.EventSeq = c.store.EventSeq()
	s.DiskError = c.store.DiskError()
	return s
}

// Touch memberi tahu halaman bahwa data perlu dibaca ulang.
func (c *Client) Touch() { c.mu.Lock(); c.st.Seq++; c.mu.Unlock() }

func (c *Client) set(state, msg string) {
	c.mu.Lock()
	if c.st.State != state {
		c.st.Since = time.Now().UnixMilli()
	}
	c.st.State, c.st.Message, c.st.RetryAt = state, msg, 0
	c.mu.Unlock()
}

func (c *Client) Start(cfg Config) {
	c.ctl.Lock()
	defer c.ctl.Unlock()
	c.stop()
	ctx, cancel := context.WithCancel(context.Background())
	c.mu.Lock()
	c.cancel, c.done = cancel, make(chan struct{})
	c.st.Attempt = 0
	done := c.done
	c.mu.Unlock()
	go func() {
		defer close(done)
		c.loop(ctx, cfg)
	}()
}

func (c *Client) Stop() {
	c.ctl.Lock()
	defer c.ctl.Unlock()
	c.stop()
}

func (c *Client) stop() {
	c.mu.Lock()
	cancel, done := c.cancel, c.done
	c.cancel = nil
	c.mu.Unlock()
	if cancel != nil {
		cancel()
		<-done
		c.store.Event("DIPUTUS", "Diputus oleh pengguna")
	}
	c.set("off", "")
}

func (c *Client) loop(ctx context.Context, cfg Config) {
	lastErr := ""
	for {
		online, err := c.session(ctx, cfg)
		if ctx.Err() != nil {
			return
		}
		c.mu.Lock()
		if online {
			c.st.Drops++
			c.st.Attempt = 0
		}
		c.st.Attempt++
		n := c.st.Attempt
		c.mu.Unlock()

		msg := explain(err)
		denied := errors.Is(err, errDenied)
		switch {
		case online:
			c.store.Event("PUTUS", msg)
		case msg != lastErr:
			// Kegagalan yang sama tidak ditulis berulang-ulang.
			c.store.Event(map[bool]string{true: "DITOLAK", false: "GAGAL"}[denied], msg)
		}
		lastErr = msg
		if online {
			lastErr = ""
		}

		wait := backoff[min(n-1, len(backoff)-1)]
		state := "waiting"
		if denied {
			wait, state = deniedWait, "denied"
		}
		c.set(state, msg)
		c.mu.Lock()
		c.st.RetryAt = time.Now().Add(wait).UnixMilli()
		c.mu.Unlock()
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

func explain(err error) string {
	var ne net.Error
	s := ""
	if err != nil {
		s = strings.ToLower(err.Error())
	}
	switch {
	case errors.Is(err, errDenied):
		return "Login ditolak PABX. Periksa user dan password SMDR"
	case errors.Is(err, io.EOF):
		return "Koneksi ditutup oleh PABX"
	case strings.Contains(s, "refused"):
		return "Port ditolak. Periksa nomor port, atau SMDR sedang dipakai program lain"
	case strings.Contains(s, "no such host"):
		return "Alamat PABX tidak ditemukan"
	case strings.Contains(s, "idle"):
		return err.Error()
	case strings.Contains(s, "reset") || strings.Contains(s, "forcibly closed") || strings.Contains(s, "aborted"):
		return "Koneksi terputus mendadak"
	case strings.Contains(s, "unreachable"):
		return "Jaringan ke PABX tidak terjangkau"
	case errors.As(err, &ne) && ne.Timeout():
		return "PABX tidak menjawab. Periksa jaringan atau alamat IP"
	}
	return fmt.Sprint(err)
}

// session menjalankan satu koneksi sampai putus. online=true bila login sempat berhasil.
func (c *Client) session(ctx context.Context, cfg Config) (online bool, err error) {
	c.set("connecting", "")
	d := net.Dialer{
		Timeout: 10 * time.Second,
		// Memeriksa jalur tiap beberapa detik, sehingga koneksi yang mati
		// diam-diam ketahuan dalam +/- 30 detik.
		KeepAliveConfig: net.KeepAliveConfig{Enable: true, Idle: 15 * time.Second, Interval: 5 * time.Second, Count: 3},
	}
	conn, err := d.DialContext(ctx, "tcp", net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)))
	if err != nil {
		return false, err
	}
	defer conn.Close()
	stopClose := context.AfterFunc(ctx, func() { conn.Close() })
	defer stopClose()

	c.set("login", "")
	rest, err := login(conn, cfg)
	if err != nil {
		return false, err
	}
	c.set("online", "")
	c.mu.Lock()
	c.st.Attempt = 0
	c.mu.Unlock()
	c.store.Event("TERHUBUNG", net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)))

	buf := rest
	feed := func(final bool) {
		for {
			i := bytes.IndexAny(buf, "\r\n\f")
			if i < 0 {
				break
			}
			c.line(string(buf[:i]))
			buf = buf[i+1:]
		}
		if final && len(buf) > 0 {
			c.line(string(buf))
			buf = nil
		}
	}
	feed(false)
	defer feed(true)
	tmp := make([]byte, 4096)
	var tn telnet
	for {
		if cfg.IdleMinutes > 0 {
			conn.SetReadDeadline(time.Now().Add(time.Duration(cfg.IdleMinutes) * time.Minute))
		}
		n, err := conn.Read(tmp)
		if n > 0 {
			c.mu.Lock()
			c.st.LastData = time.Now().UnixMilli()
			c.mu.Unlock()
			buf = append(buf, tn.clean(tmp[:n])...)
			feed(false)
		}
		if err != nil {
			var ne net.Error
			// Batas waktu dari deadline kita sendiri, bukan dari jaringan.
			if cfg.IdleMinutes > 0 && errors.As(err, &ne) && ne.Timeout() && strings.Contains(err.Error(), "i/o timeout") {
				err = fmt.Errorf("Tidak ada data %d menit (batas idle), disambung ulang", cfg.IdleMinutes)
			}
			return true, err
		}
	}
}

func (c *Client) line(s string) {
	s = strings.TrimRight(s, " \t\x00")
	t := strings.TrimSpace(s)
	// Judul kolom dan garis pemisah dikirim ulang tiap halaman, tidak disimpan.
	if t == "" || strings.Trim(t, "-") == "" || (strings.HasPrefix(t, "Date") && strings.Contains(t, "Ext")) {
		return
	}
	c.store.Append(strings.ToValidUTF8(s, "?"))
	c.mu.Lock()
	c.st.Seq++
	c.st.LastData = time.Now().UnixMilli()
	c.mu.Unlock()
}

// login: PABX menampilkan "-", kita kirim user, lalu password.
// Mengembalikan data SMDR yang mungkin sudah ikut terkirim.
func login(conn net.Conn, cfg Config) ([]byte, error) {
	defer conn.SetDeadline(time.Time{})
	var tn telnet
	tmp := make([]byte, 4096)
	// read membaca sampai stop() bernilai true, atau waktu habis (bukan error).
	read := func(total time.Duration, stop func([]byte) bool) ([]byte, error) {
		var got []byte
		end := time.Now().Add(total)
		for {
			conn.SetReadDeadline(end)
			n, err := conn.Read(tmp)
			got = append(got, tn.clean(tmp[:n])...)
			if stop(got) {
				return got, nil
			}
			if err != nil {
				var ne net.Error
				if errors.As(err, &ne) && ne.Timeout() && !time.Now().Before(end) {
					return got, nil
				}
				return got, err
			}
		}
	}
	send := func(s string) error {
		conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
		_, err := conn.Write([]byte(s + "\r\n"))
		return err
	}
	hasRecord := func(b []byte) bool {
		for _, l := range bytes.FieldsFunc(b, func(r rune) bool { return r == '\r' || r == '\n' }) {
			if _, ok := recordDate(string(l)); ok {
				return true
			}
		}
		return false
	}
	asksPass := func(b []byte) bool { return bytes.Contains(bytes.ToLower(b), []byte("password")) }

	b, err := read(3*time.Second, func(b []byte) bool { return len(bytes.TrimSpace(b)) > 0 })
	if err != nil {
		return nil, err
	}
	if !asksPass(b) && cfg.User != "" {
		if err := send(cfg.User); err != nil {
			return nil, err
		}
		if _, err = read(3*time.Second, asksPass); err != nil {
			return nil, err
		}
	}
	if err := send(cfg.Password); err != nil {
		return nil, err
	}
	b, err = read(loginSettle, func(b []byte) bool {
		return hasRecord(b) || bytes.Contains(b, []byte("-----"))
	})
	if hasRecord(b) || bytes.Contains(b, []byte("-----")) {
		return scrub(b, cfg.Password), nil
	}
	// Langsung ditutup, atau PABX meminta login lagi: ditolak.
	low := strings.ToLower(string(b))
	last := low
	if i := strings.LastIndexAny(low, "\r\n"); i >= 0 {
		last = low[i+1:]
	}
	if errors.Is(err, io.EOF) || asksPass(b) || strings.TrimSpace(last) == "-" ||
		strings.Contains(low, "invalid") || strings.Contains(low, "incorrect") {
		return nil, errDenied
	}
	if err != nil {
		return nil, err
	}
	return scrub(b, cfg.Password), nil
}

// scrub membuang gema password agar tidak pernah masuk ke log.
func scrub(b []byte, pass string) []byte {
	lines := strings.Split(strings.ReplaceAll(string(b), "\r", "\n"), "\n")
	out := lines[:0]
	for _, l := range lines {
		t := strings.TrimSpace(l)
		if (pass != "" && t == pass) || (t != "" && strings.Trim(t, "*") == "") {
			continue
		}
		out = append(out, l)
	}
	return []byte(strings.Join(out, "\n"))
}

// telnet membuang byte negosiasi telnet (IAC), termasuk yang terpotong antar paket.
type telnet struct{ st int }

func (t *telnet) clean(b []byte) []byte {
	out := make([]byte, 0, len(b))
	for _, x := range b {
		switch t.st {
		case 0:
			if x == 255 {
				t.st = 1
			} else {
				out = append(out, x)
			}
		case 1:
			if x >= 251 && x <= 254 {
				t.st = 2
			} else {
				t.st = 0
			}
		case 2:
			t.st = 0
		}
	}
	return out
}
