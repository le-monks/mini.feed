package flow

import (
	"fmt"
	"os"
)

// Função realiza o processo de extração dos bytes do arquivo XML de entrada
func Extract(fileName string) (*os.File, error) {
	file, err := os.Open(fileName)
	if err != nil {
		return nil, fmt.Errorf("error opening file: %v", err)
	}
	return file, nil
}
