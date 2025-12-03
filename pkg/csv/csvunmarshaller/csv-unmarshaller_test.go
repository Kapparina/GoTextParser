package csvunmarshaller

import (
	"bytes"
	"testing"
)

type TestRecord struct {
	Name  string `csv:"name"`
	Age   int    `csv:"age"`
	Email string `csv:"email"`
}

var unmarshalTests = []struct {
	name      string
	input     string
	output    []TestRecord
	expectErr bool
}{
	{
		name: "valid CSV",
		input: `name,age,email
John Doe,30,johndoe@example.com
Jane Smith,25,janesmith@example.com`,
		output: []TestRecord{
			{"John Doe", 30, "johndoe@example.com"},
			{"Jane Smith", 25, "janesmith@example.com"},
		},
		expectErr: false,
	},
	{
		name:      "empty CSV",
		input:     "",
		output:    nil,
		expectErr: true,
	},
	{
		name: "invalid CSV format",
		input: `name,age,email
John Doe,thirty,johndoe@example.com`,
		output:    nil,
		expectErr: true,
	},
	{
		name:      "valid CSV with BOM",
		input:     "\uFEFFname,age,email\nJohn Doe,30,johndoe@example.com",
		output:    []TestRecord{{"John Doe", 30, "johndoe@example.com"}},
		expectErr: false,
	},
	{
		name:      "missing header",
		input:     "John Doe,30,johndoe@example.com",
		output:    nil,
		expectErr: true,
	},
	{
		name:      "empty data with header only",
		input:     `name,age,email`,
		output:    nil,
		expectErr: false,
	},
	{
		name: "trailing empty line",
		input: `name,age,email
John Doe,30,johndoe@example.com
`,
		output:    []TestRecord{{"John Doe", 30, "johndoe@example.com"}},
		expectErr: false,
	},
	{
		name: "newline in cell value",
		input: `name,age,email
John 
Doe,30,johndoe@example.com
`,
		output:    nil,
		expectErr: true,
	},
}

func TestUnmarshal(t *testing.T) {
	t.Log("Running unmarshaller unmarshalTests")
	for _, tt := range unmarshalTests {
		t.Run(tt.name, func(t *testing.T) {
			var result []TestRecord
			err := csvUnmarshaller{}.Unmarshal(bytes.NewReader([]byte(tt.input)), &result)
			if (err != nil) != tt.expectErr {
				t.Errorf("expected error: %v, got: %v", tt.expectErr, err)
			}
			if !tt.expectErr && !equal(result, tt.output) {
				t.Errorf("expected: %v, got: %v", tt.output, result)
			}
		})
	}
}

func equal(a, b []TestRecord) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
