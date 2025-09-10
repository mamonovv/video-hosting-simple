package store

import "fmt"

type MockVideoStreamer struct {
	Store map[string][]byte
}

func (m *MockVideoStreamer) Seek(key string, start, end int) ([]byte, error) {
	videoData, exists := m.Store[key]
	if !exists {
		return nil, fmt.Errorf("video not found")
	}

	if start < 0 || start >= len(videoData) {
		return nil, fmt.Errorf("start byte %d out of range", start)
	}

	if end < start || end >= len(videoData) {
		end = len(videoData) - 1
	}

	return videoData[start : end+1], nil
}
