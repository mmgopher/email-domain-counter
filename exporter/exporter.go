package exporter

import (
	"encoding/csv"
	"errors"
	"importer/model"
	"io"
	"strconv"
)

type CustomerExporter interface {
	ExportData(data []model.DomainData) error
}

type Option func(*CustomerExporterCSV)

type CustomerExporterCSV struct {
	output    io.Writer
	delimiter rune
	headers   []string
}

func WithDelimiter(delimiter rune) Option {
	return func(ex *CustomerExporterCSV) {
		ex.delimiter = delimiter
	}
}

func WithHeaders(headers []string) Option {
	return func(ex *CustomerExporterCSV) {
		ex.headers = headers
	}
}

// NewCustomerExporter returns a new CustomerExporter that writes customer
// domain data to specified file.
func NewCustomerExporterCSV(output io.Writer, options ...Option) *CustomerExporterCSV {
	exporter := &CustomerExporterCSV{
		output:    output,
		delimiter: ',',
		headers:   []string{"domain", "customer_quantity"},
	}
	for _, option := range options {
		option(exporter)
	}
	return exporter
}

// ExportData writes sorted customer domain data to a CSV file. If file already
// exists, it should be truncated.
func (ex CustomerExporterCSV) ExportData(data []model.DomainData) error {
	if len(data) == 0 {
		return ErrNoDataToExport
	}

	csvWriter := csv.NewWriter(ex.output)
	csvWriter.Comma = ex.delimiter
	csvWriter.Write(ex.headers)
	for _, d := range data {
		csvWriter.Write([]string{d.Domain, strconv.FormatUint(d.CustomerQuantity, 10)})
	}
	csvWriter.Flush()
	if err := csvWriter.Error(); err != nil {
		return errors.Join(ErrWriteData, err)
	}
	return nil
}
