package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	msgpack "github.com/vmihailenco/msgpack/v5"
)

const defaultInput = "state/storage/rejected/*.flb"

// Fluent Bit encodes EventTime as msgpack ext type 0.
type eventTime struct {
	time.Time
}

func (*eventTime) MarshalMsgpack() ([]byte, error) {
	return nil, errors.New("marshal is not supported")
}

func (tm *eventTime) UnmarshalMsgpack(b []byte) error {
	if len(b) != 8 {
		return fmt.Errorf("invalid EventTime length: %d", len(b))
	}

	sec := binary.BigEndian.Uint32(b[:4])
	nsec := binary.BigEndian.Uint32(b[4:8])
	tm.Time = time.Unix(int64(sec), int64(nsec))
	return nil
}

type decodedRecord struct {
	File      string                 `json:"file"`
	Index     int                    `json:"index"`
	Timestamp string                 `json:"timestamp"`
	Meta      map[string]interface{} `json:"meta,omitempty"`
	Record    map[string]interface{} `json:"record,omitempty"`
	Log       string                 `json:"log,omitempty"`
}

func main() {
	input := flag.String("input", defaultInput, "file, directory, or glob to decode")
	logsOnly := flag.Bool("logs-only", false, "print only the recovered log lines")
	pretty := flag.Bool("pretty", false, "pretty-print JSON output")
	limit := flag.Int("limit", 0, "max records per file (0 = no limit)")
	flag.Parse()

	msgpack.RegisterExt(0, (*eventTime)(nil))

	paths, err := resolveInputs(*input)
	if err != nil {
		exitf("resolve input: %v", err)
	}
	if len(paths) == 0 {
		exitf("no .flb files matched %q", *input)
	}

	for _, path := range paths {
		if err := dumpFile(path, *logsOnly, *pretty, *limit); err != nil {
			exitf("decode %s: %v", path, err)
		}
	}
}

func dumpFile(path string, logsOnly, pretty bool, limit int) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	records, err := decodeChunk(data, path, limit)
	if err != nil {
		return err
	}

	if logsOnly {
		for _, record := range records {
			if record.Log != "" {
				fmt.Println(record.Log)
			}
		}
		return nil
	}

	encoder := json.NewEncoder(os.Stdout)
	if pretty {
		encoder.SetIndent("", "  ")
	}
	for _, record := range records {
		if err := encoder.Encode(record); err != nil {
			return err
		}
	}

	return nil
}

func decodeChunk(data []byte, path string, limit int) ([]decodedRecord, error) {
	const headerLength = 24
	if len(data) <= headerLength {
		return nil, fmt.Errorf("file too small for fluent-bit chunk header: %d bytes", len(data))
	}

	decoder := msgpack.NewDecoder(bytes.NewReader(data[headerLength:]))
	records := make([]decodedRecord, 0, 64)

	for index := 0; ; index++ {
		if limit > 0 && len(records) >= limit {
			break
		}

		var value interface{}
		if err := decoder.Decode(&value); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, fmt.Errorf("msgpack decode at record %d: %w", index, err)
		}

		record, err := normalizeRecord(path, index, value)
		if err != nil {
			if isTrailingPadding(value, index, decoder.Buffered()) {
				break
			}
			return nil, err
		}
		records = append(records, record)
	}

	return records, nil
}

func isTrailingPadding(value interface{}, index int, remaining io.Reader) bool {
	intValue, ok := value.(int8)
	if !ok || intValue != 0 || index == 0 {
		return false
	}

	rest, err := io.ReadAll(remaining)
	if err != nil {
		return false
	}

	for _, b := range rest {
		if b != 0 {
			return false
		}
	}
	return true
}

func normalizeRecord(path string, index int, value interface{}) (decodedRecord, error) {
	topLevel, ok := value.([]interface{})
	if !ok || len(topLevel) != 2 {
		return decodedRecord{}, fmt.Errorf("unexpected top-level record shape at index %d: %T", index, value)
	}

	timeAndMeta, ok := topLevel[0].([]interface{})
	if !ok || len(timeAndMeta) != 2 {
		return decodedRecord{}, fmt.Errorf("unexpected event envelope at index %d: %T", index, topLevel[0])
	}

	timestamp, err := formatTimestamp(timeAndMeta[0])
	if err != nil {
		return decodedRecord{}, fmt.Errorf("invalid timestamp at index %d: %w", index, err)
	}

	meta, ok := timeAndMeta[1].(map[string]interface{})
	if !ok {
		return decodedRecord{}, fmt.Errorf("unexpected meta type at index %d: %T", index, timeAndMeta[1])
	}

	recordMap, ok := topLevel[1].(map[string]interface{})
	if !ok {
		return decodedRecord{}, fmt.Errorf("unexpected record type at index %d: %T", index, topLevel[1])
	}

	logLine := ""
	if raw, ok := recordMap["log"].(string); ok {
		logLine = raw
	}

	return decodedRecord{
		File:      path,
		Index:     index,
		Timestamp: timestamp,
		Meta:      meta,
		Record:    recordMap,
		Log:       logLine,
	}, nil
}

func formatTimestamp(value interface{}) (string, error) {
	switch typed := value.(type) {
	case *eventTime:
		return typed.UTC().Format(time.RFC3339Nano), nil
	case time.Time:
		return typed.UTC().Format(time.RFC3339Nano), nil
	default:
		return "", fmt.Errorf("unsupported timestamp type %T", value)
	}
}

func resolveInputs(input string) ([]string, error) {
	info, err := os.Stat(input)
	if err == nil {
		if info.IsDir() {
			return filepath.Glob(filepath.Join(input, "*.flb"))
		}
		return []string{input}, nil
	}
	if !os.IsNotExist(err) {
		return nil, err
	}

	matches, err := filepath.Glob(input)
	if err != nil {
		return nil, err
	}
	sort.Strings(matches)
	return filterFLB(matches), nil
}

func filterFLB(paths []string) []string {
	filtered := make([]string, 0, len(paths))
	for _, path := range paths {
		if strings.HasSuffix(path, ".flb") {
			filtered = append(filtered, path)
		}
	}
	return filtered
}

func exitf(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
