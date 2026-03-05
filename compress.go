package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/yeka/zip"
)

// CompressFolder compresses srcDir into a ZipCrypto-encrypted zip file at destZip.
// All files are stored with paths relative to the parent of srcDir.
func CompressFolder(srcDir, destZip, password string) error {
	srcDir = filepath.Clean(srcDir)
	baseDir := filepath.Base(srcDir)

	outFile, err := os.Create(destZip)
	if err != nil {
		return err
	}
	defer outFile.Close()

	w := zip.NewWriter(outFile)
	defer w.Close()

	err = filepath.Walk(srcDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Build the relative path inside the zip, preserving the top-level folder name.
		rel, err := filepath.Rel(filepath.Dir(srcDir), path)
		if err != nil {
			return err
		}
		// Use forward slashes for cross-platform compatibility inside the zip.
		zipPath := filepath.ToSlash(rel)

		if info.IsDir() {
			// Store directory entries with a trailing slash so the structure is preserved.
			if !strings.HasSuffix(zipPath, "/") {
				zipPath += "/"
			}
			// Directories don't need encryption; just create the header.
			hdr := &zip.FileHeader{
				Name:   zipPath,
				Method: zip.Store,
			}
			hdr.SetMode(info.Mode())
			_, err = w.CreateHeader(hdr)
			return err
		}

		_ = baseDir // used implicitly via Walk starting at srcDir

		fw, err := w.Encrypt(zipPath, password, zip.StandardEncryption)
		if err != nil {
			return err
		}

		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()

		_, err = io.Copy(fw, f)
		return err
	})
	if err != nil {
		return err
	}

	return w.Flush()
}
