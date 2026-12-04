package schema_test

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func TestDescriptorConstraintsPermitALinkedPayload(t *testing.T) {
	raw, err := os.ReadFile("../objects/descriptor.json")
	if err != nil {
		t.Fatal(err)
	}

	var definition struct {
		Constraints struct {
			AtLeastOne []string `json:"at_least_one"`
			JustOne    []string `json:"just_one"`
		} `json:"constraints"`
	}
	if err := json.Unmarshal(raw, &definition); err != nil {
		t.Fatal(err)
	}
	if len(definition.Constraints.JustOne) != 0 {
		t.Fatalf("just_one = %v, want it removed", definition.Constraints.JustOne)
	}
	want := []string{"urls", "data", "json"}
	if got := definition.Constraints.AtLeastOne; !reflect.DeepEqual(got, want) {
		t.Fatalf("at_least_one = %v, want %v", got, want)
	}

	exampleRaw, err := os.ReadFile("testdata/link-only-descriptor.json")
	if err != nil {
		t.Fatal(err)
	}
	var example map[string]any
	if err := json.Unmarshal(exampleRaw, &example); err != nil {
		t.Fatal(err)
	}
	if _, present := example["data"]; present {
		t.Fatal("link-only example unexpectedly contains data")
	}
	if _, present := example["json"]; present {
		t.Fatal("link-only example unexpectedly contains json")
	}
	urls, ok := example["urls"].([]any)
	if !ok || len(urls) == 0 {
		t.Fatal("link-only example must contain at least one URL")
	}
}
