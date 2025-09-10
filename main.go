package main

import (
	"fmt"
	"log"
	"net/http"
	"videohosting/internal/utils/handlers"
	"videohosting/internal/utils/store"
)

const url = "https://download.samplelib.com/mp4/sample-10s.mp4"

func main() {
	data, err := store.DownloadBytes(url)

	if err != nil {
		fmt.Println("Error downloading: ", err)
		return
	}

	log.Println("length of data: ", len(data))
	streamer := &store.MockVideoStreamer{
		Store: map[string][]byte{"video-key": data},
	}

	http.HandleFunc("/video", handlers.VideoStreamHandler(streamer, "video-key", len(data)))
	http.ListenAndServe(":8080", nil)
}
