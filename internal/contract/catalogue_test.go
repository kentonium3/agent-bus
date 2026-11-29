package contract

import (
	"bytes"
	"os"
	"testing"
)

func TestCatalogueCopy(t *testing.T) {
	data, err := os.ReadFile("../../docs/design/slice-1-contracts/catalogue.json")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, catalogueJSON) {
		t.Fatal("embedded catalogue differs from contract")
	}
}
