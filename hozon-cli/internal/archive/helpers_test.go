package archive_test

import (
	"archive/tar"
	"compress/gzip"
	"io"
)

func gzipWriter(w io.Writer) *gzip.Writer {
	return gzip.NewWriter(w)
}

func tarWriter(w io.Writer) *tar.Writer {
	return tar.NewWriter(w)
}

func tarHeader(name string, size int64) *tar.Header {
	return &tar.Header{
		Name:     name,
		Mode:     0o644,
		Size:     size,
		Typeflag: tar.TypeReg,
	}
}
