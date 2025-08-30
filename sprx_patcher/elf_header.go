package sprx_patcher

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
)

type ElfHeader struct {
	Entry                    uint64
	ProgramHeaderOffset      uint64
	SectionHeaderOffset      uint64
	Flags                    uint32
	ProgramHeaderCount       uint16
	SectionHeaderCount       uint16
	SectionHeaderStringIndex uint16
}

var elfMagic = []byte{0x7F, 'E', 'L', 'F'}

func ReadElfHeader(reader io.Reader) (*ElfHeader, error) {
	out := new(ElfHeader)

	magic := make([]byte, 4)
	_, err := reader.Read(magic)
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(magic, elfMagic) {
		return nil, errors.New("invalid ELF magic")
	}

	// 64-bit
	var eiClass byte
	binary.Read(reader, binary.BigEndian, &eiClass)
	if eiClass != 2 {
		return nil, errors.New("invalid ELF class, expected 2")
	}

	// Big endian
	var eiData byte
	binary.Read(reader, binary.BigEndian, &eiData)
	if eiData != 2 {
		return nil, errors.New("invalid ELF data encoding, expected 2")
	}

	// Version 1
	var ver byte
	binary.Read(reader, binary.BigEndian, &ver)
	if ver != 1 {
		return nil, errors.New("invalid ELF version, expected 1")
	}

	// PS3
	var osABI byte
	binary.Read(reader, binary.BigEndian, &osABI)
	if osABI != 0x66 {
		return nil, errors.New("invalid ELF OS ABI, expected 0x66")
	}

	// Not used on PS3
	var ABIVersion byte
	binary.Read(reader, binary.BigEndian, &ABIVersion)
	if ABIVersion != 0 {
		return nil, errors.New("invalid ELF ABI version, expected 0")
	}

	// Padding
	padding := make([]byte, 7)
	reader.Read(padding)
	if !bytes.Equal(padding, []byte{0, 0, 0, 0, 0, 0, 0}) {
		return nil, errors.New("invalid ELF padding")
	}

	// Executable
	var elfType uint16
	binary.Read(reader, binary.BigEndian, &elfType)
	if elfType != 2 {
		return nil, errors.New("invalid ELF type, expected 2")
	}

	var machine uint16
	binary.Read(reader, binary.BigEndian, &machine)
	if machine != 0x15 {
		return nil, errors.New("invalid ELF machine, expected 0x15")
	}

	var version uint32
	binary.Read(reader, binary.BigEndian, &version)
	if version != 1 {
		return nil, errors.New("invalid ELF version, expected 1")
	}

	binary.Read(reader, binary.BigEndian, &out.Entry)
	binary.Read(reader, binary.BigEndian, &out.ProgramHeaderOffset)
	binary.Read(reader, binary.BigEndian, &out.SectionHeaderOffset)
	binary.Read(reader, binary.BigEndian, &out.Flags)

	var size uint16
	binary.Read(reader, binary.BigEndian, &size)
	if size != 0x40 {
		return nil, errors.New("invalid ELF header size, expected 0x40")
	}

	var phEntrySize uint16
	binary.Read(reader, binary.BigEndian, &phEntrySize)
	if phEntrySize != 0x38 {
		return nil, errors.New("invalid ELF program header entry size, expected 0x38")
	}

	binary.Read(reader, binary.BigEndian, &out.ProgramHeaderCount)
	var shEntrySize uint16
	binary.Read(reader, binary.BigEndian, &shEntrySize)
	if shEntrySize != 0x40 {
		return nil, errors.New("invalid ELF section header entry size, expected 0x40")
	}
	binary.Read(reader, binary.BigEndian, &out.SectionHeaderCount)

	binary.Read(reader, binary.BigEndian, &out.SectionHeaderStringIndex)

	return out, nil
}

func (e *ElfHeader) Write(writer io.Writer) error {
	buf := new(bytes.Buffer)

	buf.Write(elfMagic)
	buf.WriteByte(2)
	buf.WriteByte(2)
	buf.WriteByte(1)
	buf.WriteByte(0x66)
	buf.WriteByte(0)
	buf.Write(make([]byte, 7))
	binary.Write(buf, binary.BigEndian, uint16(2))
	binary.Write(buf, binary.BigEndian, uint16(0x15))
	binary.Write(buf, binary.BigEndian, uint32(1))
	binary.Write(buf, binary.BigEndian, e.Entry)
	binary.Write(buf, binary.BigEndian, e.ProgramHeaderOffset)
	binary.Write(buf, binary.BigEndian, e.SectionHeaderOffset)
	binary.Write(buf, binary.BigEndian, e.Flags)
	binary.Write(buf, binary.BigEndian, uint16(0x40))
	binary.Write(buf, binary.BigEndian, uint16(0x38))
	binary.Write(buf, binary.BigEndian, e.ProgramHeaderCount)
	binary.Write(buf, binary.BigEndian, uint16(0x40))
	binary.Write(buf, binary.BigEndian, e.SectionHeaderCount)
	binary.Write(buf, binary.BigEndian, e.SectionHeaderStringIndex)

	_, err := writer.Write(buf.Bytes())
	return err
}
