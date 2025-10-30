package main

import (
	"flag"
	"importer/exporter"
	"importer/importer"
	"io"
	"log"
	"log/slog"
	"os"
	"time"
)

type Options struct {
	path           string
	outFile        string
	verbose        bool
	csvSeparator   string
	sortDescending bool
}

func readOptions() *Options {
	opts := &Options{}
	flag.StringVar(&opts.path, "path", "customers.csv", "Name of the input file.")
	flag.StringVar(&opts.outFile, "outFile", "", "Name of the output file. If empty stdout is used.")
	flag.BoolVar(&opts.verbose, "verbose", false, "Verbose output.")
	flag.StringVar(&opts.csvSeparator, "csvSeparator", ",", "Fields separator. Example: \";\", \",\", \"|\".")
	flag.BoolVar(&opts.sortDescending, "sortDescending", false, "Sort descending.")
	flag.Parse()
	return opts
}

func main() {

	opts := readOptions()

	if opts.verbose {
		slog.SetLogLoggerLevel(slog.LevelDebug)
	}
	if opts.path == "" {
		log.Fatal("path to the input file is required")
	}
	slog.Info("Starting the domain counter")
	slog.Debug("Input parameters", "path", opts.path, "outFile", opts.outFile, "verbose", opts.verbose)

	options := []importer.Option{
		importer.WithDelimiter([]rune(opts.csvSeparator)[0]),
	}

	if opts.sortDescending {
		options = append(options, importer.WithDescendingOrder())
	}

	importer := importer.NewCustomerImporterCSV(opts.path, options...)

	start := time.Now()
	importedData, err := importer.ImportDomainData()
	if err != nil {
		slog.Error("failed to import domain data", "error", err)
		os.Exit(1)
	}
	elapsed := time.Since(start)
	slog.Debug("Importing domain data took", "elapsed", elapsed)

	var fw io.Writer
	if opts.outFile != "" {
		outFile, err := os.Create(opts.outFile)
		if err != nil {
			slog.Error("error create output file. Export to stdout", "error", err)
			fw = os.Stdout
		} else {
			defer outFile.Close()
			fw = outFile
		}
	} else {
		fw = os.Stdout
	}

	exportOptions := []exporter.Option{
		exporter.WithDelimiter([]rune(opts.csvSeparator)[0]),
	}

	exporter := exporter.NewCustomerExporterCSV(fw, exportOptions...)

	start = time.Now()
	if err = exporter.ExportData(importedData); err != nil {
		slog.Error("failed to export domain data", "error", err)
		os.Exit(1)
	}
	elapsed = time.Since(start)
	slog.Debug("Exporting domain data took", "elapsed", elapsed)
}
