package tablelock

import "sync"

var TableLock = NewTableLock()

type TableLockMgr struct {
	mu    sync.Mutex
	locks map[string]*sync.Mutex
}

func NewTableLock() *TableLockMgr {
	return &TableLockMgr{locks: make(map[string]*sync.Mutex)}
}

func (tl *TableLockMgr) Lock(table string) {
	tl.mu.Lock()
	l, ok := tl.locks[table]
	if !ok {
		l = &sync.Mutex{}
		tl.locks[table] = l
	}
	tl.mu.Unlock()
	l.Lock()
}

func (tl *TableLockMgr) Unlock(table string) {
	tl.mu.Lock()
	l := tl.locks[table]
	tl.mu.Unlock()
	l.Unlock()
}
