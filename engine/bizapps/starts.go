package bizapps

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"slices"
)

//go:embed starts/*.json
var startFiles embed.FS

// startOrder is the order they are shown in.
var startOrder = []string{"booking", "tracking", "membership", "school", "balance"}

var startDocs = func() map[string][]byte {
	out := map[string][]byte{}
	for _, id := range startOrder {
		raw, err := startFiles.ReadFile("starts/" + id + ".json")
		if err != nil {
			panic(err)
		}
		if _, err := ReadStart(raw); err != nil {
			panic(fmt.Sprintf("start %s: %v", id, err))
		}
		out[id] = raw
	}
	return out
}()

// ReadStart reads a start; a key it does not know is refused.
func ReadStart(raw []byte) (*Start, error) {
	s := &Start{}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(s); err != nil {
		return nil, err
	}
	if s.Tables == nil {
		s.Tables = []StartTable{}
	}
	return s, nil
}

// Starts are the ready-made ones, in order, each its own copy.
func Starts() []*Start {
	var out []*Start
	for _, id := range startOrder {
		s, _ := StartNamed(id)
		out = append(out, s)
	}
	return out
}

// StartNamed is one by its id.
func StartNamed(id string) (*Start, bool) {
	if !slices.Contains(startOrder, id) {
		return nil, false
	}
	s, err := ReadStart(startDocs[id])
	return s, err == nil
}
