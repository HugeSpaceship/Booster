package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

type Ps3FTP struct {
	Container  *fyne.Container
	ipAddress  *widget.Entry
	autoDetect *widget.Button
	titleID    *widget.Select
	serverURL  *widget.Entry
	joinKey    *widget.Entry
	patch      *widget.Button
}

func (p *Ps3FTP) AutoDetect() {
}
func (p *Ps3FTP) TitleIDValidate(titleID string) {
}
func (p *Ps3FTP) Patch() {
}

func NewPs3FTP() *Ps3FTP {
	ps3FTP := &Ps3FTP{}
	ipAddr := widget.NewEntry()
	ipAddr.SetPlaceHolder("192.168.1.1")
	autoDetect := widget.NewButton("Auto-Detect", ps3FTP.AutoDetect)
	titleID := widget.NewSelectEntry([]string{"Run AutoDetect To Find Games"})
	serverURL := widget.NewEntry()
	joinKey := widget.NewEntry()
	patch := widget.NewButton("Patch", ps3FTP.Patch)

	ps3FTP.Container = container.NewVBox(
		widget.NewLabel("PS3 IP Address:"),
		ipAddr,
		autoDetect,
		widget.NewLabel("TitleID (e.g. BCES00141):"),
		titleID,
		widget.NewSeparator(),
		widget.NewLabel("Custom Server URL (e.g. http://hugespaceship.io/api/LBP_XML):"),
		serverURL,
		widget.NewLabel("Join Key/Lobby Password:"),
		joinKey,
		patch,
	)
	return ps3FTP
}
