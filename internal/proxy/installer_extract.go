package proxy

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func extractCoreBinary(spec CoreSpec, archivePath, destPath string) error {
	switch spec.ArchiveFormat {
	case ArchiveRaw:
		return copyFileContents(archivePath, destPath, 0755)
	case ArchiveGzip:
		return extractGzipBinary(archivePath, destPath)
	case ArchiveTarGz:
		return extractTarGzBinary(spec, archivePath, destPath)
	case ArchiveZip:
		return extractZipBinary(spec, archivePath, destPath)
	default:
		return fmt.Errorf("unsupported archive format %q", spec.ArchiveFormat)
	}
}

func extractGzipBinary(archivePath, destPath string) error {
	in, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer in.Close()

	gz, err := gzip.NewReader(in)
	if err != nil {
		return fmt.Errorf("invalid gzip archive: %w", err)
	}
	defer gz.Close()

	return writeLimitedExecutable(gz, destPath)
}

func extractTarGzBinary(spec CoreSpec, archivePath, destPath string) error {
	in, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer in.Close()

	gz, err := gzip.NewReader(in)
	if err != nil {
		return fmt.Errorf("invalid tar.gz archive: %w", err)
	}
	defer gz.Close()

	expectedName := expectedArchiveBinaryName(spec)
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("error reading tar archive: %w", err)
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		cleanName := filepath.Clean(hdr.Name)
		if strings.HasPrefix(cleanName, "..") {
			return errors.New("unsafe path traversal in tar archive")
		}
		if filepath.Base(cleanName) == expectedName {
			return writeLimitedExecutable(tr, destPath)
		}
	}
	return fmt.Errorf("binary %q not found inside tar.gz archive", expectedName)
}

func extractZipBinary(spec CoreSpec, archivePath, destPath string) error {
	zr, err := zip.OpenReader(archivePath)
	if err != nil {
		return fmt.Errorf("invalid zip archive: %w", err)
	}
	defer zr.Close()

	expectedName := expectedArchiveBinaryName(spec)
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		cleanName := filepath.Clean(f.Name)
		if strings.HasPrefix(cleanName, "..") {
			return errors.New("unsafe path traversal in zip archive")
		}
		if strings.EqualFold(filepath.Base(cleanName), expectedName) {
			rc, err := f.Open()
			if err != nil {
				return err
			}
			defer rc.Close()
			return writeLimitedExecutable(rc, destPath)
		}
	}
	return fmt.Errorf("binary %q not found inside zip archive", expectedName)
}

func expectedArchiveBinaryName(spec CoreSpec) string {
	switch spec.ID {
	case CoreSingBox:
		return "sing-box"
	case CoreXray:
		return "xray"
	case CoreV2fly:
		return "v2ray"
	case CoreHysteria:
		return "hysteria"
	default:
		return string(spec.ID)
	}
}

func writeLimitedExecutable(r io.Reader, destPath string) error {
	out, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
	if err != nil {
		return err
	}
	defer out.Close()

	n, err := io.Copy(out, io.LimitReader(r, maxCoreBinaryBytes+1))
	if err != nil {
		return err
	}
	if n > maxCoreBinaryBytes {
		return fmt.Errorf("extracted binary exceeds %d MiB safety limit", maxCoreBinaryBytes>>20)
	}
	if n == 0 {
		return errors.New("extracted binary is empty")
	}
	return out.Close()
}

func validateExtractedExecutable(path string) (sha256Hex string, size int64, err error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()

	header := make([]byte, 4)
	if _, err := io.ReadFull(f, header); err != nil {
		return "", 0, fmt.Errorf("extracted file is too small to be a valid executable: %w", err)
	}
	// Verify ELF magic (\x7fELF) so corrupted HTML/error bodies are never installed as root binaries.
	if !bytes.Equal(header, []byte{0x7f, 'E', 'L', 'F'}) {
		return "", 0, errors.New("extracted file is not a valid ELF binary")
	}

	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return "", 0, err
	}
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

func copyFileContents(src, dst string, perm os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}
