package pager

import (
	"fmt"
	"os"
)

const PageSize = 4096

type PageID uint32

const InvalidPageID PageID = ^PageID(0)

type Page [PageSize]byte

type Pager struct {
	file     *os.File
	numPages uint32
}

func Open(path string) (*Pager, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0600)
	if err != nil {
		return nil, fmt.Errorf("pager: open %s: %w", path, err)
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, fmt.Errorf("pager: stat: %w", err)
	}
	size := info.Size()
	if size%PageSize != 0 {
		f.Close()
		return nil, fmt.Errorf("pager: file size %d is not a multiple of page size %d", size, PageSize)
	}
	return &Pager{
		file:     f,
		numPages: uint32(size / PageSize),
	}, nil
}

func (p *Pager) ReadPage(id PageID) (*Page, error) {
	if uint32(id) >= p.numPages {
		return nil, fmt.Errorf("pager: page %d out of range (have %d pages)", id, p.numPages)
	}
	page := new(Page)
	if _, err := p.file.ReadAt(page[:], int64(id)*PageSize); err != nil {
		return nil, fmt.Errorf("pager: read page %d: %w", id, err)
	}
	return page, nil
}

func (p *Pager) WritePage(id PageID, page *Page) error {
	if _, err := p.file.WriteAt(page[:], int64(id)*PageSize); err != nil {
		return fmt.Errorf("pager: write page %d: %w", id, err)
	}
	if uint32(id) >= p.numPages {
		p.numPages = uint32(id) + 1
	}
	return nil
}

func (p *Pager) Allocate() (PageID, error) {
	id := PageID(p.numPages)
	var empty Page
	if err := p.WritePage(id, &empty); err != nil {
		return InvalidPageID, err
	}
	return id, nil
}

func (p *Pager) NumPages() uint32 { return p.numPages }

func (p *Pager) Sync() error { return p.file.Sync() }

func (p *Pager) Close() error { return p.file.Close() }
