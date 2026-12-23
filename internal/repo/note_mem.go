package repo

import (
	"sync"
	"time"

	"example.com/pr11/internal/core"
)

type NoteRepoMem struct {
	mu    sync.Mutex
	notes map[int64]*core.Note
	next  int64
}

func NewNoteRepoMem() *NoteRepoMem {
	return &NoteRepoMem{notes: make(map[int64]*core.Note)}
}

func (r *NoteRepoMem) Create(n core.Note) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	n.ID = r.next
	n.CreatedAt = time.Now() // добавлено
	r.notes[n.ID] = &n
	return n.ID, nil
}

// добавлено: Read (список), Read (по id), Update, Delete
func (r *NoteRepoMem) List() []core.Note {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]core.Note, 0, len(r.notes))
	for _, n := range r.notes {
		out = append(out, *n)
	}
	return out
}

func (r *NoteRepoMem) ByID(id int64) (core.Note, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	n, ok := r.notes[id]
	if !ok {
		return core.Note{}, false
	}
	return *n, true
}

func (r *NoteRepoMem) Update(n core.Note) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.notes[n.ID]; !ok {
		return false
	}
	now := time.Now()
	n.UpdatedAt = &now
	r.notes[n.ID] = &n
	return true
}

func (r *NoteRepoMem) Delete(id int64) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.notes[id]; !ok {
		return false
	}
	delete(r.notes, id)
	return true
}
