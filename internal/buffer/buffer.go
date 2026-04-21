package buffer

import (
	"container/list"
	"errors"
	"fmt"

	"github.com/adinhelfand/minidb/internal/pager"
)

var ErrNoFreeFrames = errors.New("buffer: no evictable frames")

type frame struct {
	id     pager.PageID
	page   *pager.Page
	dirty  bool
	pinned int
}

type BufferPool struct {
	pgr    *pager.Pager
	cap    int
	frames map[pager.PageID]*list.Element
	lru    *list.List
}

func New(p *pager.Pager, capacity int) *BufferPool {
	return &BufferPool{
		pgr:    p,
		cap:    capacity,
		frames: make(map[pager.PageID]*list.Element),
		lru:    list.New(),
	}
}

func (bp *BufferPool) FetchPage(id pager.PageID) (*pager.Page, error) {
	if el, ok := bp.frames[id]; ok {
		bp.lru.MoveToFront(el)
		el.Value.(*frame).pinned++
		return el.Value.(*frame).page, nil
	}
	if bp.lru.Len() >= bp.cap {
		if err := bp.evict(); err != nil {
			return nil, err
		}
	}
	pg, err := bp.pgr.ReadPage(id)
	if err != nil {
		return nil, fmt.Errorf("buffer: fetch page %d: %w", id, err)
	}
	f := &frame{id: id, page: pg, pinned: 1}
	el := bp.lru.PushFront(f)
	bp.frames[id] = el
	return pg, nil
}

func (bp *BufferPool) UnpinPage(id pager.PageID, dirty bool) {
	if el, ok := bp.frames[id]; ok {
		f := el.Value.(*frame)
		if f.pinned > 0 {
			f.pinned--
		}
		if dirty {
			f.dirty = true
		}
	}
}

func (bp *BufferPool) FlushAll() error {
	for _, el := range bp.frames {
		f := el.Value.(*frame)
		if f.dirty {
			if err := bp.pgr.WritePage(f.id, f.page); err != nil {
				return err
			}
			f.dirty = false
		}
	}
	return nil
}

func (bp *BufferPool) evict() error {
	for el := bp.lru.Back(); el != nil; el = el.Prev() {
		f := el.Value.(*frame)
		if f.pinned > 0 {
			continue
		}
		if f.dirty {
			if err := bp.pgr.WritePage(f.id, f.page); err != nil {
				return err
			}
		}
		delete(bp.frames, f.id)
		bp.lru.Remove(el)
		return nil
	}
	return ErrNoFreeFrames
}
