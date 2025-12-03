package csvunmarshaller

import (
	"encoding/csv"
	"io"

	"github.com/dimchansky/utfbom"
	"github.com/gocarina/gocsv"
)

var DefaultCsvUnmarshaller CsvUnmarshaller = csvUnmarshaller{}

func init() {
	gocsv.FailIfUnmatchedStructTags = true
	gocsv.FailIfDoubleHeaderNames = true
}

type CsvUnmarshaller interface {
	Unmarshal(csvData io.Reader, recordStruct any) error
}

type csvUnmarshaller struct{}

func (c csvUnmarshaller) Unmarshal(data io.Reader, records any) error {
	reader := csv.NewReader(utfbom.SkipOnly(data))
	return gocsv.UnmarshalCSV(reader, records)
}
