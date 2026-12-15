//go:build !windows

package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

func socket() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "hdu-course")
	if err = os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	st, err := os.Lstat(dir)
	if err != nil || !st.IsDir() || st.Mode().Perm()&077 != 0 || int(st.Sys().(*syscall.Stat_t).Uid) != os.Getuid() {
		return "", errors.New("控制目录需要属于当前用户且权限为 0700")
	}
	return filepath.Join(dir, "control.sock"), nil
}

func listenLocal() (net.Listener, error) {
	path, e := socket()
	if e != nil {
		return nil, e
	}
	if c, err := net.DialTimeout("unix", path, time.Second); err == nil {
		c.Close()
		return nil, errors.New("已有运行实例")
	} else if errors.Is(err, syscall.ECONNREFUSED) {
		if err = os.Remove(path); err != nil {
			return nil, err
		}
	}
	return net.Listen("unix", path)
}

func dialLocal(ctx context.Context) (net.Conn, error) {
	path, e := socket()
	if e != nil {
		return nil, e
	}
	return (&net.Dialer{}).DialContext(ctx, "unix", path)
}

func memoryMB() float64 {
	f, e := os.Open("/proc/self/statm")
	if e != nil {
		return 0
	}
	defer f.Close()
	var size, rss int64
	fmt.Fscan(f, &size, &rss)
	return float64(rss*int64(os.Getpagesize())) / (1 << 20)
}
