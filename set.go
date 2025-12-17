package mapcache

type Set struct {
	storage map[string]struct{}
}

func NewSet() Set {
	return Set{
		storage: make(map[string]struct{}),
	}
}

func (s *Set) ISMEMBER(key string) bool {
	_, ok := s.storage[key]

	return ok
}

func (s *Set) ADD(values ...string) {
	for _, v := range values {
		s.storage[v] = struct{}{}
	}
}

func (s *Set) Remove(values ...string) {
	for _, v := range values {
		delete(s.storage, v)
	}
}
