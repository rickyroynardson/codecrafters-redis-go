package store

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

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

func (s *Store) ValidateStreamID(streamKey, id string) (string, error) {
	if id == "0-0" {
		return id, errors.New("The ID specified in XADD must be greater than 0-0")
	}

	microSecondID, sequenceNumber := parseStreamID(id)
	if microSecondID == "*" {
		microSecondID = strconv.FormatInt(time.Now().UnixMilli(), 10)
	}

	if len(s.Stream[streamKey]) == 0 {
		if sequenceNumber == "*" {
			sequenceNumber = "0"

			if microSecondID == "0" {
				sequenceNumber = "1"
			}
		}
		id = fmt.Sprintf("%s-%s", microSecondID, sequenceNumber)
		return id, nil
	}

	latestID := s.Stream[streamKey][len(s.Stream[streamKey])-1].ID
	latestMicroSecondID, latestSequenceNumber := parseStreamID(latestID)

	if sequenceNumber == "*" {
		sequenceNumber = "0"

		if latestMicroSecondID == microSecondID {
			sequenceNumber = "1"
		}

		if latestSequenceNumber == "0" {
			sequenceNumber = "1"
		}
	}

	microSecondIDInt, _ := strconv.Atoi(microSecondID)
	latestMicroSecondIDInt, _ := strconv.Atoi(latestMicroSecondID)
	sequenceNumberInt, _ := strconv.Atoi(sequenceNumber)
	latestSequenceNumberInt, _ := strconv.Atoi(latestSequenceNumber)

	if latestMicroSecondIDInt > microSecondIDInt {
		return id, errors.New("The ID specified in XADD is equal or smaller than the target stream top item")
	}
	if latestMicroSecondIDInt == microSecondIDInt && latestSequenceNumberInt >= sequenceNumberInt {
		return id, errors.New("The ID specified in XADD is equal or smaller than the target stream top item")
	}

	id = fmt.Sprintf("%s-%s", microSecondID, sequenceNumber)

	return id, nil
}

func parseStreamID(id string) (string, string) {
	parts := strings.SplitN(id, "-", 2)

	if len(parts) != 2 {
		return "*", "*"
	}

	return parts[0], parts[1]
}
