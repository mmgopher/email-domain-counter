// Package importer reads from a CSV file and returns a sorted (data
// structure of your choice) of email domains along with the number of customers
// with e-mail addresses for each domain. This should be able to be ran from the
// CLI and output the sorted domains to the terminal or to a file. Any errors
// should be logged (or handled). Performance matters (this is only ~3k lines,
// but could be 1m lines or run on a small machine).
package importer

import (
	"context"
	"encoding/csv"
	"errors"
	"importer/model"
	"importer/utils"
	"io"
	"net/mail"
	"os"
	"strings"
	"sync"

	"golang.org/x/sync/errgroup"
)

type Option func(*CustomerImporterCSV)

type CustomerImporter interface {
	ImportDomainData() ([]model.DomainData, error)
}

type CustomerImporterCSV struct {
	path            string
	delimiter       rune
	sortAscending   bool
	domains         *utils.SortedMapWithCounter[string, uint64]
	goroutinesLimit int
	sync.RWMutex
}

func NewCustomerImporterCSV(path string, options ...Option) CustomerImporter {
	importer := &CustomerImporterCSV{
		path:            path,
		delimiter:       ',',
		domains:         utils.NewSortedMapWithCounter[string, uint64](),
		goroutinesLimit: 1000,
		sortAscending:   true,
	}

	for _, option := range options {
		option(importer)
	}
	return importer
}

func (ci *CustomerImporterCSV) ImportDomainData() ([]model.DomainData, error) {

	if ci.path == "" {
		return nil, ErrPathRequired
	}
	file, err := os.Open(ci.path)
	if err != nil {
		return nil, errors.Join(ErrOpenFile, err)
	}
	defer file.Close()

	r := csv.NewReader(file)
	r.Comma = ci.delimiter
	record, err := r.Read()
	if err != nil {
		return nil, err
	}

	emailColumn := -1
	for i, column := range record {
		if column == "email" {
			emailColumn = i
			break
		}
	}
	if emailColumn == -1 {
		return nil, ErrEmailColumnNotFound
	}

	group, ctx := errgroup.WithContext(context.Background())
	group.SetLimit(ci.goroutinesLimit)

RecordReader:
	for {
		record, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}

		select {
		case <-ctx.Done():
			// stop triggering next routines
			break RecordReader
		default:
			group.Go(func() error {
				select {
				case <-ctx.Done():
					// stop processing active routines
					return ctx.Err()
				default:
					return ci.processRecord(record, emailColumn)
				}
			})
		}
	}

	if err := group.Wait(); err != nil {
		return nil, errors.Join(ErrProcessRecord, err)
	}

	result := ci.domains.GetAllSorted(ci.sortAscending)
	domainData := make([]model.DomainData, 0, len(result))
	for _, item := range result {
		domainData = append(domainData, model.DomainData{
			Domain:           item.Key,
			CustomerQuantity: item.Value,
		})
	}
	return domainData, nil
}

func (ci *CustomerImporterCSV) processRecord(record []string, emailColumn int) error {
	email := record[emailColumn]
	domain, err := parseEmail(email)
	if err != nil {
		return errors.Join(ErrProcessRecord, err)
	}
	ci.domains.Increment(domain)
	return nil
}

func WithDelimiter(delimiter rune) Option {
	return func(im *CustomerImporterCSV) {
		im.delimiter = delimiter
	}
}

func WithDescendingOrder() Option {
	return func(im *CustomerImporterCSV) {
		im.sortAscending = false
	}
}

func WithCustomNumberOfGoroutines(numberOfGoroutines int) Option {
	return func(im *CustomerImporterCSV) {
		im.goroutinesLimit = numberOfGoroutines
	}
}

// parseEmail parses the email and returns the domain
func parseEmail(email string) (string, error) {
	address, err := mail.ParseAddress(email)
	if err != nil {
		return "", err
	}
	i := strings.LastIndexByte(address.Address, '@')
	return email[i+1:], nil
}
