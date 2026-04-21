package wal

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
)

type RecordType uint8

const (
	RecordWrite  RecordType = 1
	RecordCommit RecordType = 2
	RecordAbort  RecordType = 3
)

// Record is a single WAL entry.
// On-disk format: [type(1)][txID(8)][pageID(4)][dataLen(4)][data...]
type Record struct {
	Type   RecordType
	TxID   uint64
	PageID uint32
	Data   []byte
}

var ErrCorruptLog = errors.New("wal: corrupt log record")

type WAL struct {
	f *os.File
}

func Open(path string) (*WAL, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0600)
	if err != nil {
		return nil, fmt.Errorf("wal: open %s: %w", path, err)
	}
	return &WAL{f: f}, nil
}

func (w *WAL) Append(r Record) error {
	buf := make([]byte, 17+len(r.Data))
	buf[0] = byte(r.Type)
	binary.LittleEndian.PutUint64(buf[1:9], r.TxID)
	binary.LittleEndian.PutUint32(buf[9:13], r.PageID)
	binary.LittleEndian.PutUint32(buf[13:17], uint32(len(r.Data)))
	copy(buf[17:], r.Data)

	if _, err := w.f.Write(buf); err != nil {
		return fmt.Errorf("wal: append: %w", err)
	}
	return w.f.Sync()
}

func (w *WAL) ReadAll() ([]Record, error) {
	if _, err := w.f.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	var records []Record
	for {
		header := make([]byte, 17)
		if _, err := io.ReadFull(w.f, header); err != nil {
			if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
				break
			}
			return nil, fmt.Errorf("wal: read header: %w", err)
		}
		dataLen := binary.LittleEndian.Uint32(header[13:17])
		var data []byte
		if dataLen > 0 {
			data = make([]byte, dataLen)
			if _, err := io.ReadFull(w.f, data); err != nil {
				return nil, ErrCorruptLog
			}
		}
		records = append(records, Record{
			Type:   RecordType(header[0]),
			TxID:   binary.LittleEndian.Uint64(header[1:9]),
			PageID: binary.LittleEndian.Uint32(header[9:13]),
			Data:   data,
		})
	}
	return records, nil
}

func (w *WAL) Close() error { return w.f.Close() }
