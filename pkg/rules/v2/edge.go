package v2

import (
	"encoding/json"
	"fmt"
)

type EdgeKind int

const (
	EdgeKindUnset EdgeKind = iota
	EdgeKindAnd
	EdgeKindOr
)

var edgeKindNames = map[EdgeKind]string{
	EdgeKindUnset: "",
	EdgeKindAnd:   "and",
	EdgeKindOr:    "or",
}

func (ek EdgeKind) String() string { return edgeKindNames[ek] }

func ToEdgeKind(s string) (EdgeKind, error) {
	switch s {
	case "and":
		return EdgeKindAnd, nil
	case "or":
		return EdgeKindOr, nil
	default:
		return EdgeKindUnset, fmt.Errorf("invalid edge kind: %s", s)
	}
}

func (ek EdgeKind) MarshalJSON() ([]byte, error) { return json.Marshal(ek.String()) }

func (ek *EdgeKind) UnmarshalJSON(data []byte) error {
	var ekString string
	if err := json.Unmarshal(data, &ekString); err != nil {
		return err
	}

	parsed, err := ToEdgeKind(ekString)
	if err != nil {
		return err
	}

	*ek = parsed
	return nil
}
