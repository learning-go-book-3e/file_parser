package file_parser

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

var (
	ErrTooFewLines  = errors.New("too few lines")
	ErrTooManyLines = errors.New("too many lines")
	ErrEmpty        = errors.New("empty")
	ErrNegative     = errors.New("no negative numbers")
	ErrBlankLine    = errors.New("blank line")
)

type ParseError struct {
	CountStr string
}

func (pe *ParseError) Error() string {
	return fmt.Sprintf("cannot parse %q", pe.CountStr)
}

func (pe *ParseError) Is(err error) bool {
	if e, ok := errors.AsType[*ParseError](err); ok {
		return e.CountStr == pe.CountStr
	}
	return false
}

func ParseData(r io.Reader) ([]string, error) {
	s := bufio.NewScanner(r)
	if !s.Scan() {
		return nil, ErrEmpty
	}
	countStr := s.Text()
	count, err := strconv.Atoi(countStr)
	if err != nil {
		return nil, &ParseError{CountStr: countStr}
	}
	out := make([]string, 0, count)
	for range count {
		hasLine := s.Scan()
		if !hasLine {
			return nil, ErrTooFewLines
		}
		line := s.Text()
		out = append(out, line)
	}
	return out, nil
}

// ParseDataFixed has the fixes for the problems
// found by fuzzing ParseData. Copy the specified lines to
// ParseData to see the fuzzing tests pass.
func ParseDataFixed(r io.Reader) ([]string, error) {
	// first line is number of lines
	s := bufio.NewScanner(r)
	if !s.Scan() {
		return nil, ErrEmpty
	}
	countStr := s.Text()
	count, err := strconv.Atoi(countStr)
	if err != nil {
		return nil, &ParseError{CountStr: countStr}
	}
	// test 1 fix start
	if count < 0 {
		return nil, ErrNegative
	}
	// test 1 fix end
	// test 3 fix start
	if count > 1000 {
		return nil, ErrTooManyLines
	}
	// test 3 fix end
	out := make([]string, 0, count)
	// each following line is an entry in the slice
	for range count {
		hasLine := s.Scan()
		if !hasLine {
			return nil, ErrTooFewLines
		}
		line := s.Text()
		// test 2 fix start
		line = strings.TrimSpace(line)
		if len(line) == 0 {
			return nil, ErrBlankLine
		}
		// test 2 fix end
		out = append(out, line)
	}
	// return the slice
	return out, nil
}

func ToData(s []string) []byte {
	var b bytes.Buffer
	b.WriteString(strconv.Itoa(len(s)))
	b.WriteRune('\n')
	for _, v := range s {
		b.WriteString(v)
		b.WriteRune('\n')
	}
	return b.Bytes()
}
