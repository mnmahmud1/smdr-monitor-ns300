// SMDR Monitor: pengganti HyperTerminal untuk menarik log SMDR Panasonic KX-NS300.
package main

import (
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

//go:embed web
var web embed.FS

const appID = "smdr-monitor"

func main() {
	background := flag.Bool("background", false, "jalan tanpa membuka browser")
	addr := flag.String("listen", "127.0.0.1:8730", "alamat halaman lokal")
	dataDir := flag.String("data", "", "folder data")
	flag.Parse()
	url := "http://" + *addr + "/"

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		// Sudah berjalan: cukup buka halamannya, jangan buat koneksi PABX kedua.
		cl := http.Client{Timeout: 3 * time.Second}
		if r, e := cl.Get(url + "api/id"); e == nil {
			b, _ := io.ReadAll(io.LimitReader(r.Body, 64))
			r.Body.Close()
			if string(b) == appID {
				openURL(url)
				return
			}
		}
		fatalBox("Tidak bisa membuka " + *addr + " karena dipakai program lain.\n\n" + err.Error())
		os.Exit(1)
	}

	dir := *dataDir
	if dir == "" {
		exe, _ := os.Executable()
		dir = filepath.Join(filepath.Dir(exe), "data")
	}
	store, err := newStore(dir)
	if err != nil {
		base, _ := os.UserConfigDir()
		dir = filepath.Join(base, "SMDR Monitor")
		if store, err = newStore(dir); err != nil {
			fatalBox("Folder data tidak bisa ditulisi:\n" + err.Error())
			os.Exit(1)
		}
	}

	var cfgMu sync.Mutex
	cfg := store.LoadConfig()
	store.UseLogDir(cfg.LogDir)
	go func() {
		for range time.Tick(30 * time.Second) {
			store.RetryEmergency()
		}
	}()
	client := newClient(store)
	if cfg.AutoConnect && cfg.Host != "" {
		client.Start(cfg)
	}

	mux := http.NewServeMux()
	reply := func(w http.ResponseWriter, v any) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		json.NewEncoder(w).Encode(v)
	}
	fail := func(w http.ResponseWriter, msg string) { http.Error(w, msg, http.StatusBadRequest) }

	static := func(path, file, ctype string) {
		b, _ := web.ReadFile("web/" + file)
		mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", ctype)
			w.Header().Set("Cache-Control", "no-cache")
			w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'")
			w.Write(b)
		})
	}
	static("/{$}", "index.html", "text/html; charset=utf-8")
	static("/app.css", "app.css", "text/css; charset=utf-8")
	static("/app.js", "app.js", "text/javascript; charset=utf-8")
	static("/kamus.json", "kamus.json", "application/json; charset=utf-8")
	static("/inter.woff2", "inter.woff2", "font/woff2")
	mux.HandleFunc("GET /api/id", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, appID) })
	mux.HandleFunc("GET /api/status", func(w http.ResponseWriter, r *http.Request) { reply(w, client.Status()) })
	mux.HandleFunc("GET /api/events", func(w http.ResponseWriter, r *http.Request) { reply(w, store.Events(5000)) })
	mux.HandleFunc("GET /api/log", func(w http.ResponseWriter, r *http.Request) {
		from, e1 := time.Parse("2006-01-02", r.URL.Query().Get("from"))
		to, e2 := time.Parse("2006-01-02", r.URL.Query().Get("to"))
		if e1 != nil || e2 != nil {
			fail(w, "Tanggal tidak valid")
			return
		}
		if to.Sub(from) > 366*24*time.Hour {
			fail(w, "Rentang tanggal maksimal satu tahun")
			return
		}
		reply(w, store.Read(from, to))
	})
	mux.HandleFunc("GET /api/config", func(w http.ResponseWriter, r *http.Request) {
		cfgMu.Lock()
		defer cfgMu.Unlock()
		// Password tidak pernah dikirim kembali ke halaman.
		reply(w, map[string]any{"host": cfg.Host, "port": cfg.Port, "user": cfg.User, "hasPassword": cfg.Password != "",
			"autoConnect": cfg.AutoConnect, "idleMinutes": cfg.IdleMinutes, "logDir": store.LogDir(), "defaultLogDir": filepath.Join(dir, "log")})
	})
	mux.HandleFunc("POST /api/config", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Config
			NewPassword string `json:"password"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&in); err != nil {
			fail(w, "Isian tidak valid")
			return
		}
		n := in.Config
		n.Host = strings.TrimSpace(n.Host)
		n.User = strings.TrimSpace(n.User)
		if n.Host == "" || strings.ContainsAny(n.Host, " /\\") {
			fail(w, "Isi alamat IP PABX, misalnya 192.168.1.10")
			return
		}
		if n.Port < 1 || n.Port > 65535 {
			fail(w, "Port harus antara 1 dan 65535")
			return
		}
		if n.IdleMinutes < 0 || n.IdleMinutes > 1440 {
			fail(w, "Batas idle harus antara 0 dan 1440 menit")
			return
		}
		cfgMu.Lock()
		defer cfgMu.Unlock()
		n.LogDir = cfg.LogDir
		n.Password = in.NewPassword
		if n.Password == "" {
			n.Password = cfg.Password
		}
		if err := store.SaveConfig(n); err != nil {
			http.Error(w, "Gagal menyimpan: "+err.Error(), 500)
			return
		}
		cfg = n
		client.Start(cfg)
		reply(w, true)
	})
	mux.HandleFunc("POST /api/connect", func(w http.ResponseWriter, r *http.Request) {
		cfgMu.Lock()
		defer cfgMu.Unlock()
		if cfg.Host == "" {
			fail(w, "Isi pengaturan PABX dulu")
			return
		}
		client.Start(cfg)
		reply(w, true)
	})
	mux.HandleFunc("POST /api/disconnect", func(w http.ResponseWriter, r *http.Request) { client.Stop(); reply(w, true) })
	mux.HandleFunc("POST /api/folder", func(w http.ResponseWriter, r *http.Request) {
		openFolder(store.LogDir())
		reply(w, true)
	})
	mux.HandleFunc("GET /api/dirs", func(w http.ResponseWriter, r *http.Request) {
		v, err := listDirs(r.URL.Query().Get("path"))
		if err != nil {
			fail(w, "Folder tidak bisa dibuka: "+err.Error())
			return
		}
		reply(w, v)
	})
	mux.HandleFunc("POST /api/logdir", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Path string
			Move bool
		}
		if json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&in) != nil {
			fail(w, "Isian tidak valid")
			return
		}
		cfgMu.Lock()
		defer cfgMu.Unlock()
		n, err := store.ChangeLogDir(in.Path, in.Move, func(d string) error {
			c := cfg
			c.LogDir = d
			if err := store.SaveConfig(c); err != nil {
				return err
			}
			cfg = c
			return nil
		})
		if err != nil {
			fail(w, err.Error())
			return
		}
		client.Touch()
		reply(w, n)
	})
	mux.HandleFunc("GET /api/alarms", func(w http.ResponseWriter, r *http.Request) { reply(w, store.Alarms(time.Now())) })
	mux.HandleFunc("POST /api/ack", func(w http.ResponseWriter, r *http.Request) {
		var in map[string]string
		if json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&in) != nil {
			fail(w, "Isian tidak valid")
			return
		}
		if err := store.Ack(in); err != nil {
			http.Error(w, "Gagal menyimpan: "+err.Error(), 500)
			return
		}
		client.Touch()
		reply(w, true)
	})
	mux.HandleFunc("POST /api/quit", func(w http.ResponseWriter, r *http.Request) {
		client.Stop()
		reply(w, true)
		go func() { time.Sleep(300 * time.Millisecond); os.Exit(0) }()
	})

	_, port, _ := net.SplitHostPort(*addr)
	guard := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Tolak situs lain yang mencoba mengakses halaman lokal ini.
		if r.Host != "127.0.0.1:"+port && r.Host != "localhost:"+port {
			http.Error(w, "ditolak", http.StatusForbidden)
			return
		}
		if r.Method == "POST" && r.Header.Get("X-SMDR") != "1" {
			http.Error(w, "ditolak", http.StatusForbidden)
			return
		}
		mux.ServeHTTP(w, r)
	})
	if !*background {
		openURL(url)
	}
	fmt.Println("SMDR Monitor:", url, "data:", dir)
	srv := http.Server{Handler: guard, ReadHeaderTimeout: 5 * time.Second}
	srv.Serve(ln)
}

type dirList struct {
	Path   string   `json:"path"`
	Parent string   `json:"parent"`
	Sep    string   `json:"sep"`
	Dirs   []string `json:"dirs"` // alamat lengkap
}

// listDirs menampilkan isi folder untuk pemilih folder. Alamat kosong: daftar drive.
func listDirs(path string) (dirList, error) {
	l := dirList{Path: path, Sep: string(filepath.Separator), Dirs: []string{}}
	if path == "" {
		l.Dirs = drives()
		return l, nil
	}
	if !filepath.IsAbs(path) {
		return l, fmt.Errorf("alamat harus lengkap")
	}
	path = filepath.Clean(path)
	es, err := os.ReadDir(path)
	if err != nil {
		return l, err
	}
	l.Path = path
	if p := filepath.Dir(path); p != path {
		l.Parent = p
	}
	for _, e := range es {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") && !strings.HasPrefix(e.Name(), "$") {
			l.Dirs = append(l.Dirs, filepath.Join(path, e.Name()))
		}
	}
	return l, nil
}
