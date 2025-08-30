package sprx_patcher

import (
	"encoding/binary"
	"io"
)

type ProgramType uint32

const (
	Null    ProgramType = 0
	Load    ProgramType = 1
	Dynamic ProgramType = 2
	Interp  ProgramType = 3
	Note    ProgramType = 4
	Shlib   ProgramType = 5
	Phdr    ProgramType = 6
	Tls     ProgramType = 7
	Loos    ProgramType = 0x60000000
	Hios    ProgramType = 0x6FFFFFFF
	Loproc  ProgramType = 0x70000000
	Hiproc  ProgramType = 0x7FFFFFFF
)

type ProgramFlags uint32

const (
	X ProgramFlags = 1
	W ProgramFlags = 2
	R ProgramFlags = 4
)

type ElfProgramHeader struct {
	Type            ProgramType
	Flags           ProgramFlags
	Offset          uint64
	VirtualAddress  uint64
	PhysicalAddress uint64
	FileSize        uint64
	MemorySize      uint64
	Alignment       uint64
}

func ReadProgramHeader(reader io.Reader) ElfProgramHeader {
	out := ElfProgramHeader{}

	binary.Read(reader, binary.BigEndian, &out)

	return out
}

func (p *ElfProgramHeader) Write(writer io.Writer) error {
	return binary.Write(writer, binary.BigEndian, p)
}
