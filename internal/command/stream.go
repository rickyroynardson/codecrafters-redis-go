package command

import (
	"github.com/codecrafters-io/redis-starter-go/internal/resp"
	"github.com/codecrafters-io/redis-starter-go/internal/store"
)

func (h *Handler) xadd(args []string) string {
	if len(args) < 3 {
		return resp.Error("invalid argument")
	}

	pairs := args[3:]
	if len(pairs) == 0 || len(pairs)%2 != 0 {
		return resp.Error("invalid argument")
	}

	streamKey := args[1]
	id := args[2]

	id, err := h.store.ValidateStreamID(streamKey, id)
	if err != nil {
		return resp.Error(err.Error())
	}

	fields := make([]store.StreamField, 0, len(pairs)/2)
	for i := 0; i < len(pairs); i += 2 {
		fields = append(fields, store.StreamField{
			Name:  pairs[i],
			Value: pairs[i+1],
		})
	}

	res := h.store.NewStreamEntry(streamKey, id, fields)
	return resp.BulkString(res)
}
