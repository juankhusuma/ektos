package encoder

import "github.com/juankhusuma/ektos/src/engine/constant"

func (e *encoder) EncodeInt(data int) ([]byte, error) {
	encoded := make([]byte, 4)
	constant.Endianess.PutUint32(encoded, uint32(data))
	return encoded, nil
}

func (e *encoder) DecodeInt(data []byte) (int, error) {
	return int(constant.Endianess.Uint32(data)), nil
}

func (e *encoder) EncodeString(data string) ([]byte, error) {
	length := len(data)
	encoded := make([]byte, 4+length)
	constant.Endianess.PutUint32(encoded, uint32(length))
	copy(encoded[4:], []byte(data))
	return encoded, nil
}

func (e *encoder) DecodeString(data []byte) (string, error) {
	length := constant.Endianess.Uint32(data)
	return string(data[4 : 4+length]), nil
}
