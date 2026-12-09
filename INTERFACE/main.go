package main

import "fmt"

type Report interface {
	Render()
}

type PDFReport struct {
	Title string
}

type ExcelReport struct {
	Title string
}

func (p PDFReport) Render() {
	fmt.Println("Rendering PDF: " + p.Title)
}

func (e ExcelReport) Render() {
	fmt.Println("Rendering Excel: " + e.Title)
}

func main() {

	p1 := PDFReport{Title: "How to train your dragon"}
	e1 := PDFReport{Title: "Monthly Stocks Analysis"}

	allReports := []Report{p1, e1}

	for _, report := range allReports {
		report.Render()
	}
}
