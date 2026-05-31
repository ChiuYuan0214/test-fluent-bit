package main

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
)

const (
	defaultConsumerServerPort = ":8086"
	defaultConsumerLogPath    = "../logs/consumer.log"
	MOCK_FLAG                 = true
)

func doMock() (err error) {
	if MOCK_FLAG {
		err = errors.New("mock error!")
	}

	return
}

func main() {
	serverPort := envOrDefault("CONSUMER_SERVER_PORT", defaultConsumerServerPort)
	logPath := envOrDefault("CONSUMER_LOG_PATH", defaultConsumerLogPath)

	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		log.Println("log file open error:", err)
		return
	}
	defer logFile.Close()

	route := gin.Default()
	var fLock sync.Mutex

	route.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	route.POST("/log", func(c *gin.Context) {
		body, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		if err = doMock(); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		if len(body) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "empty payload",
			})
			return
		}

		lines := decodeLogLines(body)
		if len(lines) == 0 {
			lines = []string{strings.TrimRight(string(body), "\n")}
		}

		var sb strings.Builder
		for _, line := range lines {
			if line == "" {
				continue
			}
			sb.WriteString(strings.TrimRight(line, "\n"))
			sb.WriteByte('\n')
		}
		fLock.Lock()
		_, err = logFile.WriteString(sb.String())
		fLock.Unlock()

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	if err := route.Run(serverPort); err != nil {
		log.Fatal(err)
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func decodeLogLines(body []byte) []string {
	type fluentBitRecord struct {
		Log string `json:"log"`
	}

	var arrayPayload []fluentBitRecord
	if err := json.Unmarshal(body, &arrayPayload); err == nil {
		lines := make([]string, 0, len(arrayPayload))
		for _, record := range arrayPayload {
			if record.Log != "" {
				lines = append(lines, record.Log)
			}
		}
		return lines
	}

	var singlePayload fluentBitRecord
	if err := json.Unmarshal(body, &singlePayload); err == nil && singlePayload.Log != "" {
		return []string{singlePayload.Log}
	}

	return nil
}
