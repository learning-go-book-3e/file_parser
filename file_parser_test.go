package file_parser

import (
	"bytes"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestParseData(t *testing.T) {
	data := []struct {
		name string
		in   []byte
		out  []string
		err  error
	}{
		{
			name: "simple",
			in:   []byte("3\nhello\ngoodbye\ngreetings\n"),
			out:  []string{"hello", "goodbye", "greetings"},
			err:  nil,
		},
		{
			name: "empty_error",
			in:   []byte(""),
			out:  nil,
			err:  ErrEmpty,
		},
		{
			name: "zero",
			in:   []byte("0\n"),
			out:  []string{},
			err:  nil,
		},
		{
			name: "number_error",
			in:   []byte("asdf\nhello\ngoodbye\ngreetings\n"),
			out:  nil,
			err:  &ParseError{CountStr: "asdf"},
		},
		{
			name: "line_count_error",
			in:   []byte("4\nhello\ngoodbye\ngreetings\n"),
			out:  nil,
			err:  ErrTooFewLines,
		},
	}
	for _, d := range data {
		t.Run(d.name, func(t *testing.T) {
			r := bytes.NewReader(d.in)
			out, err := ParseData(r)
			if !errors.Is(err, d.err) {
				t.Errorf("expected %v, got %v", d.err, err)
			}
			if diff := cmp.Diff(d.out, out); diff != "" {
				t.Error(diff)
			}
			if err == nil {
				roundTrip := ToData(out)
				if diff := cmp.Diff(d.in, roundTrip); diff != "" {
					t.Error(diff)
				}
			}
		})
	}
}

func FuzzParseData(f *testing.F) {
	testcases := [][]byte{
		[]byte("3\nhello\ngoodbye\ngreetings\n"),
		[]byte("0\n"),
	}
	for _, tc := range testcases {
		f.Add(tc) // Use f.Add to provide a seed corpus
	}
	f.Fuzz(func(t *testing.T, in []byte) {
		r := bytes.NewReader(in)
		out, err := ParseData(r)
		if err != nil {
			t.Skip("handled error")
		}
		roundTrip := ToData(out)
		rtr := bytes.NewReader(roundTrip)
		out2, _ := ParseData(rtr)
		if diff := cmp.Diff(out, out2); diff != "" {
			t.Error(diff)
		}
	})
}
