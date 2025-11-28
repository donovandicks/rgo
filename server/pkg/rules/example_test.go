//go:build unit

package rules_test

import (
	"encoding/json"
	"fmt"

	"github.com/donovandicks/rgo/server/pkg/rules"
	"gopkg.in/yaml.v3"
)

func ExampleRule_serde_json() {
	var version int16 = 1
	r := rules.Rule{
		Name:    "Size Small",
		Version: &version,
		Graph: &rules.Node{
			Condition: rules.Condition{
				Attribute: "size",
				Operation: rules.OpEquals,
				TestValue: "small",
			},
		},
	}

	bs, _ := json.MarshalIndent(r, "", "  ")
	fmt.Println(string(bs))

	// Output:
	// {
	//   "name": "Size Small",
	//   "version": 1,
	//   "graph": {
	//     "condition": {
	//       "attribute": "size",
	//       "operation": "equals",
	//       "testValue": "small"
	//     }
	//   }
	// }
}

func ExampleRule_serde_yaml() {
	var version int16 = 1
	r := rules.Rule{
		Name:    "Size Small",
		Version: &version,
		Graph: &rules.Node{
			Condition: rules.Condition{
				Attribute: "size",
				Operation: rules.OpEquals,
				TestValue: "small",
			},
		},
	}

	bs, _ := yaml.Marshal(r)
	fmt.Println(string(bs))

	// Output:
	// name: Size Small
	// version: 1
	// graph:
	//     condition:
	//         attribute: size
	//         operation: equals
	//         testValue: small
}
