package flow

import (
	"encoding/xml"
	"errors"
	"io"
)

type StreamReader interface {
	Next() bool
	Get() (*Item, error)
	Close() error
}

type xmlStreamReader struct {
	decoder     *xml.Decoder
	reader      io.ReadCloser
	currentItem *Item
}

type Item struct {
	XMLName xml.Name `xml:"item"`
	Content string   `xml:",chardata"`
	Attr    string   `xml:"attr,attr"`
}

func New(reader io.ReadCloser) *xmlStreamReader {
	decoder := xml.NewDecoder(reader)

	return &xmlStreamReader{
		decoder: decoder,
		reader:  reader,
	}
}

func (stream *xmlStreamReader) Next() bool {
	for {
		token, _ := stream.decoder.Token()
		if token == nil {
			return false
		}

		switch element := token.(type) {
		case xml.StartElement:
			if element.Name.Local == "item" {
				var item Item
				if err := stream.decoder.DecodeElement(&item, &element); err != nil {
					return false
				}
				stream.currentItem = &item
				return true
			}
		}
	}
}

func (stream *xmlStreamReader) Close() error {
	return stream.reader.Close()
}

func (stream *xmlStreamReader) Get() (*Item, error) {
	if stream.currentItem == nil {
		return nil, errors.New("No Item")
	}
	return stream.currentItem, nil
}

//import (
//	"encoding/xml"
//	"fmt"
//	"golang.org/x/net/html/charset"
//	"io"
//	"net/netip"
//	"os"
//)
//
//type XMLReader struct {
//	fileName    *xml.Decoder
//	elementName string
//	f           io.Closer
//}
//
//func NewXMLReader(file io.ReadCloser, n string) (*XMLReader, error) {
//	p := &XMLReader{
//		fileName:    xml.NewDecoder(file),
//		elementName: n,
//		f:           file.(io.Closer),
//	}
//
//	p.fileName.CharsetReader = charset.NewReaderLabel
//	p.fileName.Strict = true
//	return p, nil
//}
//
//func openFile(filName string) (*os.File, error) {
//
//	file, err := os.Open(filName)
//	if err != nil {
//		fmt.Println("Error opening file: ", err)
//		return nil, err
//	}
//	return file, nil
//}
