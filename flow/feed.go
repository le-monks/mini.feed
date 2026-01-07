package flow

import "encoding/xml"

// Modelo feed base
type BaseProduct struct {
	XMLName      xml.Name `xml:"item"`
	ID           string   `xml:"id"`
	Title        string   `xml:"title"`
	Description  string   `xml:"description"`
	Link         string   `xml:"link"`
	ImageLink    string   `xml:"image_link"`
	Price        string   `xml:"price"`
	Availability string   `xml:"availability"`
	Brand        string   `xml:"brand"`
}

// Modelo feed standard
type StandardProduct struct {
	XMLName      xml.Name `xml:"product"`
	Sku          string   `xml:"sku"`
	Name         string   `xml:"name"`
	OriginalLink string   `xml:"url"`
	Price        float64  `xml:"price"`
	Status       string   `xml:"status"`
}
