package main

import (
	"bytes"
	"fmt"
	"html/template"
	"log"
	"os"
	"os/exec"
	"time"
)

type Item struct {
	Name     string
	Qty      int
	Price    float64
	Subtotal float64
}

type Invoice struct {
	InvoiceNumber string
	Date          string
	CustomerName  string
	Items         []Item
	Total         float64
}

func main() {
	items := []Item{
		{"Produk A", 2, 50000, 100000},
		{"Produk B", 1, 75000, 75000},
	}

	invoice := Invoice{
		InvoiceNumber: "INV-001",
		Date:          time.Now().Format("02 Jan 2006"),
		CustomerName:  "John Doe",
		Items:         items,
		Total:         175000,
	}

	tmpl, err := template.ParseFiles("templates/invoice.html")
	if err != nil {
		log.Fatal(err)
	}

	var htmlBuffer bytes.Buffer
	if err := tmpl.Execute(&htmlBuffer, invoice); err != nil {
		log.Fatal(err)
	}

	htmlFile := "/app/invoice.html"
	if err := os.WriteFile(htmlFile, htmlBuffer.Bytes(), 0644); err != nil {
		log.Fatal(err)
	}

	pdfDir := "/app/output"
	os.MkdirAll(pdfDir, os.ModePerm)
	pdfFile := fmt.Sprintf("%s/invoice_%s.pdf", pdfDir, time.Now().Format("20060102150405"))
	cmd := exec.Command("wkhtmltopdf", htmlFile, pdfFile)
	if err := cmd.Run(); err != nil {
		log.Fatal(err)
	}

	fmt.Println("HTML sementara: ", htmlFile)
	fmt.Println("Output file:", pdfFile)
	log.Println("PDF berhasil dibuat: ", pdfFile)
}
