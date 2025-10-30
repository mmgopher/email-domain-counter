package importer

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestImportData(t *testing.T) {
	path := "./test_data.csv"
	importer := NewCustomerImporterCSV(path)

	_, err := importer.ImportDomainData()
	if err != nil {
		t.Error(err)
	}
}

func TestImportDataSort(t *testing.T) {
	sortedDomains := []string{
		"360.cn", "acquirethisname.com", "blogtalkradio.com",
		"chicagotribune.com", "cnet.com", "cyberchimps.com",
		"github.io", "hubpages.com", "rediff.com", "statcounter.com",
	}
	path := "./test_data.csv"
	importer := NewCustomerImporterCSV(path)
	data, err := importer.ImportDomainData()
	if err != nil {
		t.Error(err)
	}
	require.NotNil(t, data)
	for i, v := range data {
		if v.Domain != sortedDomains[i] {
			t.Errorf("data not sorted properly. mismatch:\nhave: %v\nwant: %v", v.Domain, sortedDomains[i])
		}
	}
}

func TestImportInvalidPath(t *testing.T) {
	path := ""
	importer := NewCustomerImporterCSV(path)

	_, err := importer.ImportDomainData()
	require.ErrorIs(t, err, ErrPathRequired)

}

func TestImportInvalidData(t *testing.T) {
	path := "./test_invalid_data.csv"
	importer := NewCustomerImporterCSV(path)

	_, err := importer.ImportDomainData()
	require.ErrorIs(t, err, ErrProcessRecord)
}

func TestImportReturnsData(t *testing.T) {
	path := "./test_data.csv"
	importer := NewCustomerImporterCSV(path)

	data, err := importer.ImportDomainData()
	if err != nil {
		t.Error(err)
	}
	if len(data) == 0 {
		t.Error("no data returned")
	}
}

func TestImporWithPipeDelimiterReverseOrder(t *testing.T) {
	sortedDomains := []string{
		"statcounter.com", "rediff.com", "hubpages.com",
		"github.io", "cyberchimps.com", "cnet.com",
		"chicagotribune.com", "blogtalkradio.com", "acquirethisname.com", "360.cn",
	}
	path := "./test_data_pipe.csv"
	options := []Option{
		WithDelimiter('|'),
		WithDescendingOrder(),
	}
	importer := NewCustomerImporterCSV(path, options...)
	data, err := importer.ImportDomainData()
	if err != nil {
		t.Error(err)
	}
	require.NotNil(t, data)

	for i, v := range data {
		if v.Domain != sortedDomains[i] {
			t.Errorf("data not sorted properly. mismatch:\nhave: %v\nwant: %v", v.Domain, sortedDomains[i])
		}
	}
}

func TestImportDataSortDifferentOrder(t *testing.T) {
	sortedDomains := []string{
		"360.cn", "acquirethisname.com", "blogtalkradio.com",
		"chicagotribune.com", "cnet.com", "cyberchimps.com",
		"github.io", "hubpages.com", "rediff.com", "statcounter.com",
	}
	// Email column is in the last position
	path := "./test_data_different_order.csv"
	importer := NewCustomerImporterCSV(path)
	data, err := importer.ImportDomainData()
	if err != nil {
		t.Error(err)
	}
	require.NotNil(t, data)
	for i, v := range data {
		if v.Domain != sortedDomains[i] {
			t.Errorf("data not sorted properly. mismatch:\nhave: %v\nwant: %v", v.Domain, sortedDomains[i])
		}
	}
}

func BenchmarkImportDomainData(b *testing.B) {
	b.StopTimer()
	path := "./benchmark10k.csv"
	importer := NewCustomerImporterCSV(path)

	b.StartTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := importer.ImportDomainData(); err != nil {
			b.Error(err)
		}
	}
}
