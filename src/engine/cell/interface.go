package cell

type Cell interface {
	Marshall(key []byte, value []byte) ([]byte, error)
	Unmarshall(data []byte) (key []byte, value []byte, err error)
}

type cell struct{}

func New() Cell {
	return &cell{}
}
