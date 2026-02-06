package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ledongthuc/pdf"
)

func main() {
	var maxChars int
	flag.IntVar(&maxChars, "max", 10000, "max characters to output")
	flag.Parse()

	if flag.NArg() < 1 {
		fmt.Fprintf(os.Stderr, "usage: %s [-max N] <pdf_path>\n", os.Args[0])
		os.Exit(2)
	}

	pdfPath := flag.Arg(0)
	file, reader, err := pdf.Open(pdfPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "open pdf failed: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	textReader, err := reader.GetPlainText()
	if err != nil {
		fmt.Fprintf(os.Stderr, "extract text failed: %v\n", err)
		os.Exit(1)
	}

	var builder strings.Builder
	if _, err := io.Copy(&builder, textReader); err != nil {
		fmt.Fprintf(os.Stderr, "read text failed: %v\n", err)
		os.Exit(1)
	}

	out := strings.TrimSpace(builder.String())
	if out == "" {
		fmt.Fprintln(os.Stderr, "no text extracted")
		os.Exit(1)
	}

	if maxChars > 0 && len(out) > maxChars {
		out = out[:maxChars]
		out = strings.TrimSpace(out)
	}
	out = strings.TrimSpace(string(bytes.ReplaceAll([]byte(out), []byte("\r"), nil)))
	fmt.Println(out)
}
