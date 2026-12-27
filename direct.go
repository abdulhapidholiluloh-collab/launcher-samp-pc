package main

import (
	_ "embed"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// inject.bin dibuat dari folder inject (lihat README).
//
//go:embed inject.bin
var injector []byte

// plugins mengembalikan semua .asi di folder yang dipilih pengguna.
func plugins(folder string) (list []string) {
	if folder == "" {
		return
	}
	files, _ := os.ReadDir(folder)
	for _, f := range files {
		if !f.IsDir() && strings.EqualFold(filepath.Ext(f.Name()), ".asi") {
			list = append(list, filepath.Join(folder, f.Name()))
		}
	}
	return
}

func direct(name, dir, server string) error {
	addr, err := net.ResolveUDPAddr("udp4", server)
	if err != nil {
		return errors.New("Alamat server tidak bisa dibaca")
	}
	helper := filepath.Join(filepath.Dir(configPath()), "inject.exe")
	if err := os.MkdirAll(filepath.Dir(helper), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(helper, injector, 0o755); err != nil {
		return errors.New("Gagal menulis inject.exe, cek antivirus")
	}
	_, port, _ := net.SplitHostPort(server)
	args := append([]string{dir, name, addr.IP.String(), port}, plugins((&App{}).Load().AsiDir)...)
	out, err := exec.Command(helper, args...).Output()
	if err != nil {
		if len(out) > 0 {
			return errors.New(string(out))
		}
		return errors.New("Mode langsung gagal: " + err.Error())
	}
	return nil
}
