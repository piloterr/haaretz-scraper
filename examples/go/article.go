// Haaretz Article API – Go example
// Usage: PILOTERR_API_KEY=your-key go run article.go
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"
)

func main() {
	params := url.Values{}
	params.Set("query", "https://www.haaretz.com/israel-news/israel-politics/2026-12-06/ty-article/.premium/eisenkot-set-to-announce-government-sunday-eyes-monday-swearing-in/000001a2-4a64-df29-afbb-7fed9a7d0000")

	req, _ := http.NewRequest("GET", "https://api.piloterr.com/v2/haaretz/article?"+params.Encode(), nil)
	req.Header.Set("x-api-key", os.Getenv("PILOTERR_API_KEY"))

	client := &http.Client{Timeout: 120 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		fmt.Fprintf(os.Stderr, "Piloterr error %d: %s\n", resp.StatusCode, body)
		os.Exit(1)
	}

	var pretty bytes.Buffer
	json.Indent(&pretty, body, "", "  ")
	fmt.Println(pretty.String())
}
