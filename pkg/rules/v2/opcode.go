package v2

import (
	"encoding/json"
	"fmt"
)

type OpCode int

const (
	OpCodeUnsert OpCode = iota
	OpCodeEquals
	OpCodeNotEquals
)

var opCodeNames = map[OpCode]string{
	OpCodeEquals:    "equals",
	OpCodeNotEquals: "notEquals",
}

var opCodeFuncs = map[OpCode]func(a, b any) bool{
	OpCodeEquals:    func(a, b any) bool { return a == b },
	OpCodeNotEquals: func(a, b any) bool { return a != b },
}

func (oc OpCode) String() string { return opCodeNames[oc] }

func ToOpCode(s string) (OpCode, error) {
	switch s {
	case "equals":
		return OpCodeEquals, nil
	case "notEquals":
		return OpCodeNotEquals, nil
	default:
		return OpCodeUnsert, fmt.Errorf("invalid opcode: %s", s)
	}
}

func (oc OpCode) MarshalJSON() ([]byte, error) { return json.Marshal(oc.String()) }

func (oc *OpCode) UnmarshalJSON(data []byte) error {
	var ocString string
	if err := json.Unmarshal(data, &ocString); err != nil {
		return err
	}

	parsed, err := ToOpCode(ocString)
	if err != nil {
		return err
	}

	*oc = parsed
	return nil
}

func (oc OpCode) Apply(a, b any) bool { return opCodeFuncs[oc](a, b) }
