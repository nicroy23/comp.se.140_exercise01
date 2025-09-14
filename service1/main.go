package main

import (
	"fmt"
	"io"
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

	return (stat.Bavail * uint64(stat.Bsize)) / 1000000
}

func getHome(c *gin.Context) {
	curr_time := time.Now().UTC().Format(time.RFC3339)
	c.Data(
		http.StatusOK,
		"text/plain; charset=utf-8",
		fmt.Appendf(
			nil,
			"%s: %s hours, free disk in root: %s MBytes",
			curr_time,
			fmt.Sprintf("%.2f", uptime().Hours()),
			fmt.Sprintf("%d", getDiskSpaceInMB()),
		),
	)
}

func proxyStatus(c *gin.Context) {
	target := "http://service2:3000"

	resp, err := http.Get(target)
	if err != nil {
		log.Fatalln(err)
	}

	//We Read the response body on the line below.
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalln(err)
	}

	c.Data(
		http.StatusOK,
		"text/plain; charset=utf-8",
		body,
	)
}

func main() {
	router := gin.Default()
	router.GET("", getHome)
	router.GET("/status", proxyStatus)

	port := os.Getenv("PORT")

	if port == "" {
		port = "8080"
	}

	// Start the router
	router.Run("0.0.0.0:" + port)
}
