package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/ribuncio/safe-extract/internal/safeextract"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "safeextract:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("safeextract", flag.ContinueOnError)
	dir := fs.String("dir", ".", "destination directory")
	rawURL := fs.String("url", "", "optional http(s) archive URL")
	maxFiles := fs.Int("max-files", 10000, "maximum entries")
	maxBytes := fs.Int64("max-bytes", 1<<30, "maximum uncompressed bytes")
	quiet := fs.Bool("quiet", false, "suppress summary")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *rawURL == "" && fs.NArg() != 1 {
		return fmt.Errorf("usage: safeextract [flags] bundle.tar")
	}
	if *rawURL != "" && fs.NArg() != 0 {
		return fmt.Errorf("--url does not take an archive path")
	}
	limits := safeextract.Limits{MaxFiles: *maxFiles, MaxTotalBytes: *maxBytes}
	var report safeextract.Report
	var err error
	if *rawURL != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		local, fetchErr := safeextract.Fetch(ctx, *rawURL, os.TempDir(), 256<<20)
		if fetchErr != nil {
			return fetchErr
		}
		defer os.Remove(local)
		report, err = safeextract.ExtractFile(local, *dir, limits)
	} else {
		report, err = safeextract.ExtractFile(fs.Arg(0), *dir, limits)
	}
	if err != nil {
		return err
	}
	if !*quiet {
		fmt.Printf("extracted %d files in %d dirs (%d bytes) to %s\n", report.Files, report.Dirs, report.Bytes, filepath.Clean(*dir))
	}
	return nil
}
