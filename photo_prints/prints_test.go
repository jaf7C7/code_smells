package prints_test

import (
	"slices"
	"testing"

	prints "photo_prints"
)

func asIs(p prints.Print) prints.Print { return p }

func TestPrintingQueuesThePhotoAtItsSize(t *testing.T) {
	lab := &prints.LabPrinter{}
	if _, err := lab.Print(prints.Print{Photo: "beach.jpg", Size: "7x5"}, prints.Options{}); err != nil {
		t.Fatal(err)
	}
	if got, want := lab.Queue(), []string{"beach.jpg 7x5"}; !slices.Equal(got, want) {
		t.Errorf("Queue = %v, want %v", got, want)
	}
}

func TestReceiptIsPricedBySize(t *testing.T) {
	receipt, err := (&prints.LabPrinter{}).Print(prints.Print{Photo: "dog.jpg", Size: "10x8"}, prints.Options{})
	if err != nil || receipt != (prints.Receipt{Photo: "dog.jpg", Pence: 150}) {
		t.Errorf("Print = %+v, %v, want {dog.jpg 150}", receipt, err)
	}
}

func TestOrderTotalIsTheSumOfItsPrints(t *testing.T) {
	order := prints.Order[prints.Print]{Customer: "Priya", Items: []prints.Print{
		{Photo: "beach.jpg", Size: "6x4"},
		{Photo: "beach.jpg", Size: "6x4"},
		{Photo: "dog.jpg", Size: "7x5"},
	}}
	total, err := prints.Submit(&prints.LabPrinter{}, order, asIs)
	if err != nil || total != 70 {
		t.Errorf("Submit = %d, %v, want 70", total, err)
	}
}

func TestOrderWithAnUnknownSizeIsRefused(t *testing.T) {
	order := prints.Order[prints.Print]{Customer: "Priya", Items: []prints.Print{
		{Photo: "beach.jpg", Size: "A3"},
	}}
	if _, err := prints.Submit(&prints.LabPrinter{}, order, asIs); err == nil {
		t.Error("Submit succeeded, want an error")
	}
}

func TestOrderStopsQueueingAtTheFirstBadPrint(t *testing.T) {
	lab := &prints.LabPrinter{}
	order := prints.Order[prints.Print]{Customer: "Priya", Items: []prints.Print{
		{Photo: "beach.jpg", Size: "6x4"},
		{Photo: "dog.jpg", Size: "A3"},
		{Photo: "cat.jpg", Size: "6x4"},
	}}
	if _, err := prints.Submit(lab, order, asIs); err == nil {
		t.Fatal("Submit succeeded, want an error")
	}
	if got, want := lab.Queue(), []string{"beach.jpg 6x4"}; !slices.Equal(got, want) {
		t.Errorf("Queue = %v, want %v", got, want)
	}
}
