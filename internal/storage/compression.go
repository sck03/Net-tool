package storage

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
)

// Compression precedes authenticated encryption. Decompression is always bounded.
// JSON records cannot start with this marker. Small current-format records stay
// uncompressed; compressing them would add CPU cost without saving space.
var compressedRecord = []byte{'N', 'W', 'Z', 1}

func packRecord(plain []byte) ([]byte, error) {
	if len(plain) < 1024 {
		return plain, nil
	}
	var out bytes.Buffer
	out.Write(compressedRecord)
	w, err := gzip.NewWriterLevel(&out, gzip.BestSpeed)
	if err != nil {
		return nil, err
	}
	if _, err = w.Write(plain); err != nil {
		return nil, err
	}
	if err = w.Close(); err != nil {
		return nil, err
	}
	if out.Len() >= len(plain) {
		return plain, nil
	}
	return out.Bytes(), nil
}

func unpackRecord(body []byte, limit int64) ([]byte, error) {
	if !bytes.HasPrefix(body, compressedRecord) {
		if int64(len(body)) > limit {
			return nil, fmt.Errorf("记录超过解压限制")
		}
		return body, nil
	}
	r, err := gzip.NewReader(bytes.NewReader(body[len(compressedRecord):]))
	if err != nil {
		return nil, err
	}
	defer r.Close()
	plain, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(plain)) > limit {
		return nil, fmt.Errorf("记录超过解压限制")
	}
	return plain, nil
}
