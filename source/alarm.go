package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Entry adalah satu kode dari "List of Errors and Solutions" Panasonic.
type Entry struct {
	Code string `json:"code"`
	Info bool   `json:"info"` // hanya pemberitahuan
	Rec  string `json:"rec"`  // kode yang menandakan gangguan ini pulih
}

var kamus = func() map[string]Entry {
	b, _ := web.ReadFile("web/kamus.json")
	var l []Entry
	if err := json.Unmarshal(b, &l); err != nil {
		panic(err)
	}
	m := map[string]Entry{}
	for _, e := range l {
		m[e.Code] = e
	}
	return m
}()

type Alarm struct {
	Date  string `json:"date"`
	Time  string `json:"time"`
	Level string `json:"level"` // Mayor atau Minor
	Code  string `json:"code"`
	Sub   string `json:"sub"`
	Msg   string `json:"msg"`
	Raw   string `json:"raw"`
	State string `json:"state"` // aktif, pulih, ditangani, info
	ID    string `json:"id"`    // kode dan sub code
	Mark  string `json:"mark"`  // penanda kejadian, dipakai saat ditandai ditangani
}

const alarmDays = 90

func (s *Store) ackPath() string { return filepath.Join(s.dir, "alarm-ditangani.json") }

func (s *Store) acks() map[string]string {
	m := map[string]string{}
	if b, err := os.ReadFile(s.ackPath()); err == nil {
		json.Unmarshal(b, &m)
	}
	return m
}

// Ack menandai kejadian sampai mark sebagai sudah ditangani. Kejadian baru tetap muncul.
func (s *Store) Ack(marks map[string]string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.acks()
	for id, mark := range marks {
		if mark > m[id] {
			m[id] = mark
		}
	}
	b, _ := json.MarshalIndent(m, "", " ")
	if err := os.WriteFile(s.ackPath()+".baru", b, 0o644); err != nil {
		return err
	}
	return os.Rename(s.ackPath()+".baru", s.ackPath())
}

// Alarms membaca alarm 90 hari terakhir, urut dari yang terlama.
func (s *Store) Alarms(now time.Time) []Alarm {
	s.mu.Lock()
	defer s.mu.Unlock()
	out, nth := []Alarm{}, map[string]int{}
	for i := alarmDays; i >= -1; i-- {
		day := now.AddDate(0, 0, -i).Format("2006-01-02")
		for _, l := range s.dayLines(day) {
			if !strings.Contains(l, " ALM ") {
				continue
			}
			r := parseLine(l)
			if r.Type != "Alarm" {
				continue
			}
			a := Alarm{Date: r.Date, Time: r.Time, Level: r.Level, Code: r.Code, Sub: r.Sub, Msg: r.Name, Raw: l, ID: r.Code + "|" + r.Sub}
			t := a.Date + " " + a.Time
			nth[a.ID+t]++
			a.Mark = fmt.Sprintf("%s #%04d", t, nth[a.ID+t])
			out = append(out, a)
		}
	}
	acks := s.acks()
	recovered := map[string]bool{} // kode pulih yang muncul lebih baru
	for i := len(out) - 1; i >= 0; i-- {
		a := &out[i]
		e := kamus[a.Code]
		switch {
		case e.Info:
			a.State = "info"
			recovered[a.ID] = true
		case a.Code == "510" || (e.Rec != "" && recovered[e.Rec+"|"+a.Sub]):
			// 510 baru bisa diterima setelah SMDR tersambung lagi, jadi pasti sudah pulih.
			a.State = "pulih"
		case a.Mark <= acks[a.ID]:
			a.State = "ditangani"
		default:
			a.State = "aktif"
		}
	}
	return out
}
