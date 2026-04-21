package storage

import (
	"encoding/binary"
	"errors"

	"github.com/adinhelfand/minidb/internal/pager"
)

const (
	pageHeaderSize = 6 // numSlots(2) + freeSpaceStart(2) + freeSpaceEnd(2)
	slotEntrySize  = 4 // offset(2) + length(2)
)

var (
	ErrPageFull    = errors.New("storage: page full")
	ErrInvalidSlot = errors.New("storage: invalid slot id")
)

type SlotID uint16

// SlottedPage manages row storage within a fixed-size page.
// Layout: [header | slot array →  ...free space...  ← row data]
type SlottedPage struct {
	raw *pager.Page
}

func WrapPage(p *pager.Page) *SlottedPage {
	sp := &SlottedPage{raw: p}
	if sp.freeSpaceEnd() == 0 {
		sp.setFreeSpaceStart(pageHeaderSize)
		sp.setFreeSpaceEnd(pager.PageSize)
	}
	return sp
}

func (sp *SlottedPage) Insert(row []byte) (SlotID, error) {
	rowLen := uint16(len(row))
	needed := slotEntrySize + int(rowLen)
	avail := int(sp.freeSpaceEnd()) - int(sp.freeSpaceStart())
	if avail < needed {
		return 0, ErrPageFull
	}

	dataOffset := sp.freeSpaceEnd() - rowLen
	copy(sp.raw[dataOffset:], row)

	slotID := SlotID(sp.numSlots())
	sp.appendSlot(dataOffset, rowLen)
	sp.setFreeSpaceEnd(dataOffset)
	return slotID, nil
}

func (sp *SlottedPage) Get(id SlotID) ([]byte, error) {
	if uint16(id) >= sp.numSlots() {
		return nil, ErrInvalidSlot
	}
	off, ln := sp.slotAt(id)
	buf := make([]byte, ln)
	copy(buf, sp.raw[off:off+ln])
	return buf, nil
}

func (sp *SlottedPage) NumSlots() uint16 { return sp.numSlots() }

func (sp *SlottedPage) numSlots() uint16 {
	return binary.LittleEndian.Uint16(sp.raw[0:2])
}

func (sp *SlottedPage) freeSpaceStart() uint16 {
	return binary.LittleEndian.Uint16(sp.raw[2:4])
}

func (sp *SlottedPage) setFreeSpaceStart(v uint16) {
	binary.LittleEndian.PutUint16(sp.raw[2:4], v)
}

func (sp *SlottedPage) freeSpaceEnd() uint16 {
	return binary.LittleEndian.Uint16(sp.raw[4:6])
}

func (sp *SlottedPage) setFreeSpaceEnd(v uint16) {
	binary.LittleEndian.PutUint16(sp.raw[4:6], v)
}

func (sp *SlottedPage) appendSlot(offset, length uint16) {
	base := int(sp.freeSpaceStart())
	binary.LittleEndian.PutUint16(sp.raw[base:base+2], offset)
	binary.LittleEndian.PutUint16(sp.raw[base+2:base+4], length)
	sp.setFreeSpaceStart(uint16(base) + slotEntrySize)
	binary.LittleEndian.PutUint16(sp.raw[0:2], sp.numSlots()+1)
}

func (sp *SlottedPage) slotAt(id SlotID) (offset, length uint16) {
	base := pageHeaderSize + int(id)*slotEntrySize
	offset = binary.LittleEndian.Uint16(sp.raw[base : base+2])
	length = binary.LittleEndian.Uint16(sp.raw[base+2 : base+4])
	return
}
