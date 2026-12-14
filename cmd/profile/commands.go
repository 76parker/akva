package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"runtime/pprof"
	"strconv"
	"strings"
	"time"
)

type memtierConfig struct {
	respHost string
	respPort string

	threads          int
	clients          int
	requestPerClient int

	valueSize int

	totalDuration time.Duration
}

func newMemtierConfig(
	respHost, respPort string,
	threads, clients, requestPerClient, valueSize int,
	totalDuration time.Duration) memtierConfig {

	return memtierConfig{
		respHost:         respHost,
		respPort:         respPort,
		threads:          threads,
		clients:          clients,
		requestPerClient: requestPerClient,
		valueSize:        valueSize,
		totalDuration:    totalDuration,
	}
}

func runMemtier(ctx context.Context, cfg memtierConfig) error {
	keyPrefix := strings.Repeat("k", 256)

	testTime := fmt.Sprintf("--test-time=%d", int(cfg.totalDuration.Seconds()))

	keyPrefix = fmt.Sprintf("--key-prefix=%s", keyPrefix)

	args := []string{
		"-s", cfg.respHost, // RESP server host
		"-p", strconv.Itoa(cfg.respPort), // RESP server port
		"-t", strconv.Itoa(cfg.threads), // Client threads
		"-c", strconv.Itoa(cfg.clients), // Clients number
		testTime,                          //  Testing duration
		"-d", strconv.Itoa(cfg.valueSize), // Value size per key
		keyPrefix, // Key
		"--hide-histogram",
	}

	cmd := exec.CommandContext(ctx, "memtier_benchmark", args...)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

func startCpuProfiling(ctx context.Context, file *os.File, duration time.Duration) error {
	if err := pprof.StartCPUProfile(file); err != nil {
		return err
	}
	time.Sleep(duration)

	pprof.StopCPUProfile()
	return nil
}

func writeHeapProfile(ctx context.Context, file *os.File) error {
	runtime.GC()
	return pprof.WriteHeapProfile(file)
}
