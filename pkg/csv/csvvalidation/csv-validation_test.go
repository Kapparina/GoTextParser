package csvvalidation

import (
	"bytes"
	"testing"
)

type TestRecord struct {
	Name  string `csv:"name"`
	Age   int    `csv:"age"`
	Email string `csv:"email"`
}

var validationTests = []struct {
	name      string
	input     string
	expectErr bool
}{
	{
		name: "valid CSV",
		input: `name,age,email
John Doe,30,johndoe@example.com
Jane Smith,25,janesmith@example.com`,
		expectErr: false,
	},
	{
		name:      "empty CSV",
		input:     "",
		expectErr: true,
	},
	{
		name: "invalid CSV format",
		input: `name,age,email
John Doe,thirty,johndoe@example.com`,
		expectErr: true,
	},
	{
		name:      "valid CSV with BOM",
		input:     "\uFEFFname,age,email\nJohn Doe,30,johndoe@example.com",
		expectErr: false,
	},
	{
		name:      "missing header",
		input:     "John Doe,30,johndoe@example.com",
		expectErr: false,
	},
	{
		name:      "empty data with header only",
		input:     `name,age,email`,
		expectErr: false,
	},
	{
		name: "trailing empty line",
		input: `name,age,email
John Doe,30,johndoe@example.com
`,
		expectErr: false,
	},
	{
		name: "newline in cell value",
		input: `name,age,email
"John
 Doe",30,johndoe@example.com
`,
		expectErr: true,
	},
}

func TestValidateNoNewLines(t *testing.T) {
	t.Log("Running validation unmarshalTests")
	for _, tt := range validationTests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateNoNewLines[TestRecord](bytes.NewReader([]byte(tt.input)))
			if (err != nil) != tt.expectErr {
				t.Errorf("expected error: %v, got: %v", tt.expectErr, err)
			}
		})
	}
}
