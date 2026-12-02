package command

import (
	"errors"

	"github.com/codecrafters-io/redis-starter-go/internal/resp"
	"github.com/codecrafters-io/redis-starter-go/internal/store"
)

func (h *Handler) xadd(args []string) (string, error) {
	if len(args) < 3 {
		return "", errors.New("invalid argument")
	}

	pairs := args[3:]
	if len(pairs) == 0 || len(pairs)%2 != 0 {
		return "", errors.New("invalid argument")
	}

	streamKey := args[1]
	id := args[2]
	fields := make([]store.StreamField, 0, len(pairs)/2)
	for i := 0; i < len(pairs); i += 2 {
		fields = append(fields, store.StreamField{
			Name:  pairs[i],
			Value: pairs[i+1],
		})
	}

	res := h.store.NewStreamEntry(streamKey, id, fields)
	return resp.BulkString(res), nil
}
