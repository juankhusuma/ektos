package diskmanager

import (
	"os"

	"github.com/juankhusuma/ektos/src/engine/constant"
)

func (dm *diskmanager) WritePage(pageID int, data []byte) error {
	seek := int64(pageID * constant.PageSize)
	file, err := os.OpenFile(dm.filePath, os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.Seek(seek, 0)
	if err != nil {
		return err
	}

	_, err = file.Write(data)
	if err != nil {
		return err
	}

	return nil
}

func (dm *diskmanager) ReadPage(pageID int) ([]byte, error) {
	seek := int64(pageID * constant.PageSize)
	file, err := os.OpenFile(dm.filePath, os.O_RDONLY, 0644)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	_, err = file.Seek(seek, 0)
	if err != nil {
		return nil, err
	}

	data := make([]byte, constant.PageSize)
	_, err = file.Read(data)
	if err != nil {
		return nil, err
	}

	return data, nil
}
