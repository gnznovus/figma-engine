package engine

import (
	"figma-engine/storage"
	"fmt"
)

func Run() error {

	files, err := storage.LoadInputFiles()
	if err != nil {
		return err
	}

	for _, file := range files {

		fmt.Println("Processing:", file)

		// TODO
		// 1 parse svg
		// 2 map figma tag
		// 3 render html

		err := storage.MoveToProcessed(file)
		if err != nil {
			return err
		}
	}

	return nil
}
