package csvfeed

import (
	"bufio"
	"io"
	"strings"
)

func Records(r io.Reader) ([]string, error) {
	br := bufio.NewReader(r)
	out := []string{}
	for {
		line, err := br.ReadString('\n')
		line = strings.TrimSuffix(line, "\n")
		if line != "" {
			out = append(out, line)
		}
		if err != nil {
			if err == io.EOF {
				return out, nil
			}
			return nil, err
		}
	}
}
