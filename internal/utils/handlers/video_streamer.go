package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"videohosting/internal/models"
)

func VideoStreamHandler(streamer models.VideoStreamer, videoKey string, totalSize int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rangeHeader := r.Header.Get("Range")
		var start, end int

		if rangeHeader == "" {
			// Default to first 1MB
			start = 0
			end = 1024*1024 - 1
		} else {
			rangeParts := strings.TrimPrefix(rangeHeader, "bytes=")
			rangeValues := strings.Split(rangeParts, "-")
			var err error

			start, err = strconv.Atoi(rangeValues[0])
			if err != nil {
				http.Error(w, "Invalid start byte", http.StatusBadRequest)
				return
			}

			if len(rangeValues) > 1 && rangeValues[1] != "" {
				end, err = strconv.Atoi(rangeValues[1])
				if err != nil {
					http.Error(w, "Invalid end byte", http.StatusBadRequest)
					return
				}
			} else {
				end = start + 1024*1024 - 1
			}
		}

		if end >= totalSize {
			end = totalSize - 1
		}

		videoData, err := streamer.Seek(videoKey, start, end)
		if err != nil {
			http.Error(w, fmt.Sprintf("Error retrieveing video: %v", err), http.StatusInternalServerError)
			return
		}

		headers := w.Header()
		headers.Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, totalSize))
		headers.Set("Accept-Ranges", "bytes")
		headers.Set("Content-Length", fmt.Sprintf("%d", len(videoData)))
		headers.Set("Content-Type", "video/mp4")

		w.WriteHeader(http.StatusPartialContent)

		_, err = w.Write(videoData)
		if err != nil {
			http.Error(w, "Error streaming video", http.StatusInternalServerError)
		}

	}
}
