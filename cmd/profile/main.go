package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

const (
	profileDir      = "profiles"
	warmupDuration  = 20 * time.Second
	profileDuration = 30 * time.Second
	// Allow time for pprof to start and collect the heap while the load is active.
	loadDuration = warmupDuration + profileDuration + 10*time.Second
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	host, port, err := net.SplitHostPort(os.Getenv("AKVA_ADDRESS"))
	if err != nil {
		return fmt.Errorf("split Akva address into host and port: %w", err)
	}
	profilerAddress := os.Getenv("AKVA_PROFILER_ADDRES")
	if _, _, err := net.SplitHostPort(profilerAddress); err != nil {
		return fmt.Errorf("split profiler address into host and port: %w", err)
	}

	dir, err := os.MkdirTemp(".", profileDir+"_")
	if err != nil {
		return fmt.Errorf("create profile directory: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, loadDuration+20*time.Second)
	defer cancel()
	cfg := newMemtierConfig(host, port, 1, 4, 1024, loadDuration)
	load, err := runMemtier(ctx, cfg, cancel)
	if err != nil {
		return fmt.Errorf("start memtier: %w", err)
	}
	defer func() {
		cancel()
		<-load.done
	}()

	timer := time.NewTimer(warmupDuration)
	defer timer.Stop()
	select {
	case <-timer.C:
	case <-ctx.Done():
		return loadOrContextError(ctx, load)
	}

	if err := collectProfile(ctx, profilerAddress, "profile", profileDuration, filepath.Join(dir, "cpu.pprof")); err != nil {
		return profileError(ctx, load, "CPU", err)
	}
	if err := collectProfile(ctx, profilerAddress, "heap", 0, filepath.Join(dir, "heap.pprof")); err != nil {
		return profileError(ctx, load, "heap", err)
	}

	// A completed load before both profiles have been collected invalidates them.
	select {
	case <-load.done:
		return loadOrContextError(ctx, load)
	default:
	}

	select {
	case <-load.done:
		if load.err != nil {
			return fmt.Errorf("memtier failed: %w", load.err)
		}
	case <-ctx.Done():
		select {
		case <-load.done:
			if load.err != nil {
				return fmt.Errorf("memtier failed: %w", load.err)
			}
		default:
			return ctx.Err()
		}
	}
	fmt.Printf("Profiles saved in %s\n", dir)
	return nil
}

func loadOrContextError(ctx context.Context, load *loadProcess) error {
	select {
	case <-load.done:
		if load.err != nil {
			return fmt.Errorf("memtier failed: %w", load.err)
		}
		return fmt.Errorf("memtier stopped before profile collection finished")
	default:
		return ctx.Err()
	}
}

func profileError(ctx context.Context, load *loadProcess, name string, err error) error {
	if ctx.Err() != nil {
		return loadOrContextError(ctx, load)
	}
	return fmt.Errorf("collect %s profile: %w", name, err)
}
