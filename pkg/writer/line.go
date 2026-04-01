package writer

import (
	"bytes"
	"fmt"
	"io"
)

// Line buffers incoming bytes and writes one prefixed line to the target
// writer for each newline encountered.
// Incomplete lines are held in the buffer until a newline arrives or the
// writer is discarded.
type Line struct {
	w      io.Writer
	prefix string
	buf    []byte
}

// NewLine returns a [Line] that writes prefixed lines to the given
// [io.Writer].
func NewLine(w io.Writer, prefix string) *Line {
	return &Line{w: w, prefix: prefix}
}

func (l *Line) Write(p []byte) (int, error) {
	l.buf = append(l.buf, p...)

	for {
		i := bytes.IndexByte(l.buf, '\n')

		if i < 0 {
			break
		}

		fmt.Fprintf(l.w, "%s%s\n", l.prefix, l.buf[:i]) //nolint:errcheck

		l.buf = l.buf[i+1:]
	}

	return len(p), nil
}
