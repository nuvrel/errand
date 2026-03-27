package writer

import (
	"fmt"
	"io"

	"charm.land/lipgloss/v2"
)

// Styled writes plain and styled text to a target writer.
type Styled struct {
	w io.Writer
}

func NewStyled(w io.Writer) *Styled {
	return &Styled{w: w}
}

// Text writes plain text to the target.
func (s *Styled) Text(text string) {
	fmt.Fprint(s.w, text)
}

// Render writes text styled with the given lipgloss style.
func (s *Styled) Render(style lipgloss.Style, text string) {
	fmt.Fprint(s.w, style.Render(text))
}

// Newline writes a line feed to the target.
func (s *Styled) Newline() {
	fmt.Fprintln(s.w)
}
