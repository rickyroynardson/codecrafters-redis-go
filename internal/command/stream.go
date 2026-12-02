package command

import (
	"github.com/codecrafters-io/redis-starter-go/internal/resp"
	"github.com/codecrafters-io/redis-starter-go/internal/store"
)

func (h *Handler) xadd(args []string) string {
	streamKey := args[1]
	id := args[2]
	fields := make([]store.StreamField, 0, (len(args)-3)/2)
	for i := 3; i < len(args); i += 2 {
		fields = append(fields, store.StreamField{
			Name:  args[i],
			Value: args[i+1],
		})
	}

	res := h.store.NewStreamEntry(streamKey, id, fields)
	return resp.BulkString(res)
}
