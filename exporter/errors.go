package exporter

import "errors"

var ErrNoDataToExport = errors.New("no data to export")
var ErrWriteData = errors.New("failed to write data")
