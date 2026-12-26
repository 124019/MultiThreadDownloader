package lib

import (
	"os"
	"fmt"
	"MultiThreadDownloader/downloader/core"
)

type FixedSizeFile struct {
	F        *os.File
	FileSize int64
	FileName string
}

func CreatePlaceholderFile(filePath string, fileSize int, fileName string, extensionAddition string) (*FixedSizeFile, error) { // Recommend to add a relative path to the file path
	fileSize64 := int64(fileSize) // Ensure fileSize is an int64
	if fileSize <= 0 {
		return nil, fmt.Errorf("invalid file size: %d", fileSize64)
	}
	newFileName := fmt.Sprintf("%s.%s", fileName, extensionAddition)
	newFilePath := fmt.Sprintf("%s/%s", filePath, newFileName)
	f, err := os.OpenFile(newFilePath, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return nil, fmt.Errorf("failed to create placeholder file: %w", err)
	}
	if err := f.Truncate(fileSize64); err != nil {
		f.Close()
		return nil, fmt.Errorf("failed to truncate placeholder file: %w", err)
	}
	return &FixedSizeFile{F: f, FileSize: fileSize64, FileName: newFileName}, nil
}

func (f *FixedSizeFile) WritePlaceholder(c core.CHUNK_Range, data []byte) error {
	length := c.Ed - c.St + 1
	if len(data) != length {
		return fmt.Errorf("data length does not match chunk range: %d(data) != %d(want)", len(data), length)
	}
	_, err := f.F.WriteAt(data, int64(c.St))
	return err
}