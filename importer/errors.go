package importer

import "errors"

var ErrOpenFile = errors.New("failed to open file")
var ErrPathRequired = errors.New("path is required")
var ErrEmailColumnNotFound = errors.New("email column not found")
var ErrProcessRecord = errors.New("failed to process record")
