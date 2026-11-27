package storage

import (
	"bytes"
	"context"
)

// Small in-memory archives are a test convenience, not a production API.
func (s *Store) Export(password string) ([]byte, error) {
	var out bytes.Buffer
	err := s.ExportTo(context.Background(), &out, password)
	return out.Bytes(), err
}
func (s *Store) Import(data []byte, password string) error {
	return s.ImportFrom(context.Background(), bytes.NewReader(data), password)
}
