package rules_test

import (
	"encoding/json"
	"fmt"

	"github.com/donovandicks/rgo/pkg/rules"
	"gopkg.in/yaml.v3"
)

func ExampleNode_serde_json() {
	r := rules.Node{
		Condition: rules.Condition{
			Attribute: "size",
			Operation: rules.OpEquals,
			TestValue: "small",
		},
	}

	bs, _ := json.MarshalIndent(r, "", "  ")
	fmt.Println(string(bs))

	// Output:
	// {
	//   "condition": {
	//     "attribute": "size",
	//     "operation": "equals",
	//     "testValue": "small"
	//   }
	// }
}

func ExampleNode_serde_yaml() {
	r := rules.Node{
		Condition: rules.Condition{
			Attribute: "size",
			Operation: rules.OpEquals,
			TestValue: "small",
		},
	}

	bs, _ := yaml.Marshal(r)
	fmt.Println(string(bs))

	// Output:
	// condition:
	//     attribute: size
	//     operation: equals
	//     testValue: small
}
