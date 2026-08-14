package progress

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"
)

// Bar prints a single-line progress bar to stderr.
type Bar struct {
	mu     sync.Mutex
	out    io.Writer
	label  string
	total  int64
	done   int64
	width  int
	last   time.Time
	closed bool
}

func New(label string, total int64) *Bar {
	return &Bar{
		out:   os.Stderr,
		label: label,
		total: total,
		width: 28,
	}
}

// Reader wraps r and advances the bar as bytes are read.
func (b *Bar) Reader(r io.Reader) io.Reader {
	return &reader{bar: b, r: r}
}

// Writer wraps w and advances the bar as bytes are written.
func (b *Bar) Writer(w io.Writer) io.Writer {
	return &writer{bar: b, w: w}
}

func (b *Bar) add(n int64) {
	if n <= 0 {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return
	}
	b.done += n
	now := time.Now()
	if b.done < b.total && now.Sub(b.last) < 80*time.Millisecond {
		return
	}
	b.last = now
	b.renderLocked()
}

func (b *Bar) Finish() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return
	}
	if b.total > 0 && b.done < b.total {
		b.done = b.total
	}
	b.renderLocked()
	fmt.Fprint(b.out, "\n")
	b.closed = true
}

func (b *Bar) renderLocked() {
	var pct float64
	filled := 0
	if b.total > 0 {
		pct = float64(b.done) / float64(b.total) * 100
		if pct > 100 {
			pct = 100
		}
		filled = int(float64(b.width) * float64(b.done) / float64(b.total))
		if filled > b.width {
			filled = b.width
		}
	} else {
		// Unknown size: bounce-style fill from transferred bytes.
		filled = int(b.done/1024/256) % (b.width + 1)
		if filled > b.width {
			filled = b.width
		}
	}
	bar := strings.Repeat("#", filled) + strings.Repeat("-", b.width-filled)
	if b.total > 0 {
		fmt.Fprintf(b.out, "\r%s [%s] %5.1f%%  %s / %s",
			b.label, bar, pct, formatSize(b.done), formatSize(b.total))
	} else {
		fmt.Fprintf(b.out, "\r%s [%s] %s",
			b.label, bar, formatSize(b.done))
	}
}

type reader struct {
	bar *Bar
	r   io.Reader
}

func (r *reader) Read(p []byte) (int, error) {
	n, err := r.r.Read(p)
	r.bar.add(int64(n))
	return n, err
}

type writer struct {
	bar *Bar
	w   io.Writer
}

func (w *writer) Write(p []byte) (int, error) {
	n, err := w.w.Write(p)
	w.bar.add(int64(n))
	return n, err
}

func formatSize(n int64) string {
	const (
		kb = 1024
		mb = 1024 * kb
		gb = 1024 * mb
	)
	switch {
	case n >= gb:
		return fmt.Sprintf("%6.1f GB", float64(n)/float64(gb))
	case n >= mb:
		return fmt.Sprintf("%6.1f MB", float64(n)/float64(mb))
	case n >= kb:
		return fmt.Sprintf("%6.1f KB", float64(n)/float64(kb))
	default:
		return fmt.Sprintf("%6d B ", n)
	}
}
