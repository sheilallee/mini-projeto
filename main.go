package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

var numeros []int

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	
	for {
		exibirMenu()
		fmt.Print("Escolha uma opção: ")
		
		if !scanner.Scan() {
			break
		}
		
		opcao := strings.TrimSpace(scanner.Text())
		
		switch opcao {
		case "1":
			adicionarNumero(scanner)
		case "2":
			listarNumeros()
		case "3":
			removerPorIndice(scanner)
		case "4":
			exibirEstatisticas()
		case "5":
			divisaoSegura(scanner)
		case "6":
			limparLista()
		case "7":
			ordenarLista(scanner)
		case "8":
			exibirPares()
		case "9":
			exportarParaArquivo()
		case "0":
			fmt.Println("Encerrando o programa...")
			return
		default:
			fmt.Println("Opção inválida! Tente novamente.")
		}
		
		fmt.Println()
	}
}

func exibirMenu() {
	fmt.Println("=== GERENCIADOR DE NÚMEROS ===")
	fmt.Println("1) Adicionar número")
	fmt.Println("2) Listar números")
	fmt.Println("3) Remover por índice")
	fmt.Println("4) Estatísticas")
	fmt.Println("5) Divisão segura")
	fmt.Println("6) Limpar lista")
	fmt.Println("7) Ordenar lista")
	fmt.Println("8) Exibir apenas pares")
	fmt.Println("9) Exportar para arquivo")
	fmt.Println("0) Sair")
	fmt.Println("==============================")
}

func adicionarNumero(scanner *bufio.Scanner) {
	fmt.Print("Digite um número inteiro: ")
	
	if !scanner.Scan() {
		return
	}
	
	entrada := strings.TrimSpace(scanner.Text())
	numero, err := strconv.Atoi(entrada)
	
	if err != nil {
		fmt.Println("Erro: entrada inválida! Digite um número inteiro.")
		return
	}
	
	if numero < 0 {
		fmt.Println("Erro: apenas números positivos são permitidos!")
		return
	}
	
	numeros = append(numeros, numero)
	fmt.Printf("Número %d adicionado com sucesso!\n", numero)
}

func listarNumeros() {
	if len(numeros) == 0 {
		fmt.Println("A lista está vazia!")
		return
	}
	
	fmt.Println("Números na lista:")
	for i, num := range numeros {
		fmt.Printf("[%d] %d\n", i, num)
	}
}

func removerPorIndice(scanner *bufio.Scanner) {
	if len(numeros) == 0 {
		fmt.Println("A lista está vazia!")
		return
	}
	
	listarNumeros()
	fmt.Print("Digite o índice a remover: ")
	
	if !scanner.Scan() {
		return
	}
	
	entrada := strings.TrimSpace(scanner.Text())
	indice, err := strconv.Atoi(entrada)
	
	if err != nil {
		fmt.Println("Erro: índice inválido!")
		return
	}
	
	if indice < 0 || indice >= len(numeros) {
		fmt.Println("Erro: índice fora dos limites!")
		return
	}
	
	removido := numeros[indice]
	numeros = append(numeros[:indice], numeros[indice+1:]...)
	fmt.Printf("Número %d removido com sucesso!\n", removido)
}

func calcularEstatisticas() (int, int, float64, error) {
	if len(numeros) == 0 {
		return 0, 0, 0, errors.New("lista vazia")
	}
	
	minimo := numeros[0]
	maximo := numeros[0]
	soma := 0
	
	for _, num := range numeros {
		if num < minimo {
			minimo = num
		}
		if num > maximo {
			maximo = num
		}
		soma += num
	}
	
	media := float64(soma) / float64(len(numeros))
	
	return minimo, maximo, media, nil
}

func exibirEstatisticas() {
	minimo, maximo, media, err := calcularEstatisticas()
	
	if err != nil {
		fmt.Printf("Erro: %s\n", err.Error())
		return
	}
	
	fmt.Println("=== ESTATÍSTICAS ===")
	fmt.Printf("Mínimo: %d\n", minimo)
	fmt.Printf("Máximo: %d\n", maximo)
	fmt.Printf("Média: %.2f\n", media)
	fmt.Printf("Total de elementos: %d\n", len(numeros))
}

func dividir(a, b int) (float64, error) {
	if b == 0 {
		return 0, errors.New("divisão por zero não é permitida")
	}
	
	return float64(a) / float64(b), nil
}

func divisaoSegura(scanner *bufio.Scanner) {
	fmt.Print("Digite o dividendo: ")
	
	if !scanner.Scan() {
		return
	}
	
	entrada1 := strings.TrimSpace(scanner.Text())
	dividendo, err := strconv.Atoi(entrada1)
	
	if err != nil {
		fmt.Println("Erro: entrada inválida!")
		return
	}
	
	fmt.Print("Digite o divisor: ")
	
	if !scanner.Scan() {
		return
	}
	
	entrada2 := strings.TrimSpace(scanner.Text())
	divisor, err := strconv.Atoi(entrada2)
	
	if err != nil {
		fmt.Println("Erro: entrada inválida!")
		return
	}
	
	resultado, err := dividir(dividendo, divisor)
	
	if err != nil {
		fmt.Printf("Erro: %s\n", err.Error())
		return
	}
	
	fmt.Printf("Resultado: %d / %d = %.2f\n", dividendo, divisor, resultado)
}

func limparLista() {
	if len(numeros) == 0 {
		fmt.Println("A lista já está vazia!")
		return
	}
	
	numeros = []int{}
	fmt.Println("Lista limpa com sucesso!")
}

func ordenarLista(scanner *bufio.Scanner) {
	if len(numeros) == 0 {
		fmt.Println("A lista está vazia!")
		return
	}
	
	fmt.Println("1) Ordem crescente")
	fmt.Println("2) Ordem decrescente")
	fmt.Print("Escolha o tipo de ordenação: ")
	
	if !scanner.Scan() {
		return
	}
	
	opcao := strings.TrimSpace(scanner.Text())
	
	switch opcao {
	case "1":
		sort.Ints(numeros)
		fmt.Println("Lista ordenada em ordem crescente!")
		listarNumeros()
	case "2":
		sort.Sort(sort.Reverse(sort.IntSlice(numeros)))
		fmt.Println("Lista ordenada em ordem decrescente!")
		listarNumeros()
	default:
		fmt.Println("Opção inválida!")
	}
}

func exibirPares() {
	if len(numeros) == 0 {
		fmt.Println("A lista está vazia!")
		return
	}
	
	pares := []int{}
	
	for _, num := range numeros {
		if num%2 == 0 {
			pares = append(pares, num)
		}
	}
	
	if len(pares) == 0 {
		fmt.Println("Não há números pares na lista!")
		return
	}
	
	fmt.Println("Números pares:")
	for _, num := range pares {
		fmt.Printf("%d ", num)
	}
	fmt.Println()
}

func exportarParaArquivo() {
	if len(numeros) == 0 {
		fmt.Println("A lista está vazia!")
		return
	}
	
	arquivo, err := os.Create("numeros.txt")
	if err != nil {
		fmt.Printf("Erro ao criar arquivo: %s\n", err.Error())
		return
	}
	defer arquivo.Close()
	
	for i, num := range numeros {
		linha := fmt.Sprintf("[%d] %d\n", i, num)
		_, err := arquivo.WriteString(linha)
		if err != nil {
			fmt.Printf("Erro ao escrever no arquivo: %s\n", err.Error())
			return
		}
	}
	
	fmt.Println("Lista exportada para 'numeros.txt' com sucesso!")
}
