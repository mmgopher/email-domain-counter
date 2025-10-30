package exporter

import (
	"bytes"
	"importer/importer"
	"importer/model"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExportData(t *testing.T) {
	buff := &bytes.Buffer{}
	data := []model.DomainData{
		{
			Domain:           "livejournal.com",
			CustomerQuantity: 12,
		},
		{
			Domain:           "microsoft.com",
			CustomerQuantity: 22,
		},
		{
			Domain:           "newsvine.com",
			CustomerQuantity: 15,
		},
		{
			Domain:           "pinteres.uk",
			CustomerQuantity: 10,
		},
		{
			Domain:           "yandex.ru",
			CustomerQuantity: 43,
		},
	}
	exporter := NewCustomerExporterCSV(buff)

	err := exporter.ExportData(data)
	if err != nil {
		t.Fatal(err)
	}

	if len(buff.String()) == 0 {
		t.Fatal("no data written to buffer")
	}
}

func TestExportEmptyData(t *testing.T) {
	buff := &bytes.Buffer{}
	exporter := NewCustomerExporterCSV(buff)

	err := exporter.ExportData(nil)
	require.ErrorIs(t, err, ErrNoDataToExport)
}

func BenchmarkImportDomainData(b *testing.B) {
	b.StopTimer()
	path := "./test_output.csv"

	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY, os.ModeAppend|0664)
	if err != nil {
		b.Fatal(err)
	}

	defer file.Close()

	dataPath := "../importer/benchmark10k.csv"
	importer := importer.NewCustomerImporterCSV(dataPath)
	data, err := importer.ImportDomainData()
	if err != nil {
		b.Error(err)
	}
	exporter := NewCustomerExporterCSV(file)

	b.StartTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if err := exporter.ExportData(data); err != nil {
			b.Fatal(err)
		}
	}
}
