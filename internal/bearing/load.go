package bearing

import (
	"fmt"
	"io"
	"os"
)

func LoadFile(path string) (*Input, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read bearing file %s: %w", path, err)
	}
	in, err := ParseJSON(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	ApplyDefaults(in)
	return in, nil
}

func ReadFrom(r io.Reader) (*Input, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("cannot read bearing input: %w", err)
	}
	in, err := ParseJSON(data)
	if err != nil {
		return nil, err
	}
	ApplyDefaults(in)
	return in, nil
}

func Load(path string, stdin io.Reader) (*Input, error) {
	if path == "-" {
		return ReadFrom(stdin)
	}
	return LoadFile(path)
}
