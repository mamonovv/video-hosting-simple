package models

type VideoStreamer interface {
	Seek(key string, start, end int) ([]byte, error)
}
