package main

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Record adalah satu baris SMDR yang sudah dipecah per kolom.
// Nilai Type, Status dan Cat mengikuti ekspor CSV aplikasi smdr-pabx.
type Record struct {
	Raw    string `json:"raw"`
	Date   string `json:"date"` // YYYY-MM-DD
	Time   string `json:"time"` // HH:MM, 24 jam
	Ext    string `json:"ext"`
	CO     string `json:"co"`
	Type   string `json:"type"` // Masuk, Keluar, Internal, Alarm, Lain
	Name   string `json:"name"` // tanda speed dial, atau isi alarm
	Num    string `json:"num"`
	Ring   int    `json:"ring"` // detik, -1 bila kosong
	Dur    int    `json:"dur"`  // detik, -1 bila kosong
	Acc    string `json:"acc"`
	CD     string `json:"cd"`
	Status string `json:"status"` // Tak terjawab, Transfer
	Cat    string `json:"cat"`    // kategori nomor keluar
	Code   string `json:"code"`   // kode alarm, misalnya 510
	Sub    string `json:"sub"`    // sub code alarm
	Level  string `json:"level"`  // Mayor atau Minor
	Cut    bool   `json:"cut"`    // kolom nomor penuh, ujungnya mungkin terpotong
}

const dialWidth = 25 // lebar kolom Dial Number pada SMDR 80 kolom

var (
	reHead   = regexp.MustCompile(`^\s*(\d{2}/\d{2}/\d{2})\s+(\d{1,2}:\d{2}\s?(?:[AP]M)?)\s+(.*)$`)
	reExt    = regexp.MustCompile(`^(\S+)\s+(?:(\d{1,4})\s+)?(.*)$`)
	reTail   = regexp.MustCompile(`^(.*?)\s+(?:(\d+'\d{2})\s+)?(\d{2}:\d{2}'\d{2})(?:\s+(.*))?$`)
	reAlarm  = regexp.MustCompile(`^(M[JN])\s+ALM\s+#?(\d{3})\b\s*((?:\d+\s+)*)(.*)$`)
	reCD     = regexp.MustCompile(`^[A-Z][A-Z0-9]$`)
	reIn     = regexp.MustCompile(`^<[A-Z]>`)
	reIntern = regexp.MustCompile(`^EXT(\d+)`)
	// Nomor asli bisa memuat A, P, C, -, * dan # (tanda PABX atau tombol setelah tersambung).
	reNum   = regexp.MustCompile(`^\+?[\d*#][\dA-Z*#\-.]*$`)
	reGlued = regexp.MustCompile(`^(.*[^\d*#])([\d*#]{5,})$`)
	reNonD  = regexp.MustCompile(`\D.*$`)
)

// recordDate membaca tanggal DD/MM/YY di awal baris. ok=false bila bukan baris data.
func recordDate(line string) (time.Time, bool) {
	m := reHead.FindStringSubmatch(line)
	if m == nil {
		return time.Time{}, false
	}
	t, err := time.Parse("02/01/06", m[1])
	return t, err == nil
}

func parseLine(line string) Record {
	r := Record{Raw: line, Type: "Lain", Ring: -1, Dur: -1}
	m := reHead.FindStringSubmatch(line)
	if m == nil {
		return r
	}
	if t, err := time.Parse("02/01/06", m[1]); err == nil {
		r.Date = t.Format("2006-01-02")
	}
	r.Time = clock24(m[2])
	rest := strings.TrimRight(m[3], " ")
	if a := reAlarm.FindStringSubmatch(rest); a != nil {
		r.Type, r.Level, r.Code = "Alarm", map[string]string{"MJ": "Mayor", "MN": "Minor"}[a[1]], a[2]
		r.Sub, r.Name = strings.Join(strings.Fields(a[3]), " "), a[4]
		return r
	}
	e := reExt.FindStringSubmatch(rest)
	if e == nil {
		r.Name = rest
		return r
	}
	r.Ext, r.CO = e[1], e[2]
	dial := e[3]
	if t := reTail.FindStringSubmatch(" " + dial); t != nil {
		dial, r.Ring, r.Dur = strings.TrimSpace(t[1]), seconds(t[2]), seconds(t[3])
		f := strings.Fields(t[4])
		if n := len(f); n > 0 && reCD.MatchString(f[n-1]) {
			r.CD, f = f[n-1], f[:n-1]
		}
		r.Acc = strings.Join(f, " ")
	}
	if x := reIntern.FindStringSubmatch(dial); x != nil {
		r.Type, r.Num = "Internal", x[1]
		return r
	}
	r.Cut = len(dial) >= dialWidth
	r.Type = "Keluar"
	if reIn.MatchString(dial) {
		r.Type, dial = "Masuk", strings.TrimSpace(dial[3:])
	}
	r.Name, r.Num = splitDial(dial)
	switch r.CD {
	case "NA":
		r.Status = "Tak terjawab"
	case "TR":
		r.Status = "Transfer"
	}
	if r.Type == "Keluar" {
		r.Cat = category(r.Num)
	}
	return r
}

func splitDial(d string) (name, num string) {
	if reNum.MatchString(d) {
		return "", d
	}
	if i := strings.LastIndex(d, " "); i > 0 && len(d)-i > 3 && reNum.MatchString(d[i+1:]) {
		return strings.TrimSpace(d[:i]), d[i+1:]
	}
	if g := reGlued.FindStringSubmatch(d); g != nil {
		return strings.TrimSpace(g[1]), g[2]
	}
	return d, ""
}

func clock24(s string) string {
	s = strings.ReplaceAll(s, " ", "")
	for _, f := range []string{"03:04PM", "3:04PM", "15:04"} {
		if t, err := time.Parse(f, s); err == nil {
			return t.Format("15:04")
		}
	}
	return s
}

// seconds membaca 0'14 (menit'detik) atau 00:01'35 (jam:menit'detik).
func seconds(s string) int {
	if s == "" {
		return -1
	}
	n := 0
	for _, p := range strings.FieldsFunc(s, func(r rune) bool { return r == ':' || r == '\'' }) {
		v, _ := strconv.Atoi(p)
		n = n*60 + v
	}
	return n
}

// category menggolongkan nomor keluar dari sudut pandang kantor Jakarta (021).
func category(num string) string {
	d := reNonD.ReplaceAllString(num, "")
	has := func(ps ...string) bool {
		for _, p := range ps {
			if strings.HasPrefix(d, p) {
				return true
			}
		}
		return false
	}
	switch {
	case has("0800", "0804", "0807", "0809"):
		return "Layanan / call center"
	case has("00", "01") && len(d) >= 9 && !has("014", "015"):
		return "SLI (luar negeri)"
	case has("08"):
		return "Seluler"
	case has("021"):
		return "Lokal"
	case has("0"):
		return "Interlokal (SLJJ)"
	case has("1") && len(d) >= 3:
		return "Layanan / call center"
	case len(d) >= 7:
		return "Lokal"
	}
	return "Lainnya"
}
