package main

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct{ ctx context.Context }

type Config struct {
	Name    string   `json:"name"`
	Dir     string   `json:"dir"`
	Servers []Server `json:"servers"`
	Refresh int      `json:"refresh"`
	AsiDir  string   `json:"asiDir"`
}

type Server struct {
	Name string `json:"name"`
	Addr string `json:"addr"`
}

type Status struct {
	Host    string `json:"host"`
	Online  bool   `json:"online"`
	Players int    `json:"players"`
	Max     int    `json:"max"`
	Ping    int    `json:"ping"`
	Jitter  int    `json:"jitter"`
	Loss    int    `json:"loss"`
}

func (a *App) startup(ctx context.Context) { a.ctx = ctx }

func configPath() string {
	d, _ := os.UserConfigDir()
	return filepath.Join(d, "ZeroBad", "config.json")
}

func (a *App) Load() (c Config) {
	b, err := os.ReadFile(configPath())
	if err == nil {
		_ = json.Unmarshal(b, &c)
	}
	return
}

func (a *App) Save(c Config) error {
	if err := os.MkdirAll(filepath.Dir(configPath()), 0o755); err != nil {
		return err
	}
	b, _ := json.Marshal(c)
	return os.WriteFile(configPath(), b, 0o600)
}

func (a *App) PickFolder() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: "Pilih folder"})
}

func (a *App) Play(name, dir, server string) error {
	if !regexp.MustCompile(`^[A-Za-z0-9.-]+:\d{1,5}$`).MatchString(server) {
		return errors.New("Alamat server harus IP:port, contoh 127.0.0.1:7777")
	}
	if !regexp.MustCompile(`^[A-Za-z0-9_\[\]().$@=]{3,20}$`).MatchString(name) {
		return errors.New("Nama harus 3-20 karakter tanpa spasi, contoh: Nama_Belakang")
	}
	for _, f := range []string{"gta_sa.exe", "samp.dll"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			return errors.New(f + " tidak ditemukan di folder GTA")
		}
	}
	for k, v := range map[string]string{"PlayerName": name, "gta_sa_exe": filepath.Join(dir, "gta_sa.exe")} {
		if err := exec.Command("reg", "add", `HKCU\Software\SAMP`, "/v", k, "/d", v, "/f").Run(); err != nil {
			return errors.New("Gagal menyimpan pengaturan SA-MP")
		}
	}
	return direct(name, dir, server)
}

// query mengirim satu paket query SA-MP ('i' info, 'p' ping).
func query(server string, op byte, extra []byte) ([]byte, time.Duration, error) {
	addr, err := net.ResolveUDPAddr("udp4", server)
	if err != nil {
		return nil, 0, err
	}
	c, err := net.DialUDP("udp4", nil, addr)
	if err != nil {
		return nil, 0, err
	}
	defer c.Close()
	p := append([]byte("SAMP"), addr.IP.To4()...)
	p = binary.LittleEndian.AppendUint16(p, uint16(addr.Port))
	p = append(append(p, op), extra...)
	c.SetDeadline(time.Now().Add(time.Second))
	start := time.Now()
	if _, err = c.Write(p); err != nil {
		return nil, 0, err
	}
	buf := make([]byte, 2048)
	n, err := c.Read(buf)
	return buf[:n], time.Since(start), err
}

func (a *App) Status(server string) (s Status) {
	if r, _, err := query(server, 'i', nil); err == nil && len(r) >= 16 {
		s.Online = true
		s.Players = int(binary.LittleEndian.Uint16(r[12:]))
		s.Max = int(binary.LittleEndian.Uint16(r[14:]))
		if len(r) >= 20 {
			n := int(binary.LittleEndian.Uint32(r[16:]))
			if n >= 0 && n <= len(r)-20 {
				// Hostname SA-MP memakai ANSI, bukan UTF-8.
				h := make([]rune, n)
				for i, b := range r[20 : 20+n] {
					h[i] = rune(b)
				}
				s.Host = string(h)
			}
		}
	}
	const total = 10
	var ok, sum, diff, prev int
	for i := 0; i < total; i++ {
		if _, d, err := query(server, 'p', []byte{1, 2, 3, byte(i)}); err == nil {
			ms := int(d.Milliseconds())
			if ok > 0 {
				diff += max(ms-prev, prev-ms)
			}
			prev, sum, ok = ms, sum+ms, ok+1
		}
		time.Sleep(100 * time.Millisecond)
	}
	s.Loss = (total - ok) * 100 / total
	if ok > 0 {
		s.Ping = sum / ok
	}
	if ok > 1 {
		s.Jitter = diff / (ok - 1)
	}
	return
}
