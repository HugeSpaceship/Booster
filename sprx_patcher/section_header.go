package sprx_patcher

import (
	"encoding/binary"
	"io"
)

type SectionType uint32

const (
	SectionTypeNull         SectionType = 0
	SectionTypeProgbits     SectionType = 1
	SectionTypeSymtab       SectionType = 2
	SectionTypeStrtab       SectionType = 3
	SectionTypeRela         SectionType = 4
	SectionTypeHash         SectionType = 5
	SectionTypeDynamic      SectionType = 6
	SectionTypeNote         SectionType = 7
	SectionTypeNobits       SectionType = 8
	SectionTypeRel          SectionType = 9
	SectionTypeShlib        SectionType = 10
	SectionTypeDynsym       SectionType = 11
	SectionTypeInitArray    SectionType = 14
	SectionTypeFiniArray    SectionType = 15
	SectionTypePreinitArray SectionType = 16
	SectionTypeGroup        SectionType = 17
	SectionTypeSymtabShndx  SectionType = 18
	SectionTypeLoos         SectionType = 0x60000000
)

type SectionFlag uint64

const (
	SectionFlagWrite           SectionFlag = 1
	SectionFlagAlloc           SectionFlag = 2
	SectionFlagExecInstr       SectionFlag = 4
	SectionFlagMerge           SectionFlag = 16
	SectionFlagStrings         SectionFlag = 32
	SectionFlagInfoLink        SectionFlag = 64
	SectionFlagLinkOrder       SectionFlag = 128
	SectionFlagOsNonConforming SectionFlag = 256
	SectionFlagGroup           SectionFlag = 512
	SectionFlagTls             SectionFlag = 1024
	SectionFlagMaskOs          SectionFlag = 0x0FF00000
	SectionFlagMaskProc        SectionFlag = 0xF0000000
	SectionFlagOrdered         SectionFlag = 0x40000000
	SectionFlagExclude         SectionFlag = 0x80000000
)

type ElfSectionHeader struct {
	NameOffset      uint32
	Type            SectionType
	Flags           SectionFlag
	VirtualAddress  uint64
	PhysicalAddress uint64
	FileSize        uint64
	Link            uint32
	Info            uint32
	Alignment       uint64
	EntrySize       uint64

	Data []byte
}

func ReadSectionHeader(reader io.Reader) ElfSectionHeader {
	out := ElfSectionHeader{}
	binary.Read(reader, binary.BigEndian, &out.NameOffset)
	binary.Read(reader, binary.BigEndian, &out.Type)
	binary.Read(reader, binary.BigEndian, &out.Flags)
	binary.Read(reader, binary.BigEndian, &out.VirtualAddress)
	binary.Read(reader, binary.BigEndian, &out.PhysicalAddress)
	binary.Read(reader, binary.BigEndian, &out.FileSize)
	binary.Read(reader, binary.BigEndian, &out.Link)
	binary.Read(reader, binary.BigEndian, &out.Info)
	binary.Read(reader, binary.BigEndian, &out.Alignment)
	binary.Read(reader, binary.BigEndian, &out.EntrySize)

	return out
}

func (s *ElfSectionHeader) Write(writer io.Writer) error {
	err := binary.Write(writer, binary.BigEndian, &s.NameOffset)
	if err != nil {
		return err
	}
	err = binary.Write(writer, binary.BigEndian, &s.Type)
	if err != nil {
		return err
	}
	err = binary.Write(writer, binary.BigEndian, &s.Flags)
	if err != nil {
		return err
	}
	err = binary.Write(writer, binary.BigEndian, &s.VirtualAddress)
	if err != nil {
		return err
	}
	err = binary.Write(writer, binary.BigEndian, &s.PhysicalAddress)
	if err != nil {
		return err
	}
	err = binary.Write(writer, binary.BigEndian, &s.FileSize)
	if err != nil {
		return err
	}
	err = binary.Write(writer, binary.BigEndian, &s.Link)
	if err != nil {
		return err
	}
	err = binary.Write(writer, binary.BigEndian, &s.Info)
	if err != nil {
		return err
	}
	err = binary.Write(writer, binary.BigEndian, &s.Alignment)
	if err != nil {
		return err
	}
	err = binary.Write(writer, binary.BigEndian, &s.EntrySize)
	if err != nil {
		return err
	}
	return nil
}
