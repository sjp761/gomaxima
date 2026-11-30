package auth

import (
	"bytes"
	"encoding/binary"
	"unicode/utf8"
)

type CpuidResult struct {
	eax uint32
	ebx uint32
	ecx uint32
	edx uint32
}

type CPUDetails struct {
	Flags        CpuidResult
	Manufacturer string
	BrandName    string
}

type HardwareInfo struct {
	Version           uint32
	BoardManufacturer string
	BoardSN           string
	BIOSManufacturer  string
	BIOSSN            string
	OSInstallDate     string
	OSSN              string
	DiskSN            string
	VolumeSN          string
	GPUPNPID          *string
	MAC               *string
	CPUDetails        CPUDetails
	Hostname          string
}

func getCPUDetails() CPUDetails {
	manufacturerRegisters := cpuid(0)
	manufacturerBytes := registersToBytes(manufacturerRegisters.ebx, manufacturerRegisters.edx, manufacturerRegisters.ecx)
	manufacturer := "Unknown"
	if utf8.Valid(manufacturerBytes) {
		manufacturer = string(manufacturerBytes)
	}

	brandBytes := make([]byte, 0, 47)
	for _, leaf := range []uint32{0x80000002, 0x80000003, 0x80000004} {
		part := cpuid(leaf)
		brandBytes = appendRegisters(brandBytes, part.eax, part.ebx, part.ecx, part.edx)
		if end := bytes.IndexByte(brandBytes, 0); end >= 0 {
			brandBytes = brandBytes[:end]
			break
		}
	}

	brandBytes = append(brandBytes, make([]byte, max(0, 47-len(brandBytes)))...)
	brandBytes = brandBytes[:47]
	brandName := "Unknown"
	if utf8.Valid(brandBytes) {
		brandName = string(brandBytes)
	}

	return CPUDetails{
		Flags:        cpuid(1),
		Manufacturer: manufacturer,
		BrandName:    brandName,
	}
}

func registersToBytes(registers ...uint32) []byte {
	result := make([]byte, 0, len(registers)*4)
	return appendRegisters(result, registers...)
}

func appendRegisters(result []byte, registers ...uint32) []byte {
	for _, register := range registers {
		result = binary.LittleEndian.AppendUint32(result, register)
	}
	return result
}
