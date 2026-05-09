package diskmanager

type DiskManager interface {
	WritePage(pageID int, data []byte) error
	ReadPage(pageID int) ([]byte, error)
}

type diskmanager struct {
	filePath string
}

func New(filePath string) DiskManager {
	return &diskmanager{
		filePath: filePath,
	}
}
