package flow

import (
	"strconv"
	"strings"
)

func Reduce(file *BaseProduct) *StandardProduct { //Transforma o arquivo base XML no arquivo Standard
	return &StandardProduct{
		Sku:          file.ID,
		Name:         cleanTitle(file.Title), // Padronização do título
		OriginalLink: file.Link,
		Price:        parsePrice(file.Price),                   // Padronização dos proços
		Status:       normalizeAvailability(file.Availability), // Padronização da disponibilidade do produtos
	}
}

func cleanTitle(t string) string {
	return strings.TrimSpace(t)
}

func parsePrice(p string) float64 {
	cleaned := strings.ReplaceAll(p, "R$", "")
	cleaned = strings.TrimSpace(cleaned)

	cleaned = strings.ReplaceAll(cleaned, ",", ".")

	if strings.Count(cleaned, ".") > 1 {
		cleaned = strings.Replace(cleaned, ".", "", 1)
	}

	val, err := strconv.ParseFloat(cleaned, 64)
	if err != nil {
		return 0.0
	}
	return val
}

func normalizeAvailability(status string) string {
	s := strings.ToLower(status)
	switch {
	case strings.Contains(s, "estoque") || strings.Contains(s, "in stock"):
		return "available"
	case strings.Contains(s, "pre-order"):
		return "pre_order"
	default:
		return "unavailable"
	}
}
