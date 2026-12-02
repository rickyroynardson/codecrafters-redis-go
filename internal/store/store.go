package store

type Store struct {
	String         map[string]Entry
	List           map[string][]string
	BlockedClients map[string][]chan []string
	Stream         map[string][]StreamEntry
}

func New() *Store {
	return &Store{
		String:         make(map[string]Entry),
		List:           make(map[string][]string),
		BlockedClients: make(map[string][]chan []string),
		Stream:         make(map[string][]StreamEntry),
	}
}

func (s *Store) Type(key string) string {
	if _, ok := s.String[key]; ok {
		return "string"
	}

	if _, ok := s.List[key]; ok {
		return "list"
	}

	if _, ok := s.Stream[key]; ok {
		return "stream"
	}

	return "none"
}
