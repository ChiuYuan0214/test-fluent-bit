package tool

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	fluentBitImageName     = "fluent-bit-local-test-image"
	fluentBitContainerName = "fluent-bit-local-test"
)

func buildFluentBitImage(ctx context.Context, rootDir string) error {
	cmd := exec.CommandContext(ctx, "docker", "build", "-t", fluentBitImageName, "-f", filepath.Join(rootDir, "fluent-bit", "Dockerfile"), rootDir)
	cmd.Env = commandEnv()
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func runFluentBitContainer(ctx context.Context, rootDir string) error {
	logsDir := filepath.Join(rootDir, "logs")
	stateDir := filepath.Join(rootDir, "state")
	runtimeLogsDir := filepath.Join(rootDir, "runtime-logs")

	cmd := exec.CommandContext(
		ctx,
		"docker", "run", "-d", "--rm",
		"--name", fluentBitContainerName,
		"-p", "2020:2020",
		"-v", fmt.Sprintf("%s:/logs", logsDir),
		"-v", fmt.Sprintf("%s:/fluent-bit/state", stateDir),
		"-v", fmt.Sprintf("%s:/fluent-bit-host-logs", runtimeLogsDir),
		"-e", fmt.Sprintf("PIPELINE_DRAIN_WAIT=%s", DurationFromEnv("PIPELINE_DRAIN_WAIT", 4*time.Second)),
		"-e", fmt.Sprintf("LOGROTATE_FORCE_INTERVAL_SECONDS=%d", max(1, int(DurationFromEnv("LOGROTATE_FORCE_INTERVAL", 10*time.Second)/time.Second))),
		fluentBitImageName,
	)
	cmd.Env = commandEnv()
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func stopFluentBit(_ ...string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "docker", "stop", "-t", "15", fluentBitContainerName)
	cmd.Env = commandEnv()
	output, err := cmd.CombinedOutput()
	if err == nil {
		return
	}
	if strings.Contains(string(output), "No such container") {
		return
	}
	log.Printf("stop fluent-bit container: %s", strings.TrimSpace(string(output)))
}

func removeFluentBitContainer() {
	cmd := exec.Command("docker", "rm", "-f", fluentBitContainerName)
	cmd.Env = commandEnv()
	output, err := cmd.CombinedOutput()
	if err == nil {
		return
	}
	if strings.Contains(string(output), "No such container") {
		return
	}
	log.Printf("remove fluent-bit container: %s", strings.TrimSpace(string(output)))
}

func StartFluentBit(ctx context.Context, rootDir string) (stop func(), err error) {
	removeFluentBitContainer()

	if err = buildFluentBitImage(ctx, rootDir); err != nil {
		err = fmt.Errorf("build fluent-bit image: %w", err)
		return
	}

	if err = runFluentBitContainer(ctx, rootDir); err != nil {
		err = fmt.Errorf("start fluent-bit: %w", err)
		return
	}

	if err = waitForHealth(ctx, "http://127.0.0.1:2020/api/v1/metrics/prometheus"); err != nil {
		stopFluentBit()
		err = fmt.Errorf("fluent-bit health check failed: %w", err)
		return
	}

	stop = func() {
		stopFluentBit()
	}

	return
}
