package safeextract

import (
	"archive/tar"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

var (
	ErrUnsafePath       = errors.New("unsafe archive path")
	ErrUnsupportedEntry = errors.New("unsupported tar entry")
	ErrLimitExceeded    = errors.New("archive limit exceeded")
)

type Limits struct {
	MaxFiles      int
	MaxTotalBytes int64
}

func (l Limits) normalized() Limits {
	if l.MaxFiles <= 0 {
		l.MaxFiles = 10000
	}
	if l.MaxTotalBytes <= 0 {
		l.MaxTotalBytes = 1 << 30
	}
	return l
}

type Report struct {
	Files int
	Dirs  int
	Bytes int64
}

func ExtractFile(archivePath, destDir string, limits Limits) (Report, error) {
	f, err := os.Open(archivePath)
	if err != nil {
		return Report{}, err
	}
	defer f.Close()
	return ExtractReader(f, destDir, limits)
}

func ExtractReader(r io.Reader, destDir string, limits Limits) (Report, error) {
	limits = limits.normalized()
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return Report{}, err
	}
	tr := tar.NewReader(r)
	var report Report
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return report, err
		}
		if hdr == nil {
			continue
		}
		switch hdr.Typeflag {
		case tar.TypeDir:
			target, err := safeTarget(destDir, hdr.Name)
			if err != nil {
				return report, err
			}
			if err := os.MkdirAll(target, 0o755); err != nil {
				return report, err
			}
			report.Dirs++
		case tar.TypeReg, tar.TypeRegA:
			if report.Files+1 > limits.MaxFiles {
				return report, fmt.Errorf("%w: file count", ErrLimitExceeded)
			}
			target, err := safeTarget(destDir, hdr.Name)
			if err != nil {
				return report, err
			}
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return report, err
			}
			n, err := writeLimited(target, tr, limits.MaxTotalBytes-report.Bytes)
			if err != nil {
				return report, err
			}
			report.Files++
			report.Bytes += n
		default:
			return report, fmt.Errorf("%w: %q", ErrUnsupportedEntry, hdr.Name)
		}
	}
	return report, nil
}

func safeTarget(destDir, name string) (string, error) {
	if name == "" {
		return "", fmt.Errorf("%w: empty name", ErrUnsafePath)
	}
	if strings.ContainsRune(name, '\\') {
		return "", fmt.Errorf("%w: %q", ErrUnsafePath, name)
	}
	cleaned := path.Clean(name)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") || path.IsAbs(cleaned) {
		return "", fmt.Errorf("%w: %q", ErrUnsafePath, name)
	}
	for _, part := range strings.Split(cleaned, "/") {
		if part == "" || part == "." || part == ".." {
			return "", fmt.Errorf("%w: %q", ErrUnsafePath, name)
		}
	}
	target := filepath.Join(destDir, filepath.FromSlash(cleaned))
	rel, err := filepath.Rel(destDir, target)
	if err != nil {
		return "", err
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%w: %q", ErrUnsafePath, name)
	}
	return target, nil
}

func writeLimited(target string, r io.Reader, remaining int64) (int64, error) {
	if remaining < 0 {
		return 0, fmt.Errorf("%w: total bytes", ErrLimitExceeded)
	}
	f, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return 0, err
	}
	n, copyErr := io.Copy(f, io.LimitReader(r, remaining+1))
	closeErr := f.Close()
	if copyErr != nil {
		return n, copyErr
	}
	if closeErr != nil {
		return n, closeErr
	}
	if n > remaining {
		return n, fmt.Errorf("%w: total bytes", ErrLimitExceeded)
	}
	return n, nil
}
