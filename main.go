package main

import (
	"encoding/xml"
	"fmt"
	"log"
	"minifeed/flow"
	"os"
)

func main() {
	inputFile := "xmlFiles/feed_bruto.xml"
	outputFile := "xmlFiles/output.xml"

	fmt.Printf("Iniciando ETL...\nLendo de: %s\nEscrevendo em: %s\n", inputFile, outputFile)

	fileReader, err := flow.Extract(inputFile) //Realiza a abertura do arquivo e devolve um ponteiro
	if err != nil {
		log.Fatalf("Erro fatal ao abrir arquivo de entrada: %v", err)
	}

	fileWrite, err := os.Create(outputFile) //Criação do arquivo XML vazio - receberá os dados processados
	if err != nil {
		log.Fatalf("Erro fatal ao criar arquivo de saída: %v", err)
	}
	defer fileWrite.Close() // Garante a persistencia do arquivo criado

	/// === PROCESSO DE PARSER E REDUCE ===

	stream := flow.NewParser(fileReader) //Realiza o processo streaming, lendo linha por linha do arquivo XML
	defer stream.Close()                 // Garante o fechamento do arquivo criado imediatamente antes do encerramento da função main

	encoder := xml.NewEncoder(fileWrite)
	encoder.Indent("", "  ") // Formatação do arquivo XML

	// Escreve o cabeçalho manualmente no arquivo
	fileWrite.WriteString("<root>\n")

	count := 0
	for stream.Next() { // laço "while" que percorre linha por linha do arquivo XML
		rawItem, err := stream.Get()
		if err != nil {
			log.Printf("Aviso: Falha ao ler item %d: %v", count, err)
			continue
		}

		// Aqui é onde a etape de reduce acontece - padronização de preço, disponibilidade e título do produto
		standardItem := flow.Reduce(rawItem)

		// Carga (Load) -> Escrevendo no arquivo
		if err := encoder.Encode(standardItem); err != nil {
			log.Printf("Erro ao gravar item %s: %v", standardItem.Sku, err)
		}

		count++
		// Contador com o número de itens processados
		fmt.Printf("\rProcessados: %d itens", count)
	}

	// Fecha a tag raiz
	fileWrite.WriteString("\n</root>")

	// Meensagem final com a leitura
	fmt.Printf("\n\nSucesso! Pipeline finalizado. %d produtos exportados.\nVerifique o arquivo '%s'.\n", count, outputFile)
}
