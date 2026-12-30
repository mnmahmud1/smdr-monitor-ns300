package main

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestParse(t *testing.T) {
	cases := []struct{ in, want string }{
		{"29/12/26 03:00PM  MN ALM #510 00 10000 SMDR disconnect", "2026-12-29|15:00|||Alarm|SMDR disconnect||-1|-1||||"},
		{"29/12/26 03:17PM   103    EXT101", "2026-12-29|15:17|103||Internal||101|-1|-1||||"},
		{"29/12/26 12:17AM   101 01 <I>                       0'01 00:00'00            NA", "2026-12-29|00:17|101|01|Masuk|||1|0||NA|Tak terjawab|"},
		{"29/12/26 04:17PM   302 01 <I>BLOKIR 1 6200000000001 0'14 00:00'10", "2026-12-29|16:17|302|01|Masuk|BLOKIR 1|6200000000001|14|10||||"},
		{"30/12/26 08:24AM   223 01 <I>620000000002           0'00 00:01'35            TR", "2026-12-30|08:24|223|01|Masuk||620000000002|0|95||TR|Transfer|"},
		{"30/12/26 09:00AM   100 02 0210000003A                    00:02'10 1234       TR", "2026-12-30|09:00|100|02|Keluar||0210000003A|-1|130|1234|TR|Transfer|Lokal"},
		{"30/12/26 09:00AM   309 02 0251000000004*00000000005      04:32'49", "2026-12-30|09:00|309|02|Keluar||0251000000004*00000000005|-1|16369||||Interlokal (SLJJ)"},
	}
	for _, c := range cases {
		r := parseLine(c.in)
		got := strings.Join([]string{r.Date, r.Time, r.Ext, r.CO, r.Type, r.Name, r.Num, fmt.Sprint(r.Ring), fmt.Sprint(r.Dur), r.Acc, r.CD, r.Status, r.Cat}, "|")
		if got != c.want {
			t.Errorf("\n got %s\nwant %s", got, c.want)
		}
	}
}

// TestCSV mencocokkan hasil baca dengan ekspor CSV smdr-pabx (SMDR_CSV=berkas).
// Baris mentah dibuat ulang dari CSV memakai lebar kolom PABX.
func TestCSV(t *testing.T) {
	p := os.Getenv("SMDR_CSV")
	if p == "" {
		t.Skip()
	}
	b, _ := os.ReadFile(p)
	rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(b), "\ufeff"))).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	cat, out := map[string]int{}, os.Getenv("SMDR_OUT")
	var st *Store
	if out != "" {
		st, _ = newStore(out)
	}
	files := map[string]string{}
	for i := len(rows) - 1; i > 0; i-- {
		r := rows[i]
		tm, _ := time.Parse("2006-01-02 15:04:05", r[0])
		num := r[5]
		if num == "Tidak tercatat" {
			num = ""
		}
		dial, ring, dur := num, "", ""
		if r[1] == "Masuk" {
			dial = "<I>" + strings.TrimSpace(r[6]+" "+num)
			v, _ := strconv.Atoi(r[8])
			ring = fmt.Sprintf("%d'%02d", v/60, v%60)
		}
		if r[1] != "Internal" {
			v, _ := strconv.Atoi(r[9])
			dur = fmt.Sprintf("%02d:%02d'%02d", v/3600, v/60%60, v%60)
		}
		cd := map[string]string{"Transfer": "TR", "Tak terjawab": "NA"}[r[10]]
		raw := strings.TrimRight(fmt.Sprintf("%s   %-3s %2s %-25s %4s %8s %-10s %s", tm.Format("02/01/06 03:04PM"), r[2], r[4], dial, ring, dur, "", cd), " ")
		g := parseLine(raw)
		want := []string{r[0][:10], r[0][11:16], r[1], r[2], r[4], map[bool]string{true: r[6]}[r[1] == "Masuk"], strings.TrimPrefix(num, "EXT"), r[8], r[9], r[10]}
		n := func(v int) string {
			if v < 0 {
				return ""
			}
			return strconv.Itoa(v)
		}
		got := []string{g.Date, g.Time, g.Type, g.Ext, g.CO, g.Name, g.Num, n(g.Ring), n(g.Dur), g.Status}
		if strings.Join(got, "|") != strings.Join(want, "|") {
			t.Errorf("%q\n got %v\nwant %v", raw, got, want)
		}
		if g.Cat != r[7] {
			cat[r[7]+" -> "+g.Cat+" "+num]++
		}
		files[g.Date] += raw + "\r\n"
	}
	if st != nil {
		for d, s := range files {
			appendFile(st.logPath(d), s)
		}
	}
	t.Log(len(rows)-1, "baris; beda kategori:", len(cat), cat)
}

