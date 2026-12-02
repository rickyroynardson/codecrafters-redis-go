package store

type StreamField struct {
	Name  string
	Value string
}

type StreamEntry struct {
	ID     string
	Fields []StreamField
}

func (s *Store) NewStreamEntry(streamKey, id string, fields []StreamField) string {
	s.Stream[streamKey] = append(s.Stream[streamKey], StreamEntry{
		ID:     id,
		Fields: fields,
	})

	return id
}
