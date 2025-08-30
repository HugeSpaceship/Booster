package sprx_patcher

import (
	"crypto/sha1"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

type ElfFile struct {
	Header         *ElfHeader
	ProgramHeaders []ElfProgramHeader
	SectionHeaders []ElfSectionHeader

	SPRXPath string

	entrypointOffset       uint32
	entrypointAddress      uint32
	entrypointInstructions []uint32
}

func NewElfFile(reader io.ReadSeeker) (*ElfFile, error) {
	out := new(ElfFile)

	header, err := ReadElfHeader(reader)
	if err != nil {
		return nil, err
	}
	out.Header = header

	reader.Seek(int64(header.ProgramHeaderOffset), io.SeekStart)
	out.ProgramHeaders = make([]ElfProgramHeader, header.ProgramHeaderCount)
	for i := 0; i < int(header.ProgramHeaderCount); i++ {
		out.ProgramHeaders[i] = ReadProgramHeader(reader)
	}

	reader.Seek(int64(header.SectionHeaderOffset), io.SeekStart)
	out.SectionHeaders = make([]ElfSectionHeader, header.SectionHeaderCount)
	for i := 0; i < int(header.SectionHeaderCount); i++ {
		out.SectionHeaders[i] = ReadSectionHeader(reader)
	}

	// Read the sections
	for i, _ := range out.SectionHeaders {
		reader.Seek(int64(out.SectionHeaders[i].PhysicalAddress), io.SeekStart)

		buf := make([]byte, int(out.SectionHeaders[i].FileSize))
		actualCount, err := reader.Read(buf)
		out.SectionHeaders[i].Data = buf[:actualCount]
		if err != nil {
			return nil, err
		}
	}

	// Find the entrypoint instruction
	tocOffset := out.VirtualAddressToOffset(header.Entry)
	reader.Seek(int64(tocOffset), io.SeekStart)
	fmt.Println("TOC entry offset:", tocOffset)

	binary.Read(reader, binary.BigEndian, &out.entrypointAddress)
	fmt.Printf("Entrypoint: 0x%x\n", out.entrypointAddress)

	out.entrypointOffset = out.VirtualAddressToOffset(uint64(out.entrypointAddress))
	fmt.Printf("Entrypoint offset: 0x%x\n", out.entrypointOffset)

	reader.Seek(int64(out.entrypointOffset), io.SeekStart)
	out.entrypointInstructions = make([]uint32, 4)
	for i := 0; i < 4; i++ {
		binary.Read(reader, binary.BigEndian, &out.entrypointInstructions[i])
	}

	fmt.Printf("Entrypoint instructions: %v\n", out.entrypointInstructions)

	reader.Seek(0, io.SeekEnd)
	return out, nil
}

func (e *ElfFile) VirtualAddressToOffset(virtualAddress uint64) uint32 {
	var section ElfSectionHeader
	for _, s := range e.SectionHeaders {
		if s.VirtualAddress <= virtualAddress && virtualAddress < s.VirtualAddress+s.FileSize {
			section = s
			break
		}
	}
	offset := virtualAddress - section.VirtualAddress
	return uint32(section.PhysicalAddress + offset)
}

func (e *ElfFile) Write(writer io.ReadWriteSeeker) ([]byte, error) {
	err := e.Header.Write(writer)
	if err != nil {
		return nil, err
	}

	// We're going to relocate the program headers to the end of the file
	programHeadersOffset := e.Header.ProgramHeaderOffset
	programHeadersSize := e.Header.ProgramHeaderCount * 0x38
	programHeadersEnd := programHeadersOffset + uint64(programHeadersSize)

	currentOffset, _ := writer.Seek(0, io.SeekCurrent)
	zeroes := make([]byte, programHeadersEnd-uint64(currentOffset))
	_, err = writer.Write(zeroes)

	// Write the sections
	for _, section := range e.SectionHeaders {
		WriteSection(section, writer)
	}

	// Seek to end
	writer.Seek(0, io.SeekEnd)
	SeekToAlignment(writer, 0x1000)

	customSelectionOffset, _ := writer.Seek(0, io.SeekCurrent)

	//highestVa := slices.MaxFunc(e.SectionHeaders, func(a, b ElfSectionHeader) int {
	//	return cmp.Compare(a.VirtualAddress+a.FileSize, b.VirtualAddress+b.FileSize)
	//})

	// Original repo says this is a massive hack, so that's fun
	customSectionVa := uint64(0x13370000)

	fmt.Printf("Custom section VA: 0x%x, file offset: 0x%x\n", customSectionVa, customSelectionOffset)

	shellCode, newEntrypoint := BuildShellcode(
		e.SPRXPath,
		e.entrypointInstructions,
		e.entrypointAddress,
		uint32(int32(customSectionVa)),
	)

	writer.Write(shellCode)

	SeekToAlignment(writer, 0x1000)

	customSection := ElfSectionHeader{
		NameOffset:      0,
		Type:            SectionTypeProgbits,
		Flags:           SectionFlagAlloc | SectionFlagExecInstr,
		VirtualAddress:  customSectionVa,
		PhysicalAddress: uint64(customSelectionOffset),
		FileSize:        uint64(len(shellCode)),
		Link:            0,
		Info:            0,
		Alignment:       1,
		EntrySize:       0,
	}

	e.SectionHeaders = append(e.SectionHeaders, customSection)

	customProgramHeader := ElfProgramHeader{
		Type:            Load,
		Flags:           R | X,
		Offset:          uint64(customSelectionOffset),
		VirtualAddress:  customSection.VirtualAddress,
		PhysicalAddress: customSection.PhysicalAddress,
		FileSize:        customSection.FileSize,
		MemorySize:      customSection.FileSize,
		Alignment:       0x1000,
	}

	e.ProgramHeaders = append(e.ProgramHeaders, customProgramHeader)

	// Write the section headers
	sectionHeaderOffset, _ := writer.Seek(0, io.SeekCurrent)
	for _, section := range e.SectionHeaders {
		section.Write(writer)
	}
	e.Header.SectionHeaderOffset = uint64(sectionHeaderOffset)
	e.Header.SectionHeaderCount = uint16(len(e.SectionHeaders))

	// Finally, write the program headers
	programHeaderOffset, _ := writer.Seek(0, io.SeekCurrent)
	for _, header := range e.ProgramHeaders {
		header.Write(writer)
	}
	e.Header.ProgramHeaderOffset = uint64(programHeaderOffset)
	e.Header.ProgramHeaderCount = uint16(len(e.ProgramHeaders))

	// Update the new entrypoint
	writer.Seek(int64(e.entrypointOffset), io.SeekStart)
	for _, ins := range newEntrypoint {
		binary.Write(writer, binary.BigEndian, ins)
	}

	// Update the header with the program header offset
	writer.Seek(0, io.SeekStart)
	err = e.Header.Write(writer)
	if err != nil {
		return nil, err
	}

	sha1Hash := sha1.New()

	for _, header := range e.ProgramHeaders {

		binary.Write(sha1Hash, binary.BigEndian, header.Type)
		binary.Write(sha1Hash, binary.BigEndian, header.Flags)

		if header.Type == Load && header.MemorySize != 0 {
			binary.Write(sha1Hash, binary.BigEndian, header.VirtualAddress)
			binary.Write(sha1Hash, binary.BigEndian, header.MemorySize)

			data := make([]byte, int(header.FileSize))
			writer.Seek(int64(header.Offset), io.SeekStart)
			io.ReadFull(writer, data)
			sha1Hash.Write(data)
		}
	}

	writer.Seek(0, io.SeekEnd)

	return sha1Hash.Sum([]byte{}), nil
}

func Align(value, alignment uint64) uint64 {
	return (value + alignment - 1) & ^(alignment - 1)
}

func SeekToAlignment(writer io.WriteSeeker, alignment uint64) {
	var currentOffset uint64
	off, _ := writer.Seek(0, io.SeekCurrent)
	currentOffset = uint64(off)
	alignedOffset := Align(currentOffset, alignment)

	if alignedOffset > currentOffset {
		zeroes := make([]byte, alignedOffset-currentOffset)
		_, _ = writer.Write(zeroes)
	} else if alignedOffset < currentOffset {
		_, _ = writer.Seek(int64(alignedOffset), io.SeekStart)
	}
}

func WriteSection(sectionHeader ElfSectionHeader, writer io.WriteSeeker) error {
	_, err := writer.Seek(int64(sectionHeader.PhysicalAddress), io.SeekStart)
	if err != nil {
		return err
	}

	// Write the section data
	if sectionHeader.Data == nil {
		return errors.New("section data is null")
	}
	_, err = writer.Write(sectionHeader.Data)
	return err
}
