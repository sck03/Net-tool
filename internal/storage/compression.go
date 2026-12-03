package storage

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"fmt"
	"io"
)

// Compression precedes authenticated encryption. Decompression is always bounded.
// JSON records cannot start with this marker. Small current-format records stay
// uncompressed; compressing them would add CPU cost without saving space.
var compressedRecord = []byte{'N', 'W', 'Z', 1}

// Reused within one write transaction or export; no process-wide cache retains configuration
// buffers. Returned bytes are valid until the next pack call.
type recordPacker struct {
	out    bytes.Buffer
	writer *gzip.Writer
}

func (p *recordPacker) pack(plain []byte) ([]byte, error) {
	if len(plain) < 1024 {
		return plain, nil
	}
	p.out.Reset()
	p.out.Write(compressedRecord)
	if p.writer == nil {
		p.writer, _ = gzip.NewWriterLevel(&p.out, gzip.BestSpeed)
	} else {
		p.writer.Reset(&p.out)
	}
	if _, err := p.writer.Write(plain); err != nil {
		return nil, err
	}
	if err := p.writer.Close(); err != nil {
		return nil, err
	}
	if p.out.Len() >= len(plain) {
		return plain, nil
	}
	return p.out.Bytes(), nil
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
	// The authenticated gzip trailer supplies a bounded allocation hint. CRC,
	// concatenated streams and the actual output limit are still verified by gzip.
	var plain bytes.Buffer
	if len(body) >= len(compressedRecord)+18 {
		size := int64(binary.LittleEndian.Uint32(body[len(body)-4:]))
		plain.Grow(int(min(size, limit)) + bytes.MinRead)
	}
	if _, err := io.Copy(&plain, io.LimitReader(r, limit+1)); err != nil {
		return nil, err
	}
	if int64(plain.Len()) > limit {
		return nil, fmt.Errorf("记录超过解压限制")
	}
	return plain.Bytes(), nil
}
