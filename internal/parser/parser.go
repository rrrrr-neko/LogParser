package parser

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"time"
)

type LogEntry struct {
	IP        string
	Timestamp *time.Time
	Method    string
	Path      string
	Status    int
}

func ReadLines(filePath string) ([]LogEntry, error) {
	fmt.Println("==== Read sample.log ====")
	file, err := os.Open(filePath)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	var entries []LogEntry

	sc := bufio.NewScanner(file)
	for sc.Scan() {
		line := sc.Text()

		entry, err := parse(line)
		if err != nil {
			fmt.Println("skip line:", err)
			continue
		}

		entries = append(entries, entry)
	}

	if err := sc.Err(); err != nil {
		return nil, err
	}

	return entries, nil
}

func parse(line string) (LogEntry, error) {
	var logItem LogEntry
	ipRegex := regexp.MustCompile(`(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)`)
	// dateRegex := regexp.MustCompile(`\[(\d{2}/\w{3}/\d{4}:\d{2}:\d{2}:\d{2} \+\d{4})\]`)
	requestRegex := regexp.MustCompile(`"([A-Z]+) ([^"]+?) HTTP/\d\.\d"`)
	// pathRegex := regexp.MustCompile(`"[A-Z]+ ([^"]+?) HTTP/\d\.\d"`)
	statusRegex := regexp.MustCompile(`" HTTP/\d\.\d" (\d{3}) `)

	ip := ipRegex.FindString(line)
	if ip == "" {
		return LogEntry{}, fmt.Errorf("ip not found")
	}

	// date := dateRegex.FindString(line)
	request := requestRegex.FindString(line)
	status, _ := strconv.Atoi(statusRegex.FindString(line)) //!!! Не работает корректно!!!
	// path := pathRegex.FindString(line)

	logItem.IP = ip
	// logItem.Timestamp = date
	logItem.Method = request
	// logItem.Path = path
	logItem.Status = status
	return logItem, nil
}
