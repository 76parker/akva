package main

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

type memtierConfig struct {
	respHost, respPort string
	threads, clients   int
	valueSize          int
	totalDuration      time.Duration
}

func newMemtierConfig(host, port string, threads, clients, valueSize int, duration time.Duration) memtierConfig {
	return memtierConfig{host, port, threads, clients, valueSize, duration}
}

type loadProcess struct {
	done chan struct{}
	err  error // Written before done is closed.
}

func runMemtier(ctx context.Context, cfg memtierConfig, cancel context.CancelFunc) (*loadProcess, error) {
	args := []string{
		"-s", cfg.respHost,
		"-p", cfg.respPort,
		"-t", strconv.Itoa(cfg.threads),
		"-c", strconv.Itoa(cfg.clients),
		fmt.Sprintf("--test-time=%d", int(cfg.totalDuration.Seconds())),
		"-d", strconv.Itoa(cfg.valueSize),
		"--key-prefix=" + strings.Repeat("k", 256),
	}
	cmd := exec.CommandContext(ctx, "memtier_benchmark", args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	load := &loadProcess{done: make(chan struct{})}
	go func() {
		load.err = cmd.Wait()
		close(load.done)
		cancel()
	}()
	return load, nil
}

func collectProfile(ctx context.Context, address, kind string, duration time.Duration, output string) error {
	u := url.URL{Scheme: "http", Host: address, Path: "/debug/pprof/" + kind}
	query := u.Query()
	if kind == "profile" {
		query.Set("seconds", strconv.Itoa(int(duration.Seconds())))
	} else if kind == "heap" {
		query.Set("gc", "1")
	}
	u.RawQuery = query.Encode()
	cmd := exec.CommandContext(ctx, "go", "tool", "pprof", "-proto", "-output="+output, u.String())
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}
