package main

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"time"

	"log"

	"github.com/gin-gonic/gin"
	"golang.org/x/sys/unix"
)

var startTime time.Time

func init() {
	startTime = time.Now()
}

func uptime() time.Duration {
	return time.Since(startTime)
}

func getDiskSpaceInMB() uint64 {
	var stat unix.Statfs_t

	wd, err := os.Getwd()

	if err != nil {
		return 0
	}

	unix.Statfs(wd, &stat)

	return (stat.Bavail * uint64(stat.Bsize)) / uint64(math.Pow(1024, 2))
}

func getCurrState() []byte {
	curr_time := time.Now().UTC().Format(time.RFC3339)

	return fmt.Appendf(
		nil,
		"%s: uptime %s hours, free disk in root: %s MBytes",
		curr_time,
		fmt.Sprintf("%.2f", uptime().Hours()),
		fmt.Sprintf("%d", getDiskSpaceInMB()),
	)
}

func getHome(c *gin.Context) {
	c.Data(
		http.StatusOK,
		"text/plain; charset=utf-8",
		getCurrState(),
	)
}

func proxyLog(c *gin.Context) {
	// Proxy to storage service
	service2Target := "http://storage:3000/log"
	resp, err := http.Get(service2Target)
	if err != nil {
		log.Fatalln(err)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalln(err)
	}

	c.Data(
		http.StatusOK,
		"text/plain; charset=utf-8",
		fmt.Appendf(
			nil,
			"%s",
			body,
		),
	)
}

func proxyStatus(c *gin.Context) {
	stateStr := string(getCurrState())

	// Send to storage service
	storageTarget := "http://storage:3000/log"
	jsonStr := fmt.Appendf(
		nil,
		`{"log": "%s"}`,
		stateStr,
	)
	_, err := http.Post(
		storageTarget,
		"application/json",
		bytes.NewBuffer(jsonStr),
	)
	if err != nil {
		log.Fatalln(err)
	}

	filename := "/data/vstorage.txt"
	f, err := os.OpenFile(filename, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0644)
	if err != nil {
		panic(err)
	}

	defer f.Close()

	if _, err = f.WriteString(stateStr + "\n"); err != nil {
		panic(err)
	}

	// Proxy to service2 service
	service2Target := "http://service2:3000/status"
	resp, err := http.Get(service2Target)
	if err != nil {
		log.Fatalln(err)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalln(err)
	}

	c.Data(
		http.StatusOK,
		"text/plain; charset=utf-8",
		fmt.Appendf(
			nil,
			"%s\r\n%s",
			stateStr,
			body,
		),
	)
}

func main() {
	router := gin.Default()
	router.GET("", getHome)
	router.GET("/status", proxyStatus)
	router.GET("/log", proxyLog)

	port := os.Getenv("PORT")

	if port == "" {
		port = "8080"
	}

	// Start the router
	router.Run("0.0.0.0:" + port)
}
