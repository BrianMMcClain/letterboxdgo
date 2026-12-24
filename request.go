package letterboxdgo

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"time"
)

var REQ_DELAY = time.Second * 10 // Delay between requests to avoid rate limiting
var MAX_RETRIES = 7              // Maximum number of retries for a request

func Get(url string) (io.ReadCloser, error) {

	slog.Debug("Constructing GET request", "url", url)

	for i := 0; i < MAX_RETRIES; i++ {

		// Send request
		userAgent := "curl"
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			slog.Error("Could not create GET request", "error", err)
			os.Exit(1)
		}
		req.Header.Set("User-Agent", userAgent)

		client := &http.Client{}
		res, err := client.Do(req)
		if err != nil {
			slog.Error("Could not send GET request", "error", err)
			os.Exit(1)
		}

		if res.StatusCode == 200 {
			return res.Body, nil
		} else {
			res.Body.Close()
			if res.StatusCode == 429 {
				slog.Debug("Hit rate limit, waiting...", "code", res.StatusCode, "message", res.Status, "try", i+1)
				time.Sleep(REQ_DELAY)
			} else {
				slog.Debug("Non-200 response from GET request", "url", url, "code", res.StatusCode, "message", res.Status, "try", i+1)
				return nil, errors.New("non-200 response from GET request")
			}
		}
	}

	return nil, errors.New("could not complete GET request")
}

func Head(url string) (map[string][]string, error) {
	slog.Debug("Constructing HEAD request", "url", url)

	for i := 0; i < MAX_RETRIES; i++ {

		userAgent := "curl"
		req, err := http.NewRequest("HEAD", url, nil)
		if err != nil {
			slog.Error("Could not create HEAD request", "error", err)
			os.Exit(1)
		}

		req.Header.Set("User-Agent", userAgent)
		req.Header.Set("Accept", "*/*")

		client := &http.Client{
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}
		res, err := client.Do(req)
		if err != nil {
			slog.Error("Could not send GET request", "error", err)
			os.Exit(1)
		}

		slog.Debug("HEAD request returned status code", "url", url, "status", res.StatusCode)

		if res.StatusCode < 400 {
			headers := make(map[string][]string)
			for name, value := range res.Header {
				headers[name] = value
			}
			return headers, nil
		} else {
			if res.StatusCode == 429 {
				slog.Debug("Hit rate limit, waiting...", "code", res.StatusCode, "message", res.Status, "try", i+1)
				time.Sleep(REQ_DELAY)
			} else {
				slog.Debug("Non-200 response from HEAD request", "url", url, "code", res.StatusCode, "message", res.Status, "try", i+1)
				return nil, errors.New("non-200 response from HEAD request")
			}
		}
	}

	return nil, errors.New("Error completing HEAD request")
}
