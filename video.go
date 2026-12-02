package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os/exec"
	"strings"
	"time"

	"github.com/bootdotdev/learn-file-storage-s3-golang-starter/internal/database"
)

func (cfg *apiConfig) dbVideoToSignedVideo(video database.Video) (database.Video, error) {
	if video.VideoURL == nil {
		return video, nil
	}

	parts := strings.Split(*video.VideoURL, ",")
	if len(parts) < 2 {
		return video, nil
	}
	bucket := parts[0]
	key := parts[1]
	presigned, err := generatePresignedURL(cfg.s3Client, bucket, key, 5*time.Minute)
	if err != nil {
		return video, err
	}
	video.VideoURL = &presigned
	return video, nil
}

func getVideoAspectRatio(filePath string) (string, error) {
	var buf bytes.Buffer
	type ratio struct {
		Streams []struct {
			Width  int `json:"width,omitempty"`
			Height int `json:"height,omitempty"`
		} `json:"streams"`
	}

	cmd := exec.Command("ffprobe", "-v", "error", "-print_format", "json", "-show_streams", filePath)
	cmd.Stdout = &buf

	err := cmd.Run()
	if err != nil {
		return "", err
	}

	data := ratio{}

	decoder := json.NewDecoder(&buf)
	err = decoder.Decode(&data)
	if err != nil {
		return "", err
	}

	if len(data.Streams) == 0 {
		return "", errors.New("len of streams is 0")
	}

	width := data.Streams[0].Width
	height := data.Streams[0].Height

	aspectRatio := float64(width) / float64(height)

	var format string
	switch {
	case aspectRatio > 1.1:
		format = "landscape"
	case aspectRatio < 0.9:
		format = "portrait"
	default:
		format = "other"
	}

	return format, nil
}

func processVideoForFastStart(filePath string) (string, error) {
	output := filePath + ".processing"
	cmd := exec.Command("ffmpeg", "-i", filePath, "-c", "copy", "-movflags", "faststart", "-f", "mp4", output)
	err := cmd.Run()
	if err != nil {
		return "", err
	}
	return output, nil
}
