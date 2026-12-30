package main

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type Config struct {
	Host        string `json:"host"`
	Port        int    `json:"port"`
	User        string `json:"user"`
	Password    string `json:"-"`
	Secret      string `json:"passwordTerenkripsi,omitempty"`
	AutoConnect bool   `json:"autoConnect"`
	IdleMinutes int    `json:"idleMinutes"`
	LogDir      string `json:"logDir,omitempty"` // kosong: data\\log di samping aplikasi
}

type Store struct {
	dir      string
	logDir   string
	mu       sync.Mutex
	eventSeq int64
	logErr   string
	eventErr string
}

type Event struct {
	Time string `json:"time"`
	Kind string `json:"kind"`
	Text string `json:"text"`
}

func newStore(dir string) (*Store, error) {
	if err := os.MkdirAll(filepath.Join(dir, "log"), 0o755); err != nil {
		return nil, err
	}
	// Pastikan folder benar-benar bisa ditulisi.
	f, err := os.CreateTemp(dir, "tes")
	if err != nil {
		return nil, err
	}
	f.Close()
	os.Remove(f.Name())
	return &Store{dir: dir, logDir: filepath.Join(dir, "log")}, nil
}

func (s *Store) logPath(day string) string { return filepath.Join(s.logDir, logName(day)) }
func (s *Store) eventPath() string         { return filepath.Join(s.dir, "riwayat-koneksi.txt") }

func appendFile(path, text string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = f.WriteString(text)
	return errors.Join(err, f.Sync(), f.Close())
}

func logName(day string) string { return "SMDR-" + day + ".txt" }

// Bila folder log tidak bisa ditulisi (drive lepas, server mati), baris disimpan
// di folder darurat dan digabungkan lagi begitu folder log kembali.
func (s *Store) emergencyDir() string { return filepath.Join(s.dir, "log-darurat") }

func (s *Store) flushEmergency() error {
	files, _ := filepath.Glob(filepath.Join(s.emergencyDir(), "SMDR-*.txt"))
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		if err := s.appendLog(filepath.Base(f), string(b)); err != nil {
			return err
		}
		if err := os.Remove(f); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) appendLog(name, text string) error {
	if err := os.MkdirAll(s.logDir, 0o755); err != nil {
		return err
	}
	return appendFile(filepath.Join(s.logDir, name), text)
}

// Append langsung menulis ke disk, satu file per tanggal panggilan.
func (s *Store) Append(line string) {
	day := time.Now()
	if t, ok := recordDate(line); ok {
		day = t
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	name := logName(day.Format("2006-01-02"))
	err := s.flushEmergency()
	if err == nil {
		err = s.appendLog(name, line+"\r\n")
	}
	s.logErr = ""
	if err == nil {
		return
	}
	s.logErr = "Folder log tidak bisa ditulisi. Log baru disimpan sementara di " + s.emergencyDir() + " dan digabungkan otomatis setelah folder kembali"
	if e := os.MkdirAll(s.emergencyDir(), 0o755); e == nil {
		err = appendFile(filepath.Join(s.emergencyDir(), name), line+"\r\n")
	}
	if err != nil {
		s.logErr = "Log gagal disimpan ke disk: " + err.Error()
	}
}

// RetryEmergency mencoba menggabungkan log darurat; dipanggil berkala.
func (s *Store) RetryEmergency() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.logErr != "" && s.flushEmergency() == nil {
		if _, err := os.Stat(s.logDir); err == nil {
			s.logErr = ""
		}
	}
}

func (s *Store) LogDir() string { s.mu.Lock(); defer s.mu.Unlock(); return s.logDir }

// UseLogDir dipakai saat aplikasi dibuka. Folder yang belum terjangkau tidak diganti diam-diam.
func (s *Store) UseLogDir(dir string) {
	if dir == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.logDir = dir
	if _, err := os.Stat(dir); err != nil {
		s.logErr = "Folder log " + dir + " tidak ditemukan. Log lama belum bisa ditampilkan"
	}
}

