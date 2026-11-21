package extractpdf

import (
	"encoding/json"
	"fmt"
	"github.com/ledongthuc/pdf"
	"io"
	"os"
)

func RunWorker() bool {
	if len(os.Args) != 2 || os.Args[1] != workerFlag {
		return false
	}
	response := Response{}
	func() {
		defer func() {
			if recover() != nil {
				response = Response{Error: "PDF data is invalid"}
			}
		}()
		var request Request
		if err := json.NewDecoder(io.LimitReader(os.Stdin, 1<<20)).Decode(&request); err != nil {
			response.Error = "The PDF request is invalid"
			return
		}
		response, _ = readPDF(request)
	}()
	_ = json.NewEncoder(os.Stdout).Encode(response)
	return true
}

func readPDF(request Request) (response Response, err error) {
	defer func() {
		if err != nil {
			response.Error = err.Error()
		}
	}()
	file, err := os.Open(request.Path)
	if err != nil {
		return response, fmt.Errorf("The PDF file is unavailable: %w", err)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return response, err
	}
	if !info.Mode().IsRegular() || info.Size() > 100<<20 {
		return response, fmt.Errorf("Select a regular PDF file of at most 100 MiB")
	}
	reader, err := pdf.NewReader(file, info.Size())
	if err != nil {
		return response, fmt.Errorf("PDF data could not be read: %w", err)
	}
	response.Total = reader.NumPage()
	if response.Total > 1000 {
		return response, fmt.Errorf("PDF exceeds the 1,000-page limit")
	}
	end := request.End
	if end == 0 {
		end = response.Total
	}
	if request.Start < 1 || end < request.Start || end > response.Total {
		return response, fmt.Errorf("Select a page range within this PDF")
	}
	size := 0
	for number := request.Start; number <= end; number++ {
		text, err := reader.Page(number).GetPlainText(nil)
		if err != nil {
			return response, err
		}
		size += len(text)
		if size > 2<<20 {
			return response, fmt.Errorf("PDF text exceeds the 2 MiB limit. Select a smaller page range")
		}
		response.Pages = append(response.Pages, Page{Number: number, Text: text})
	}
	return response, nil
}
