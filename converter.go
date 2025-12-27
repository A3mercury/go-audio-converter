package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func ConvertFile() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <input.flac> [bitrate]")
		fmt.Println("Example: go run main.go song.flac 230k")
		os.Exit(1)
	}

	inputFile := os.Args[1]
	bitrate := "320k"
	if len(os.Args) >= 3 {
		bitrate = os.Args[2]
	}

	err := ConvertDirectory(inputFile, bitrate)
	if err != nil {
		log.Fatalf("Conversion failed: %v", err)
	}
}

func ConvertFLACtoMP3(flacPath string, bitrate string) (string, error) {
	if _, err := os.Stat(flacPath); os.IsNotExist(err) {
		return "", fmt.Errorf("FLAG file does not exist: %s", flacPath)
	}

	if ext := strings.ToLower(filepath.Ext(flacPath)); ext != ".flac" {
		return "", fmt.Errorf("file is not a .flac: %s", flacPath)
	}

	mp3Path := flacPath[:len(flacPath)-len(filepath.Ext(flacPath))] + ".mp3"

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	cmd := exec.CommandContext(ctx,
		"ffmpeg",
		"-i", flacPath,
		"-ab", bitrate,
		"-map_metadata", "0",
		"-id3v2_version", "3",
		mp3Path,
	)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		if _, statErr := os.Stat(mp3Path); statErr == nil {
			os.Remove(mp3Path)
		}
		return "", fmt.Errorf("FFmpeg conversion failed: %w", err)
	}

	if err := os.Remove(flacPath); err != nil {
		// Log warning but don't fail the whole operation
		log.Printf("Warning: Converted successfully but failed to delete original: %s (%v)", flacPath, err)
	} else {
		fmt.Printf("Deleted original: %s\n", flacPath)
	}
	return mp3Path, nil
}

func ConvertDirectory(flacDir, bitrate string) error {
	files, err := os.ReadDir(flacDir)
	if err != nil {
		return err
	}

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		if strings.ToLower(filepath.Ext(file.Name())) == ".flac" {
			fullPath := filepath.Join(flacDir, file.Name())
			fmt.Printf("Converting: %s\n", fullPath)
			if _, err := ConvertFLACtoMP3(fullPath, bitrate); err != nil {
				log.Printf("Failed to convert %s: %v", file.Name(), err)
			} else {
				fmt.Printf("✓ %s\n", file.Name())
			}
		}
	}

	return nil
}