// fakePBX meniru urutan login NS300; mode bisa diganti saat berjalan.
func fakePBX(t *testing.T, addr string, handle func(n int32, c net.Conn, r *bufio.Reader)) net.Listener {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	var n int32
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				r := bufio.NewReader(c)
				fmt.Fprint(c, "\r\n-")
				u, _ := r.ReadString('\n')
				fmt.Fprint(c, strings.TrimSpace(u), "\r\nEnter Password:")
				p, _ := r.ReadString('\n')
				if strings.TrimSpace(u) != "SMDR" || strings.TrimSpace(p) != "rahasia" {
					fmt.Fprint(c, "*******\r\n-")
					r.ReadString('\n')
					return
				}
				fmt.Fprint(c, "*******\r\n")
				handle(atomic.AddInt32(&n, 1), c, r)
			}()
		}
	}()
	return ln
}

func until(t *testing.T, what string, d time.Duration, f func() bool) {
	for end := time.Now().Add(d); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if f() {
			return
		}
	}
	t.Fatal("tidak tercapai: ", what)
}

func setup(t *testing.T) (*Store, *Client) {
	loginSettle = 300 * time.Millisecond
	backoff = []time.Duration{100 * time.Millisecond}
	s, err := newStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return s, newClient(s)
}

func TestReconnect(t *testing.T) {
	s, c := setup(t)
	ln := fakePBX(t, "127.0.0.1:0", func(n int32, c net.Conn, r *bufio.Reader) {
		fmt.Fprint(c, "  Date     Time    Ext CO        Dial Number        Ring Duration  Acc code  CD\r\n-----------------\r\n")
		fmt.Fprintf(c, "30/12/26 08:2%dAM   101 01 <I>62000000", n)
		time.Sleep(50 * time.Millisecond) // baris terpotong antar paket
		fmt.Fprint(c, "0002           0'03 00:00'55\r\n")
		if n < 3 {
			return
		}
		r.ReadString('\n')
	})
	addr := ln.Addr().(*net.TCPAddr)
	cfg := Config{Host: "127.0.0.1", Port: addr.Port, User: "SMDR", Password: "rahasia"}
	c.Start(cfg)
	day, _ := time.Parse("2006-01-02", "2026-12-30")
	until(t, "3 baris, online", 8*time.Second, func() bool {
		return len(s.Read(day, day)) == 3 && c.Status().State == "online"
	})
	if st := c.Status(); st.Drops != 2 {
		t.Error("drops", st.Drops)
	}
	for _, r := range s.Read(day, day) {
		if r.Num != "620000000002" {
			t.Error(r)
		}
	}
	c.Stop()
	if c.Status().State != "off" {
		t.Error(c.Status())
	}
	b, _ := os.ReadFile(s.logPath("2026-12-30"))
	if strings.Contains(string(b), "rahasia") || strings.Contains(string(b), "Date") || strings.Contains(string(b), "*") {
		t.Error(string(b))
	}
}

func TestDownThenUp(t *testing.T) {
	_, c := setup(t)
	l, _ := net.Listen("tcp", "127.0.0.1:0")
	a := l.Addr().(*net.TCPAddr)
	l.Close()
	c.Start(Config{Host: "127.0.0.1", Port: a.Port, User: "SMDR", Password: "rahasia"})
	until(t, "waiting berkali-kali", 5*time.Second, func() bool { return c.Status().Attempt >= 4 })
	fakePBX(t, a.String(), func(n int32, c net.Conn, r *bufio.Reader) { r.ReadString('\n') })
	until(t, "online tanpa data", 5*time.Second, func() bool { return c.Status().State == "online" })
	c.Stop()
}

