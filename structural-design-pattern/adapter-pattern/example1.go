package main

import "fmt"

type LegacyPrinter interface {
	Print(s string) string
}

type MyLegacyPrinter struct{}

func (lp *MyLegacyPrinter) Print(s string) string {
	newMsg := fmt.Sprintf("Legacy Printer: %s", s)
	fmt.Println(newMsg)
	return newMsg
}

type ModernPrinter interface {
	PrintStored() string
}

// PrinterAdapter Adapter which adapts legacy printer to moder printer
type PrinterAdapter struct {
	legacyPrinter LegacyPrinter
	msg           string
}

func (p *PrinterAdapter) PrintStored() string {
	// Check if legacy printer is null and create a new instance if it is null
	if p.legacyPrinter == nil {
		p.legacyPrinter = &MyLegacyPrinter{}
	}

	return p.legacyPrinter.Print(p.msg)
}
func main() {
	//legacyPrinter := &MyLegacyPrinter{}
	adapter := &PrinterAdapter{
		msg: "Hello World",
	}

	adapter.PrintStored()
}
