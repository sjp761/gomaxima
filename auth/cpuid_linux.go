package auth

/*
#include <cpuid.h>

typedef struct {
	unsigned int eax, ebx, ecx, edx;
} go_cpuid_result;

static go_cpuid_result go_cpuid(unsigned int leaf) {
	go_cpuid_result result;
	__cpuid(leaf, result.eax, result.ebx, result.ecx, result.edx);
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