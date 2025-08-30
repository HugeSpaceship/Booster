package main

import (
	"encoding/hex"
	"fmt"
	"io"
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/HugeSpaceship/Booster/patchwork_fetching"
	"github.com/HugeSpaceship/Booster/sprx_patcher"
)

type Ps3Local struct {
	Window      fyne.Window
	Container   *fyne.Container
	elfFilePath *widget.Entry
	filePicker  *widget.Button
	patch       *widget.Button

	tempFile *os.File
}

func (p *Ps3Local) PickFile() {
	fOpen := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {

		if err != nil {
			dialog.ShowError(err, p.Window)
			return
		}
		if reader == nil {
			fmt.Println("No file selected")
			return
		}
		if p.tempFile != nil {
			p.tempFile.Close()
			os.Remove(p.tempFile.Name())
		}
		p.elfFilePath.SetText(reader.URI().String())
		fmt.Println(reader.URI())

		tempInFile, err := os.CreateTemp(os.TempDir(), "sprx_patcher_")
		if err != nil {
			dialog.ShowError(err, p.Window)
			return
		}
		io.Copy(tempInFile, reader)
		p.tempFile = tempInFile
		_, _ = tempInFile.Seek(0, io.SeekStart)

	}, p.Window)
	fOpen.SetFilter(storage.NewExtensionFileFilter([]string{".elf"}))
	fOpen.Show()
}

func (p *Ps3Local) Patch() {
	dialog.ShowFileSave(func(writer fyne.URIWriteCloser, err error) {
		if err != nil {
			dialog.ShowError(err, p.Window)
			return
		}
		if writer == nil {
			fmt.Println("No file selected")
			return
		}
		defer writer.Close()

		defer p.tempFile.Close()
		defer os.Remove(p.tempFile.Name())

		elfFile, err := sprx_patcher.NewElfFile(p.tempFile)
		if err != nil {
			dialog.ShowError(err, p.Window)
			return
		}

		tempOutFile, err := os.CreateTemp(os.TempDir(), "sprx_patcher_")

		elfFile.SPRXPath = "/dev_hdd0/plugins/patchwork.sprx"

		ppuHash, err := elfFile.Write(tempOutFile)
		if err != nil {
			dialog.ShowError(err, p.Window)
			return
		}

		tempOutFile.Seek(0, io.SeekStart)
		io.Copy(writer, tempOutFile)

		tempOutFile.Close()
		dialog.ShowInformation("Success", "File patched successfully\nPPU Hash: "+hex.EncodeToString(ppuHash), p.Window)
	}, p.Window)
}

func DownloadPatchwork(window fyne.Window) func() {
	return func() {
		fileSave := dialog.NewFileSave(func(writer fyne.URIWriteCloser, err error) {
			if err != nil {
				dialog.ShowError(err, window)
				return
			}
			if writer == nil {
				dialog.ShowInformation("Error", "No file selected", window)
				return
			}
			err = patchwork_fetching.DownloadPatchwork(writer)
			if err != nil {
				dialog.ShowError(err, window)
				return
			}
			dialog.ShowInformation("Success", "Patchwork downloaded successfully", window)
		}, window)
		fileSave.SetFilter(storage.NewExtensionFileFilter([]string{".sprx"}))
		fileSave.SetFileName("patchwork.sprx")
		fileSave.Show()
	}
}

func NewPs3Local(w fyne.Window) *Ps3Local {
	ps3Local := &Ps3Local{Window: w}
	ps3Local.elfFilePath = widget.NewEntry()
	ps3Local.filePicker = widget.NewButtonWithIcon("Open File", theme.DocumentIcon(), ps3Local.PickFile)
	ps3Local.patch = widget.NewButton("Patch", ps3Local.Patch)

	ps3Local.Container = container.NewVBox(
		widget.NewLabel("File To Patch:"),
		ps3Local.elfFilePath,
		ps3Local.filePicker,
		widget.NewSeparator(),
		ps3Local.patch,
		widget.NewSeparator(),
		widget.NewButton("Download Patchwork", DownloadPatchwork(w)),
	)
	return ps3Local
}
