// Copyright (c) 2026 Khramtsov Aleksei (seniorGolang@gmail.com).
// conditions defined in file 'LICENSE', which is part of this project source code.
package cleanup

import (
	"bufio"
	"log/slog"
	"os"
	"path"
	"strings"

	"tgp/core/i18n"
	"tgp/internal/generated"
)

// GeneratedFiles удаляет .go/.ts с маркером автогенерации и пустые подкаталоги.
func GeneratedFiles(outDir string) (err error) {

	var files []os.DirEntry
	if files, err = os.ReadDir(outDir); err != nil {
		slog.Debug(i18n.Msg("failed to read directory during cleanup"), slog.String("directory", outDir), slog.String("error", err.Error()))
		return
	}

	for _, file := range files {
		filePath := path.Join(outDir, file.Name())
		if file.IsDir() {
			if lerr := GeneratedFiles(filePath); lerr != nil {
				slog.Warn(i18n.Msg("failed to cleanup subdirectory"), slog.String("directory", filePath), slog.String("error", lerr.Error()))
			}
			if isEmpty, _ := isDirEmpty(filePath); isEmpty {
				if lerr := os.Remove(filePath); lerr != nil {
					slog.Warn(i18n.Msg("failed to remove empty directory during cleanup"), slog.String("directory", filePath), slog.String("error", lerr.Error()))
				}
			}
			continue
		}

		ext := strings.ToLower(path.Ext(file.Name()))
		if ext != ".go" && ext != ".ts" {
			continue
		}

		var genFile *os.File
		var openErr error
		if genFile, openErr = os.Open(filePath); openErr != nil {
			continue
		}
		reader := bufio.NewReader(genFile)
		found := false
		for range 10 {
			var line string
			var readErr error
			if line, readErr = reader.ReadString('\n'); readErr != nil {
				break
			}
			if strings.Contains(line, generated.ByToolGateway) {
				found = true
				break
			}
		}
		_ = genFile.Close()

		if !found {
			continue
		}
		if lerr := os.Remove(filePath); lerr != nil {
			slog.Warn(i18n.Msg("failed to remove generated file during cleanup"), slog.String("file", filePath), slog.String("error", lerr.Error()))
		}
	}

	return
}

func isDirEmpty(dirPath string) (empty bool, err error) {

	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return false, err
	}
	return len(entries) == 0, nil
}
