package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func sectionView(title, description string, controls, body fyne.CanvasObject) fyne.CanvasObject {
	head := widget.NewLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	desc := widget.NewLabel(description)
	desc.Wrapping = fyne.TextWrapWord

	top := container.NewVBox(head, desc, widget.NewSeparator())
	if controls != nil {
		top.Add(controls)
		top.Add(widget.NewSeparator())
	}
	return container.NewBorder(container.NewPadded(top), nil, nil, nil, body)
}
