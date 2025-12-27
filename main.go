package main

import (
	"fmt"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"
)

func main() {
	a := app.NewWithID("com.audio-converter.fyne")

	w := a.NewWindow("Audio .flac -> .mp3 ")
	w.Resize(fyne.NewSize(400, 300))

	pathLabel := widget.NewLabel("No FLAC file selected")
	statusLabel := widget.NewLabel("")
	convertButton := widget.NewButton("Convert", nil)
	convertButton.Disable()

	selectButton := widget.NewButton("Select FLAC File", func() {
		fd := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err != nil {
				dialog.ShowError(err, w)
				return
			}
			if reader == nil {
				pathLabel.SetText("Selection cancelled")
				convertButton.Disable()
				return
			}
			defer reader.Close()

			selectedPath := reader.URI().Path()

			if filepath.Ext(selectedPath) != ".flac" {
				dialog.ShowInformation("Invalid File", "Please select a .flac file", w)
				return
			}

			pathLabel.SetText("Selected: " + selectedPath)
			statusLabel.SetText("")
			convertButton.Enable()

			convertButton.OnTapped = func() {
				statusLabel.SetText("Converting...")

				outputPath, err := ConvertFLACtoMP3(selectedPath, "320k")

				if err != nil {
					statusLabel.SetText("Error: " + err.Error())
					dialog.ShowError(err, w)
					return
				}

				statusLabel.SetText(fmt.Sprintf("Success! Saved as %s", outputPath))
				dialog.ShowInformation("Conversion Complete", "File converted successfully!", w)
			}
		}, w)

		fd.SetFilter(storage.NewExtensionFileFilter([]string{".flac"}))
		fd.SetTitleText("Choose a FLAC file")
		fd.Resize(fyne.NewSize(800, 600))
		fd.Show()
	})

	content := container.NewVBox(
		widget.NewLabel("FLAC to Mp3 Format Converter."),
		widget.NewSeparator(),
		selectButton,
		pathLabel,
		convertButton,
		statusLabel,
		container.NewScroll(statusLabel),
	)

	w.SetContent(content)
	w.CenterOnScreen()
	w.ShowAndRun()
}
