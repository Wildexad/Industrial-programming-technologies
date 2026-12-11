package task

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

var ErrNotFound = errors.New("task not found")

// Repo — хранилище задач в памяти с опциональным сохранением на диск.
type Repo struct {
	mu    sync.RWMutex
	seq   int64
	items map[int64]*Task
	file  string // путь к JSON-файлу на диске (пустая строка — без сохранения)
}

// NewRepo создаёт хранилище; если file не пуст, при старте читает JSON-файл
// (дополнительное задание 3), а при каждом изменении сохраняет его обратно.
func NewRepo(file string) *Repo {
	r := &Repo{items: make(map[int64]*Task), file: file}
	r.load()
	return r
}

// ListOptions — параметры выборки: фильтр по done, страница и размер страницы.
type ListOptions struct {
	Done  *bool // фильтр по признаку выполнения (nil — без фильтра)
	Page  int   // номер страницы, начиная с 1 (0 — без пагинации)
	Limit int   // количество элементов на странице (0 — все)
}

func (r *Repo) load() {
	if r.file == "" {
		return
	}
	data, err := os.ReadFile(r.file)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Printf("repo: cannot read %s: %v", r.file, err)
		}
		return // файла ещё нет — стартуем с пустого списка
	}
	var items []*Task
	if err := json.Unmarshal(data, &items); err != nil {
		log.Printf("repo: cannot parse %s: %v", r.file, err)
		return
	}
	for _, t := range items {
		if t == nil {
			continue
		}
		if t.ID > r.seq {
			r.seq = t.ID
		}
		r.items[t.ID] = t
	}
	log.Printf("repo: loaded %d tasks from %s", len(r.items), r.file)
}

// save записывает все задачи в файл; вызывать при удержанной блокировке mu.
func (r *Repo) save() {
	if r.file == "" {
		return
	}
	data, err := json.MarshalIndent(r.listLocked(), "", "  ")
	if err != nil {
		log.Printf("repo: cannot encode tasks: %v", err)
		return
	}
	if dir := filepath.Dir(r.file); dir != "" && dir != "." {
		_ = os.MkdirAll(dir, 0o755)
	}
	if err := os.WriteFile(r.file, data, 0o644); err != nil {
		log.Printf("repo: cannot write %s: %v", r.file, err)
	}
}

// listLocked возвращает задачи, отсортированные по ID (нужно для пагинации).
func (r *Repo) listLocked() []*Task {
	out := make([]*Task, 0, len(r.items))
	for _, t := range r.items {
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// List — полный список задач (сортировка по ID).
func (r *Repo) List() []*Task {
	return r.ListFiltered(ListOptions{})
}

// ListFiltered — список задач с фильтром по done и пагинацией.
func (r *Repo) ListFiltered(opts ListOptions) []*Task {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := r.listLocked()

	if opts.Done != nil {
		out := make([]*Task, 0, len(list))
		for _, t := range list {
			if t.Done == *opts.Done {
				out = append(out, t)
			}
		}
		list = out
	}

	if opts.Limit > 0 {
		page := opts.Page
		if page < 1 {
			page = 1
		}
		start := (page - 1) * opts.Limit
		if start >= len(list) {
			return []*Task{}
		}
		end := start + opts.Limit
		if end > len(list) {
			end = len(list)
		}
		list = list[start:end]
	}
	return list
}

func (r *Repo) Get(id int64) (*Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	t, ok := r.items[id]
	if !ok {
		return nil, ErrNotFound
	}
	return t, nil
}

func (r *Repo) Create(title string) *Task {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.seq++
	now := time.Now()
	t := &Task{ID: r.seq, Title: title, CreatedAt: now, UpdatedAt: now, Done: false}
	r.items[t.ID] = t
	r.save()
	return t
}

func (r *Repo) Update(id int64, title string, done bool) (*Task, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.items[id]
	if !ok {
		return nil, ErrNotFound
	}
	t.Title = title
	t.Done = done
	t.UpdatedAt = time.Now()
	r.save()
	return t, nil
}

func (r *Repo) Delete(id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[id]; !ok {
		return ErrNotFound
	}
	delete(r.items, id)
	r.save()
	return nil
}