// ChangeLogDir pindah ke folder baru. File disalin dan diperiksa dulu, baru yang lama dihapus.
func (s *Store) ChangeLogDir(dir string, move bool, save func(string) error) (int, error) {
	dir = filepath.Clean(strings.TrimSpace(dir))
	if !filepath.IsAbs(dir) {
		return 0, errors.New("Tulis alamat folder lengkap, misalnya D:\\Log PABX")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return 0, errors.New("Folder tidak bisa dibuat: " + err.Error())
	}
	t, err := os.CreateTemp(dir, "tes")
	if err != nil {
		return 0, errors.New("Folder tidak bisa ditulisi: " + err.Error())
	}
	t.Close()
	os.Remove(t.Name())
	x, e1 := os.Stat(dir)
	if y, e2 := os.Stat(s.logDir); e1 == nil && e2 == nil && os.SameFile(x, y) {
		return 0, errors.New("Folder itu sudah dipakai sekarang")
	}
	var src, made []string
	undo := func() {
		for _, f := range made {
			os.Remove(f)
		}
	}
	if move {
		if err := s.flushEmergency(); err != nil {
			return 0, errors.New("Folder log lama tidak bisa dibaca: " + err.Error())
		}
		if _, err := os.Stat(s.logDir); err != nil {
			return 0, errors.New("Folder log lama tidak bisa dibaca: " + err.Error())
		}
		src, _ = filepath.Glob(filepath.Join(s.logDir, "SMDR-*.txt"))
		for _, f := range src {
			b, err := os.ReadFile(f)
			if err != nil {
				undo()
				return 0, errors.New("Gagal membaca " + filepath.Base(f) + ": " + err.Error())
			}
			to := filepath.Join(dir, filepath.Base(f))
			if old, err := os.ReadFile(to); err == nil {
				if bytes.Equal(old, b) {
					continue
				}
				undo()
				return 0, errors.New("Folder tujuan sudah berisi " + filepath.Base(f) + " dengan isi berbeda. Pilih folder lain, atau matikan pilihan memindahkan log lama")
			}
			made = append(made, to)
			err = appendFile(to, string(b))
			if back, e := os.ReadFile(to); err != nil || e != nil || !bytes.Equal(back, b) {
				undo()
				return 0, errors.New("Gagal menyalin " + filepath.Base(f) + ". Log lama tidak berubah")
			}
		}
	}
	if err := save(dir); err != nil {
		undo()
		return 0, errors.New("Gagal menyimpan pengaturan: " + err.Error())
	}
	s.logDir, s.logErr = dir, ""
	for _, f := range src {
		os.Remove(f)
	}
	return len(src), nil
}

// dayLines membaca log satu tanggal, termasuk yang masih di folder darurat.
func (s *Store) dayLines(day string) []string {
	return append(readLines(s.logPath(day)), readLines(filepath.Join(s.emergencyDir(), logName(day)))...)
}

func (s *Store) Event(kind, text string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.eventSeq++
	err := appendFile(s.eventPath(), time.Now().Format("2006-01-02 15:04:05")+"\t"+kind+"\t"+text+"\r\n")
	s.eventErr = ""
	if err != nil {
		s.eventErr = "Riwayat koneksi gagal disimpan: " + err.Error()
	}
}

func (s *Store) EventSeq() int64 { s.mu.Lock(); defer s.mu.Unlock(); return s.eventSeq }
func (s *Store) DiskError() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.logErr != "" {
		return s.logErr
	}
	return s.eventErr
}

func readLines(path string) []string {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if l := strings.TrimRight(sc.Text(), "\r"); l != "" {
			out = append(out, l)
		}
	}
	return out
}

func (s *Store) Read(from, to time.Time) []Record {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Record{}
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		for _, l := range s.dayLines(d.Format("2006-01-02")) {
			out = append(out, parseLine(l))
		}
	}
	return out
}

// Events mengembalikan kejadian terbaru lebih dulu.
func (s *Store) Events(limit int) []Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	lines := readLines(s.eventPath())
	out := []Event{}
	for i := len(lines) - 1; i >= 0 && len(out) < limit; i-- {
		if p := strings.SplitN(lines[i], "\t", 3); len(p) == 3 {
			out = append(out, Event{p[0], p[1], p[2]})
		}
	}
	return out
}

func (s *Store) LoadConfig() Config {
	c := Config{Port: 2300, User: "SMDR", AutoConnect: true}
	b, err := os.ReadFile(filepath.Join(s.dir, "config.json"))
	if err != nil || json.Unmarshal(b, &c) != nil {
		return c
	}
	if raw, err := base64.StdEncoding.DecodeString(c.Secret); err == nil && len(raw) > 0 {
		if p, err := unprotect(raw); err == nil {
			c.Password = string(p)
		}
	}
	return c
}

func (s *Store) SaveConfig(c Config) error {
	c.Secret = ""
	if c.Password != "" {
		enc, err := protect([]byte(c.Password))
		if err != nil {
			return err
		}
		c.Secret = base64.StdEncoding.EncodeToString(enc)
	}
	b, _ := json.MarshalIndent(c, "", "  ")
	p := filepath.Join(s.dir, "config.json")
	if err := os.WriteFile(p+".baru", b, 0o600); err != nil {
		return err
	}
	return os.Rename(p+".baru", p)
}
