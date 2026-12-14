package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	profileDir      = "profiles"
	warmupDuration  = 20 * time.Second
	profileDuration = 30 * time.Second

	totalDuration = warmupDuration + profileDuration
)

func main() {

	akvaAddress := os.Getenv("AKVA_ADDRESS")
	host, port, err := net.SplitHostPort(akvaAddress)
	if err != nil {
		log.Fatalf("split adress into host and port error: %v", err)
	}
	profileDir := fmt.Sprintf("%s_%s", profileDir, rand.Int())

	if err := createProfileDirIfNotExists(profileDir); err != nil {
		log.Fatalf("create profile dir error: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cpuProfileFile, err := os.Create(filepath.Join(profileDir, "cpu.pprof"))
	if err != nil {
		log.Fatalf("create file for CPU profile error: %v", err)
	}
	heapProfileFile, err := os.Create(filepath.Join(profileDir, "heap.pprof"))
	if err != nil {
		log.Fatalf("create file for Heap profile error: %v", err)
	}

	var wg sync.WaitGroup

	thread, clients, requestPerClients := 1, 4, 100

	valuePerKeySize := 16 * 1024 * 1024 // 16 MB

	memtierCfg := newMemtierConfig(host, port, thread, clients, requestPerClients, valuePerKeySize, totalDuration)

	wg.Go(func() {
		runMemtier(ctx, memtierCfg)

	})

}

func createProfileDirIfNotExists(dir string) error {
	return os.MkdirAll(dir, 0o755)
}
