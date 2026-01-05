package main

import (
	"archive/zip"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func main() {
	readAndModifyFiles(".cbz", ".zip", true)
	readAndModifyFiles(".zip", ".cbz", false)
}

func readAndModifyFiles(currentExt, newExt string, isCompress bool) {
	dirPath := "."
	files, err := os.ReadDir(dirPath)
	if err != nil {
		log.Fatalf("Failed to read directory: %v", err)
	}

	var zipSlice []string
	for _, file := range files {
		if !file.IsDir() {
			extension := filepath.Ext(file.Name())
			if extension == currentExt {
				err, newName := renameFileExtension(file.Name(), currentExt, newExt)
				if err != nil {
					log.Printf("Failed to rename file %s: %v", file.Name(), err)
					continue
				}
				if isCompress {
					name := strings.TrimSuffix(newName, newExt)
					extractZip(newName, name)
					zipSlice = append(zipSlice, name)
				}
			}
		}
	}
	if isCompress && len(zipSlice) > 0 {
		outputZip := "result.zip"
		err = compressFolders(outputZip, zipSlice)
		if err != nil {
			log.Fatalf("Failed to compress files: %v", err)
		}
	}
}

func renameFileExtension(filePath, currentExt, newExt string) (error, string) {
	baseName := strings.TrimSuffix(filePath, currentExt)
	newFilePath := baseName + newExt
	err := os.Rename(filePath, newFilePath)
	if err != nil {
		return err, ""
	}
	return nil, newFilePath
}

func extractZip(zipPath, destDir string) error {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer r.Close()

	for _, f := range r.File {

		filePath := filepath.Join(destDir, f.Name)

		if f.FileInfo().IsDir() {
			err := os.MkdirAll(filePath, os.ModePerm)
			if err != nil {
				return err
			}
			continue
		}

		err := os.MkdirAll(filepath.Dir(filePath), os.ModePerm)
		if err != nil {
			return err
		}

		outFile, err := os.Create(filePath)
		if err != nil {
			return err
		}
		defer outFile.Close()

		rc, err := f.Open()
		if err != nil {
			return err
		}
		defer rc.Close()

		_, err = io.Copy(outFile, rc)
		if err != nil {
			return err
		}
	}

	return nil
}

func contains(slice []string, item string) bool {
	return slices.Contains(slice, item)
}

func compressFolders(outputZip string, folders []string) error {
	zipFile, err := os.Create(outputZip)
	if err != nil {
		return err
	}
	defer zipFile.Close()

	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()

	for _, folder := range folders {
		err := addFolderToZip(zipWriter, folder)
		if err != nil {
			return err
		}
	}

	return nil
}

func addFolderToZip(zipWriter *zip.Writer, folderPath string) error {
	return filepath.WalkDir(folderPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Get relative path for zip entry
		relPath, err := filepath.Rel(folderPath, path)
		if err != nil {
			return err
		}

		// Skip the root folder itself
		if relPath == "." {
			return nil
		}

		// If it's a directory, add an empty directory entry
		if d.IsDir() {
			_, err := zipWriter.Create(relPath + "/")
			return err
		}

		// Otherwise, it's a file
		return addFileToZipWithPath(zipWriter, path, relPath)
	})
}

func addFileToZipWithPath(zipWriter *zip.Writer, filePath, zipPath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return err
	}

	header, err := zip.FileInfoHeader(info)
	if err != nil {
		return err
	}

	header.Name = zipPath
	header.Method = zip.Deflate

	writer, err := zipWriter.CreateHeader(header)
	if err != nil {
		return err
	}

	_, err = io.Copy(writer, file)
	return err
}
