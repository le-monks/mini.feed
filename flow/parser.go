package flow

import (
	"encoding/xml"
	"errors"
	"io"
)

// Métodos responsáveis pelo parser
type StreamReader interface {
	Next() bool
	Get() (*BaseProduct, error)
	Close() error
}

// Struct responsável pelo processo de streaming
type xmlStreamReader struct {
	decoder     *xml.Decoder
	closer      io.Closer
	currentItem *BaseProduct
}

// Criação do Perser e retorno de um "objeto" que implementa a interface StreamReader
func NewParser(reader io.ReadCloser) StreamReader {
	return &xmlStreamReader{
		decoder: xml.NewDecoder(reader),
		closer:  reader,
	}
}

func (stream *xmlStreamReader) Next() bool {
	for {
		token, err := stream.decoder.Token()
		if token == nil || err == io.EOF {
			return false
		}

		switch element := token.(type) {
		case xml.StartElement:
			if element.Name.Local == "item" { //Busca a tag item
				var item BaseProduct
				if err := stream.decoder.DecodeElement(&item, &element); err != nil {
					return false
				}
				stream.currentItem = &item
				return true
			}
		}
	}
}

func (stream *xmlStreamReader) Get() (*BaseProduct, error) { // Metodo altera o ponteiro que armazena uma struct
	if stream.currentItem == nil {
		return nil, errors.New("nenhum item disponível, chame Next() primeiro")
	}
	return stream.currentItem, nil
}

func (stream *xmlStreamReader) Close() error {
	return stream.closer.Close()
}
