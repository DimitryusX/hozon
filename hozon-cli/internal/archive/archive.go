package archive

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/DimitryusX/hozon/hozon-cli/internal/ignore"
)

// ScanResult holds info from scanning a directory before archiving.
type ScanResult struct {
	FilesCount      int
	OriginalSize    int64
	SkippedSymlinks []string
}

// Scan walks rootDir applying ignore rules and collects stats.
// Symlinks that would escape root are skipped with a warning list.
func Scan(rootDir string, matcher *ignore.Matcher) (*ScanResult, error) {
	rootDir, err := filepath.Abs(rootDir)
	if err != nil {
		return nil, err
	}
	res := &ScanResult{}
	err = filepath.Walk(rootDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(rootDir, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		relSlash := filepath.ToSlash(rel)
		if matcher != nil && matcher.Match(relSlash) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if info.Mode()&os.ModeSymlink != 0 {
			target, err := os.Readlink(path)
			if err != nil {
				res.SkippedSymlinks = append(res.SkippedSymlinks, relSlash)
				return nil
			}
			if !safeSymlink(rootDir, path, target) {
				res.SkippedSymlinks = append(res.SkippedSymlinks, relSlash)
				return nil
			}
			res.FilesCount++
			return nil
		}
		if info.IsDir() {
			return nil
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		res.FilesCount++
		res.OriginalSize += info.Size()
		return nil
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}

func safeSymlink(root, linkPath, target string) bool {
	var abs string
	if filepath.IsAbs(target) {
		abs = filepath.Clean(target)
	} else {
		abs = filepath.Clean(filepath.Join(filepath.Dir(linkPath), target))
	}
	root = filepath.Clean(root) + string(os.PathSeparator)
	return abs == filepath.Clean(strings.TrimSuffix(root, string(os.PathSeparator))) ||
		strings.HasPrefix(abs+string(os.PathSeparator), root) ||
		strings.HasPrefix(abs, root)
}

// Create builds a tar.gz archive of rootDir into destPath.
func Create(rootDir, destPath string, matcher *ignore.Matcher) (*ScanResult, error) {
	rootDir, err := filepath.Abs(rootDir)
	if err != nil {
		return nil, err
	}
	scan, err := Scan(rootDir, matcher)
	if err != nil {
		return nil, err
	}

	out, err := os.Create(destPath)
	if err != nil {
		return nil, err
	}
	defer out.Close()

	gw := gzip.NewWriter(out)
	tw := tar.NewWriter(gw)

	err = filepath.Walk(rootDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(rootDir, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		relSlash := filepath.ToSlash(rel)
		if matcher != nil && matcher.Match(relSlash) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if info.Mode()&os.ModeSymlink != 0 {
			target, err := os.Readlink(path)
			if err != nil {
				return nil
			}
			if !safeSymlink(rootDir, path, target) {
				return nil
			}
			hdr, err := tar.FileInfoHeader(info, target)
			if err != nil {
				return err
			}
			hdr.Name = relSlash
			hdr.Linkname = target
			return tw.WriteHeader(hdr)
		}

		if info.IsDir() {
			hdr, err := tar.FileInfoHeader(info, "")
			if err != nil {
				return err
			}
			hdr.Name = relSlash + "/"
			return tw.WriteHeader(hdr)
		}

		if !info.Mode().IsRegular() {
			return nil
		}

		hdr, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		hdr.Name = relSlash
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(tw, f)
		closeErr := f.Close()
		if copyErr != nil {
			return copyErr
		}
		return closeErr
	})
	if err != nil {
		_ = tw.Close()
		_ = gw.Close()
		return nil, err
	}
	if err := tw.Close(); err != nil {
		_ = gw.Close()
		return nil, err
	}
	if err := gw.Close(); err != nil {
		return nil, err
	}
	if err := out.Close(); err != nil {
		return nil, err
	}
	return scan, nil
}

// SHA256File computes the hex-encoded SHA-256 of a file.
func SHA256File(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// SHA256Reader computes SHA-256 while copying r to w. Returns hex digest and bytes written.
func SHA256Reader(r io.Reader, w io.Writer) (string, int64, error) {
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(w, h), r)
	if err != nil {
		return "", n, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

// Extract safely unpacks a tar.gz into destDir. destDir must exist and be empty-ish
// (caller validates emptiness). Protects against path traversal.
func Extract(archivePath, destDir string) error {
	destDir, err := filepath.Abs(destDir)
	if err != nil {
		return err
	}
	destClean := filepath.Clean(destDir)

	f, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer f.Close()

	gr, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("gzip: %w", err)
	}
	defer gr.Close()

	tr := tar.NewReader(gr)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		target, err := safeExtractPath(destClean, hdr.Name)
		if err != nil {
			return err
		}

		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
		case tar.TypeReg, tar.TypeRegA:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(hdr.Mode)&0o777)
			if err != nil {
				return err
			}
			n, copyErr := io.Copy(out, tr)
			closeErr := out.Close()
			if copyErr != nil {
				return copyErr
			}
			if closeErr != nil {
				return closeErr
			}
			if hdr.Size > 0 && n != hdr.Size {
				return fmt.Errorf("incomplete file write for %s", hdr.Name)
			}
		case tar.TypeSymlink:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			linkTarget := hdr.Linkname
			if filepath.IsAbs(linkTarget) {
				return fmt.Errorf("refusing absolute symlink: %s", hdr.Name)
			}
			resolved := filepath.Clean(filepath.Join(filepath.Dir(target), linkTarget))
			if !isWithin(destClean, resolved) {
				return fmt.Errorf("symlink escapes destination: %s", hdr.Name)
			}
			if err := os.Symlink(linkTarget, target); err != nil {
				return err
			}
		default:
			// skip other types
		}
	}
	return nil
}

func safeExtractPath(destDir, name string) (string, error) {
	name = filepath.ToSlash(name)
	if name == "" || name == "." {
		return "", fmt.Errorf("empty archive entry name")
	}
	if filepath.IsAbs(name) || strings.HasPrefix(name, "/") || strings.HasPrefix(name, `\`) {
		return "", fmt.Errorf("absolute path in archive: %s", name)
	}
	// Reject Windows drive paths
	if len(name) >= 2 && name[1] == ':' {
		return "", fmt.Errorf("absolute path in archive: %s", name)
	}
	clean := filepath.Clean(filepath.FromSlash(name))
	if clean == ".." || strings.HasPrefix(clean, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("path traversal in archive: %s", name)
	}
	target := filepath.Join(destDir, clean)
	if !isWithin(destDir, target) {
		return "", fmt.Errorf("path traversal in archive: %s", name)
	}
	return target, nil
}

func isWithin(base, target string) bool {
	base = filepath.Clean(base)
	target = filepath.Clean(target)
	rel, err := filepath.Rel(base, target)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator)))
}
