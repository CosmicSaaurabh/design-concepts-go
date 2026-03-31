package main

import "fmt"

type Document interface {
	PrintDocument()
}

type WordDocument struct {
}

func (w WordDocument) PrintDocument() {
	fmt.Println("Printing word document")
}

type ExcelDocument struct {
}

func (e ExcelDocument) PrintDocument() {
	fmt.Println("Printing excel document")
}

type DocumentFactory interface {
	CreateDocument() Document
}

type WordDocumentFactory struct {
}

func (wf WordDocumentFactory) CreateDocument() Document {
	return WordDocument{}
}

type ExcelDocumentFactory struct {
}

func (ef ExcelDocumentFactory) CreateDocument() Document {
	return ExcelDocument{}
}

func main() {
	var docFactory DocumentFactory
	docFactory = WordDocumentFactory{}
	wordOoc := docFactory.CreateDocument()
	wordOoc.PrintDocument()

	docFactory = ExcelDocumentFactory{}
	excelDoc := docFactory.CreateDocument()
	excelDoc.PrintDocument()
}
