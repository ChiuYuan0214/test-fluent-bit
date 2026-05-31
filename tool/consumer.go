package tool

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

func StartConsumer(ctx context.Context, binDir string) (stop func(), err error) {
	rootDir, err := ResolveProjectRoot()
	if err != nil {
		return
	}

	// if err = ensureTCPPortAvailable(":8086"); err != nil {
	// 	err = fmt.Errorf("consumer preflight failed: %w", err)
	// 	return
	// }

	consumerBinaryPath := filepath.Join(binDir, "consumer")
	if err = buildHostGoBinary(ctx, filepath.Join(rootDir, "consumer"), consumerBinaryPath); err != nil {
		err = fmt.Errorf("build consumer binary: %w", err)
		return
	}

	logsDir := filepath.Join(rootDir, "logs")
	consumerLogPath := filepath.Join(logsDir, "consumer.log")

	consumerCmd := execCommandInProcessGroup(consumerBinaryPath)
	consumerCmd.Dir = rootDir
	consumerCmd.Stdout = os.Stdout
	consumerCmd.Stderr = os.Stderr
	consumerCmd.Env = append(os.Environ(),
		"CONSUMER_SERVER_PORT=:8086",
		fmt.Sprintf("CONSUMER_LOG_PATH=%s", consumerLogPath),
	)

	if err = consumerCmd.Start(); err != nil {
		err = fmt.Errorf("start consumer: %w", err)
		return
	}

	if err = waitForHealth(ctx, "http://127.0.0.1:8086/health"); err != nil {
		stopProcess(consumerCmd)
		err = fmt.Errorf("consumer health check failed: %w", err)
		return
	}

	stop = func() {
		stopProcess(consumerCmd)
	}

	return
}
