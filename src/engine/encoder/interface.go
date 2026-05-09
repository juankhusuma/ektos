package encoder

type Encoder interface {
	EncodeInt(data int) ([]byte, error)
	DecodeInt(data []byte) (int, error)
	EncodeString(data string) ([]byte, error)
	DecodeString(data []byte) (string, error)
}

type encoder struct{}

func New() Encoder {
	return &encoder{}
}
