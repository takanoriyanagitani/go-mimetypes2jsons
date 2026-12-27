package m2json

import (
	"bufio"
	j2 "encoding/json/v2"
	"errors"
	"io"
	"iter"
	"os"
	"strings"
)

type Parsed struct {
	Type string   `json:"type"`
	Exts []string `json:"exts"`
}

func (p *Parsed) ToWriterAsJSON(wtr io.Writer) error {
	return j2.MarshalWrite(wtr, p) //nolint:wrapcheck
}

func LineToParsed(line string, buf *Parsed) (valid bool) {
	var ix2c int = strings.IndexByte(line, '#')
	var isComment bool = 0 == ix2c

	if isComment {
		return false
	}

	var noComment string = line
	if 0 < ix2c {
		noComment = line[:ix2c]
	}

	var fields []string = strings.Fields(noComment)
	var tooFewFields bool = len(fields) < 2
	if tooFewFields {
		return false
	}

	var mimeType string = fields[0]
	buf.Exts = buf.Exts[:0]

	buf.Exts = append(buf.Exts, fields[1:]...)

	buf.Type = mimeType

	return true
}

func RdrToLines(rdr io.Reader) iter.Seq[string] {
	return func(yield func(string) bool) {
		var scanner *bufio.Scanner = bufio.NewScanner(rdr)
		for scanner.Scan() {
			var line string = scanner.Text()
			if !yield(line) {
				return
			}
		}
	}
}

func RdrToLinesToParsedToJSONToWriter(rdr io.Reader, wtr io.Writer) error {
	var lines iter.Seq[string] = RdrToLines(rdr)
	var buf Parsed
	var newline []byte = []byte("\n")

	for line := range lines {
		var valid bool = LineToParsed(line, &buf)
		if !valid {
			continue
		}

		werr := buf.ToWriterAsJSON(wtr)
		if nil != werr {
			return werr
		}

		_, nerr := wtr.Write(newline)
		if nil != nerr {
			return nerr //nolint:wrapcheck
		}
	}

	return nil
}

func StdinToLinesToParsedToJSONToStdout() error {
	var bwtr *bufio.Writer = bufio.NewWriter(os.Stdout)
	return errors.Join(
		RdrToLinesToParsedToJSONToWriter(os.Stdin, bwtr),
		bwtr.Flush(),
	)
}
