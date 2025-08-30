package sprx_patcher

import (
	"encoding/hex"
	"os"
	"testing"
)

func TestNewElfFile(t *testing.T) {
	input, _ := os.Open("EBOOT.elf")
	output, _ := os.OpenFile("EBOOT_patched.elf", os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0666)

	elf, err := NewElfFile(input)
	if err != nil {
		t.Error(err)
	}
	elf.SPRXPath = "/dev_hdd0/tmp/test.sprx"
	hash, err := elf.Write(output)
	if err != nil {
		t.Error(err)
	}
	hashString := hex.EncodeToString(hash)
	t.Log("PPU Hash: ", hashString)
	if hashString != "9993f3018be9fcc24b3623ba4534994359fca609" {
		t.Error("Invalid PPU hash")
	}
}
