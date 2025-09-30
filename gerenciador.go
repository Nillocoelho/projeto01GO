// O programa deve apresentar um menu com as seguintes opções:
//• 1) Adicionar número: solicita um número inteiro e adiciona ao slice.
// • 2) Listar números: mostra todos os números armazenados no slice.
// • 3) Remover por índice: solicita um índice e remove o elemento correspondente.
// • 4) Estatísticas: calcula mínimo, máximo e média dos números (função com múltiplos
// retornos).
// • 5) Divisão segura: solicita dois números inteiros e realiza a divisão, retornando erro se o
// divisor for zero.
// • 6) Limpar lista: esvazia o slice de números.
// • 0) Sair: encerra a aplicação.

package main

import "fmt"

func main() {
	var opcao int
	slice := []int{}
	i := 1
	fmt.Println("Bem vindo ao Gerenciador de Tarefas! \n By Danillo Coelho©")
	for i != 0 {
	fmt.Println("Escolha uma das opções abaixo para iniciar:")
	fmt.Println("1 - Adicionar Número")
	fmt.Println("2 - Listar Números")
	fmt.Println("3 - Remover Número por Índice")
	fmt.Println("4 - Estatísticas (Mínimo, Máximo, Média)")
	fmt.Println("5 - Divisão Segura")
	fmt.Println("6 - Limpar Lista de Números")
	fmt.Println("0 - Sair do Programa")
	fmt.Scan(&opcao)
	switch opcao {
	case 1:
		slice = adicionarNumero(slice)
	case 2:
		listarNumeros(slice)
	case 3:
		slice = removerPorIndice(slice)
	case 4:
		estatisticas(slice)
	case 5:
		divisaoSegura()
	case 6:
		slice = limparLista()
	case 0:
		fmt.Println("Saindo do programa. Até mais!")
		i = 0
	default:
		fmt.Println("Opção inválida. Tente novamente.")
	}
}
}

func adicionarNumero(slice []int) []int {
	var elemento int
	fmt.Println("Digite um número inteiro para adicionar:")
	fmt.Scan(&elemento)
	slice = append(slice, elemento)
	fmt.Println("Número adicionado com sucesso!")
	return slice
}
func listarNumeros(slice []int) {
	fmt.Println("Números armazenados:")
	fmt.Println(slice)
}
func removerPorIndice(slice []int) []int {
	var opcao int
	fmt.Println("Diga o índice do número que deseja remover:")
	fmt.Scan(&opcao)
	if opcao < 0 || opcao >= len(slice) {
		fmt.Println("Índice inválido.")
		return slice
	}
	slice = append(slice[:opcao], slice[opcao+1:]...)
	fmt.Println("Número removido com sucesso!")
	return slice
}
func estatisticas(slice []int) {
	var soma, max, min int
	var med float64
	i := 0
	for i < len(slice){
		soma += slice[i]
		if slice[i] > max{
			max = slice[i]
		}
		if slice[i] < min || min == 0{
			min = slice[i]
		}
		i++
	}
	med = float64 (soma)/float64 (len(slice))
	fmt.Printf("Mínimo: %d, Máximo: %d, Média: %.2f\n", min, max, med)
}	
func divisaoSegura() {
	var dividendo, divisor int
	var resultado float64
	fmt.Println("Digite o dividendo (número a ser dividido):")
	fmt.Scan(&dividendo)
	fmt.Println("Digite o divisor (número pelo qual dividir):")
	fmt.Scan(&divisor)
	if divisor == 0 {
		fmt.Println("Erro: Divisão por zero não é permitida.")
		return
	}
	resultado = float64(dividendo) / float64(divisor)
	fmt.Printf("Resultado da divisão: %.2f\n", resultado)
}
func limparLista() []int {
	fmt.Println("Lista de números limpa com sucesso!")
	return []int{}
}
