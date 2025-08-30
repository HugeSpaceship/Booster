package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func Ps3TypeChange(local *fyne.Container, ftp *fyne.Container) func(string) {
	return func(tab string) {
		if tab == "Local (S)ELF" {
			local.Show()
			ftp.Hide()
		} else {
			local.Hide()
			ftp.Show()
		}
	}
}

func main() {
	a := app.NewWithID("io.hugespaceship.booster")
	w := a.NewWindow("Booster")

	ps3Local := NewPs3Local(w)
	ps3FTP := NewPs3FTP()

	ps3Local.Container.Hide()

	radioGroup := widget.NewRadioGroup([]string{"FTP", "Local (S)ELF"}, Ps3TypeChange(ps3Local.Container, ps3FTP.Container))
	radioGroup.SetSelected("FTP")
	radioGroup.Horizontal = true

	ps3Tab := container.NewVBox(
		widget.NewLabel("Patch PS3 LBP!"),
		container.NewHBox(radioGroup),
		ps3Local.Container,
		ps3FTP.Container,
	)

	tabs := container.NewAppTabs(
		container.NewTabItem("PS3", ps3Tab),
		container.NewTabItem("PSVita", widget.NewLabel("Coming Soon!")),
		container.NewTabItem("PSP", widget.NewLabel("Hello!")),
	)
	tabs.SetTabLocation(container.TabLocationLeading)

	w.SetContent(tabs)
	w.ShowAndRun()
}