func TestDenied(t *testing.T) {
	_, c := setup(t)
	ln := fakePBX(t, "127.0.0.1:0", func(int32, net.Conn, *bufio.Reader) {})
	c.Start(Config{Host: "127.0.0.1", Port: ln.Addr().(*net.TCPAddr).Port, User: "SMDR", Password: "salah"})
	until(t, "denied", 5*time.Second, func() bool { return c.Status().State == "denied" })
	c.Stop()
}

func TestIdle(t *testing.T) {
	if e := explain(fmt.Errorf("Tidak ada data 5 menit (batas idle), disambung ulang")); !strings.Contains(e, "5 menit") {
		t.Error(e)
	}
}

func TestAlarm(t *testing.T) {
	s, _ := setup(t)
	now := time.Now()
	d := now.Format("02/01/06")
	for _, l := range []string{
		"MN ALM #510 00 10000 SMDR disconnect", "MJ ALM #300 01 20100 Digital trunk out of Synchronisation",
		"MJ ALM #300 01 20200 Digital trunk out of Synchronisation", "MN ALM #390 01 20100 Digital signal synchronisation established",
		"MJ ALM #154 CA private key/certification error", "MN ALM #002 00 00000 System Restart",
	} {
		s.Append(d + " 08:00AM  " + l)
	}
	state := func() string {
		o := ""
		for _, a := range s.Alarms(now) {
			o += a.Code + a.Level[:2] + ":" + a.State + " "
		}
		return o
	}
	if g := state(); g != "510Mi:pulih 300Ma:pulih 300Ma:aktif 390Mi:info 154Ma:aktif 002Mi:info " {
		t.Error(g)
	}
	al := s.Alarms(now)
	if al[4].Msg != "CA private key/certification error" || al[4].Sub != "" || al[1].Sub != "01 20100" {
		t.Errorf("%+v", al)
	}
	s.Ack(map[string]string{al[2].ID: al[2].Mark})
	s.Append(d + " 08:00AM  MJ ALM #300 01 20200 Digital trunk out of Synchronisation")
	if g := state(); g != "510Mi:pulih 300Ma:pulih 300Ma:ditangani 390Mi:info 154Ma:aktif 002Mi:info 300Ma:aktif " {
		t.Error(g)
	}
}

func TestMoveAndEmergency(t *testing.T) {
	s, _ := setup(t)
	ok := func(string) error { return nil }
	day := func(n int) []Record {
		d, _ := time.Parse("2006-01-02", fmt.Sprintf("2026-12-%02d", n))
		return s.Read(d, d)
	}
	s.Append("29/12/26 08:00AM   101    EXT100")
	s.Append("30/12/26 08:00AM   101    EXT100")
	old, a := s.LogDir(), filepath.Join(t.TempDir(), "baru", "log")
	if n, err := s.ChangeLogDir(a, true, ok); n != 2 || err != nil {
		t.Fatal(n, err)
	}
	if f, _ := os.ReadDir(old); len(f) != 0 || len(day(29)) != 1 || len(day(30)) != 1 {
		t.Error("pindah", f)
	}
	// Tujuan berisi file berbeda: ditolak dan tidak ada yang berubah.
	b := t.TempDir()
	os.WriteFile(b+"/SMDR-2026-12-30.txt", []byte("lain"), 0o644)
	if _, err := s.ChangeLogDir(b, true, ok); err == nil {
		t.Error("harus ditolak")
	}
	if f, _ := os.ReadDir(b); len(f) != 1 || len(day(29)) != 1 || s.LogDir() != a {
		t.Error("gagal harus utuh")
	}
	if _, err := s.ChangeLogDir("relatif", true, ok); err == nil {
		t.Error("alamat relatif")
	}
	// Folder log hilang (diganti file): baris masuk folder darurat lalu digabung.
	os.Rename(a, a+"-lepas")
	os.WriteFile(a, nil, 0o644)
	s.Append("31/12/26 08:00AM   101    EXT100")
	if len(day(31)) != 1 || s.DiskError() == "" {
		t.Error("darurat", s.DiskError())
	}
	s.Event("TES", "tes")
	if s.DiskError() == "" {
		t.Error("peringatan hilang")
	}
	os.Remove(a)
	os.Rename(a+"-lepas", a)
	s.RetryEmergency()
	if len(readLines(a+"/SMDR-2026-12-31.txt")) != 1 || len(day(31)) != 1 || len(day(30)) != 1 || s.DiskError() != "" {
		t.Error("gabung", s.DiskError())
	}
}
