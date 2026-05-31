package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"tester/tool"
	"time"
)

const (
	defaultRootRunDuration = time.Minute
	defaultStartupTimeout  = 10 * time.Minute
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() (err error) {
	runDuration := tool.DurationFromEnv("PIPELINE_RUN_DURATION", defaultRootRunDuration)
	startupCtx, startupCancel := context.WithTimeout(context.Background(), tool.DurationFromEnv("PIPELINE_STARTUP_TIMEOUT", defaultStartupTimeout))
	defer startupCancel()
	runCtx, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignals()

	rootDir, err := tool.ResolveProjectRoot()
	if err != nil {
		return
	}

	logsDir := filepath.Join(rootDir, "logs")
	stateDir := filepath.Join(rootDir, "state")
	binDir := filepath.Join(stateDir, "bin")
	runtimeLogsDir := filepath.Join(rootDir, "runtime-logs")
	consumerLogPath := filepath.Join(logsDir, "consumer.log")

	if err = tool.EnsureDirs(logsDir, stateDir, binDir, runtimeLogsDir); err != nil {
		return
	}

	if err = tool.EnsureFile(consumerLogPath); err != nil {
		return
	}

	stopConsumer, err := tool.StartConsumer(startupCtx, binDir)
	if err != nil {
		return
	}
	defer stopConsumer()

	stopFluentBit, err := tool.StartFluentBit(startupCtx, rootDir)
	if err != nil {
		return
	}
	defer stopFluentBit()

	log.Printf("pipeline started, running for %s", runDuration)

	runCtx, runCancel := context.WithTimeout(runCtx, runDuration)
	defer runCancel()
	<-runCtx.Done()

	log.Println("pipeline stopped")

	return
}
