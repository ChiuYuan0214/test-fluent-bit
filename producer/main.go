package main

import (
	"context"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/google/uuid"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// logFile, err := os.OpenFile("../logs/producer.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	// if err != nil {
	// 	log.Println("log file open error:", err)
	// 	return
	// }
	// defer logFile.Close()

	log.SetOutput(os.Stdout)

	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()

	log.Println("[Producer] start writing logs ...")

	var count uint64

	for {
		select {
		case <-ctx.Done():
			log.Printf("[Producer] stopped. count: %d. \n", count)
			return

		case <-ticker.C:
			// logFile.WriteString(generateLogLine())
			log.Println(generateLogLine())
			count++
		}
	}
}

func generateLogLine() string {
	text := randomText()

	return fmt.Sprintf(
		`Fluentd-PUID: "%d" "%s" "%d" "%s"`,
		rand.Uint(),
		uuid.NewString(),
		rand.Uint(),
		text,
	)
}

func randomText() string {
	values := []string{
		"CMoney-AdId",
		"ebarcode",
		"device-id",
		"web-client",
		"ios-client",
		"android-client",
	}

	return values[rand.IntN(len(values))]
}
