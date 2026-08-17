package hint

import (
	"encoding/binary"
	"io"
	"os"
)

// Record maps a key to its value location in a data file.
type Record struct {
	Key         string
	ValueOffset uint64
	ValueLen     uint32
}

// Encode writes one hint record: key\n + u64 offset + u32 len.
func Encode(w io.Writer, r Record) error {
	buf := make([]byte, 8+4)
	binary.LittleEndian.PutUint64(buf[0:8], r.ValueOffset)
	binary.LittleEndian.PutUint32(buf[8:12], r.ValueLen)
	if _, err := io.WriteString(w, r.Key+"\n"); err != nil {
		return err
	}
	_, err := w.Write(buf)
	return err
}

// Decode reads one record from r.
func Decode(r *os.File, off int64) (Record, error) {
	if _, err := r.Seek(off, io.SeekStart); err != nil {
		return Record{}, err
	}
	var key []byte
	for {
		b := make([]byte, 1)
		if _, err := r.Read(b); err != nil {
			return Record{}, err
		}
		if b[0] == '\n' {
			break
		}
		key = append(key, b[0])
	}
	buf := make([]byte, 12)
	if _, err := io.ReadFull(r, buf); err != nil {
		return Record{}, err
	}
	return Record{
		Key:         string(key),
		ValueOffset: binary.LittleEndian.Uint64(buf[0:8]),
		ValueLen:     binary.LittleEndian.Uint32(buf[8:12]),
	}, nil
}
