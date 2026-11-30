package auth

type PCSignVersion int

const (
	V1 PCSignVersion = iota
	V2
)

type PCSignType struct {
	Av  string
	BSN string
	GID uint32
	HSN string
	MAC *string
	MID string
	MSN string
	SV  PCSignVersion
	TS  string
}
