package sprx_patcher

import (
	_ "embed"
	"encoding/binary"
)

//go:embed prx_loader.bin
var prxLoader []byte

func BuildJump(address uint32) []uint32 {
	upper := uint16(address >> 16)
	lower := uint16(address & 0xFFFF)
	return []uint32{
		0x3D600000 | uint32(upper), // lis r11, upper
		0x616B0000 | uint32(lower), // ori r11, r11, lower
		0x7D6903A6,                 // mtctr r11
		0x4E800420,                 // bctr
	}
}

func BuildShellcode(
	sprxPath string,
	entrypointInstructions []uint32,
	entrypointAddress uint32,
	payloadAddress uint32,
) (Payload []byte, NewEntrypoint []uint32) {
	sprxPathBytes := []byte(sprxPath)
	payloadSize := len(prxLoader) + len(entrypointInstructions)*4
	newBuffer := make([]byte, payloadSize+len(sprxPathBytes)+1)
	copy(newBuffer, prxLoader)
	copy(newBuffer[payloadSize:], sprxPathBytes)
	newBuffer[len(newBuffer)-1] = 0

	sprxPathAddress := payloadAddress + uint32(payloadSize)
	sprxPathAddressUpper := uint16(sprxPathAddress >> 16)
	sprxPathAddressLower := uint16(sprxPathAddress & 0xFFFF)

	// Write the entrypoint instructions
	idx := 0

	entrypointInstructionOffset := len(prxLoader) - (len(entrypointInstructions) * 4)
	for i, ins := range entrypointInstructions {
		idx = entrypointInstructionOffset + (i * 4)

		binary.BigEndian.PutUint32(newBuffer[idx:idx+4], ins)
	}

	idx += 4

	// Write our jump
	jump := BuildJump(entrypointAddress + uint32(len(entrypointInstructions)*4))
	for _, u := range jump {
		binary.BigEndian.PutUint32(newBuffer[idx:idx+4], u)
		idx += 4
	}

	pos := 130
	binary.BigEndian.PutUint16(newBuffer[pos:pos+4], sprxPathAddressUpper)
	binary.BigEndian.PutUint16(newBuffer[pos+4:pos+8], sprxPathAddressLower)

	return newBuffer, BuildJump(payloadAddress)
}
