package store

import (
	"sort"
	"sync"
)

// Article is one persisted row. The store stands in for the GORM backend the
// Gin service writes through; what matters for the migration is the recorded
// effect of each write, not the ORM itself.
type Article struct {
	Slug  string
	Title string
	Body  string
}

// Comment is one persisted comment row keyed by an auto-incrementing id.
type Comment struct {
	ID   int
	Slug string
	Body string
}

// Store is the single backend both the Gin service and its Echo port must
// write through. DeleteCount and the row maps are the observable effect a
// framework rewrite can land in the wrong place while the status line agrees.
type Store struct {
	mu          sync.Mutex
	articles    map[string]Article
	comments    map[int]Comment
	nextID      int
	DeleteCount int
}

func New() *Store {
	return &Store{articles: map[string]Article{}, comments: map[int]Comment{}, nextID: 1}
}

// SaveArticle inserts or replaces a row and reports the resulting row count.
func (s *Store) SaveArticle(a Article) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.articles[a.Slug] = a
	return len(s.articles)
}

// FindArticle returns the row and whether it was present.
func (s *Store) FindArticle(slug string) (Article, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.articles[slug]
	return a, ok
}

// ListSlugs returns the slugs in sorted order, which the list route serialises.
func (s *Store) ListSlugs() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]string, 0, len(s.articles))
	for slug := range s.articles {
		out = append(out, slug)
	}
	sort.Strings(out)
	return out
}

// DeleteArticle issues a delete regardless of existence and records that a
// delete reached the backend. This is the idempotent writeback the Gin handler
// performs: the effect is a delete attempt and a non-increasing row count, not
// a 404 when the row is absent.
func (s *Store) DeleteArticle(slug string) (removed bool, rows int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.DeleteCount++
	_, ok := s.articles[slug]
	if ok {
		delete(s.articles, slug)
	}
	return ok, len(s.articles)
}

// SaveComment inserts a comment under an auto-incrementing id.
func (s *Store) SaveComment(slug, body string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := s.nextID
	s.nextID++
	s.comments[id] = Comment{ID: id, Slug: slug, Body: body}
	return id
}

// DeleteComment issues a delete regardless of existence, same contract as
// DeleteArticle.
func (s *Store) DeleteComment(id int) (removed bool, rows int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.DeleteCount++
	_, ok := s.comments[id]
	if ok {
		delete(s.comments, id)
	}
	return ok, len(s.comments)
}

// Rows reports the current article row count, the recorded persistence effect.
func (s *Store) Rows() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.articles)
}
