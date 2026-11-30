package auth

/*
#include <intrin.h>

typedef struct {
	unsigned int eax, ebx, ecx, edx;
} go_cpuid_result;

static go_cpuid_result go_cpuid(unsigned int leaf) {
	go_cpuid_result result;
	int registers[4];
	__cpuid(registers, (int)leaf);
	result.eax = (unsigned int)registers[0];
	result.ebx = (unsigned int)registers[1];
	result.ecx = (unsigned int)registers[2];
	result.edx = (unsigned int)registers[3];
	return result;
}
*/
import "C"

func cpuid(leaf uint32) CpuidResult {
	result := C.go_cpuid(C.uint(leaf))
	return CpuidResult{
		eax: uint32(result.eax),
		ebx: uint32(result.ebx),
		ecx: uint32(result.ecx),
		edx: uint32(result.edx),
	}
}
