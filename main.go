package main

import (
	"fmt"
	"time"
)

// ListaSequencial representa uma lista baseada em vetor.
type ListaSequencial[T any] struct {
	elementos []T
}

// InserirInicio adiciona um elemento no início da lista.
func (l *ListaSequencial[T]) InserirInicio(valor T) {
	l.elementos = append(l.elementos, valor)

	copy(l.elementos[1:], l.elementos[:len(l.elementos)-1])

	l.elementos[0] = valor
}

// InserirMeio adiciona um elemento em uma posição específica.
func (l *ListaSequencial[T]) InserirMeio(posicao int, valor T) {
	if posicao < 0 || posicao > len(l.elementos) {
		return
	}

	l.elementos = append(l.elementos, valor)

	copy(
		l.elementos[posicao+1:],
		l.elementos[posicao:len(l.elementos)-1],
	)

	l.elementos[posicao] = valor
}

// Consultar retorna o elemento de uma determinada posição.
func (l *ListaSequencial[T]) Consultar(posicao int) (T, bool) {
	if posicao < 0 || posicao >= len(l.elementos) {
		var zero T
		return zero, false
	}

	return l.elementos[posicao], true
}

// Remover remove o elemento de uma determinada posição.
func (l *ListaSequencial[T]) Remover(posicao int) bool {
	if posicao < 0 || posicao >= len(l.elementos) {
		return false
	}

	copy(
		l.elementos[posicao:],
		l.elementos[posicao+1:],
	)

	var zero T
	l.elementos[len(l.elementos)-1] = zero

	l.elementos = l.elementos[:len(l.elementos)-1]

	return true
}

// Tamanho retorna a quantidade de elementos da lista.
func (l *ListaSequencial[T]) Tamanho() int {
	return len(l.elementos)

}

// ============================================================
// LISTA SIMPLESMENTE ENCADEADA
// ============================================================

// No representa um elemento da lista.
type No[T any] struct {
	valor   T
	proximo *No[T]
}

// ListaEncadeada representa a estrutura da lista.
type ListaEncadeada[T any] struct {
	inicio  *No[T]
	tamanho int
}

// InserirInicio adiciona um elemento no início.
func (l *ListaEncadeada[T]) InserirInicio(valor T) {
	novo := &No[T]{
		valor:   valor,
		proximo: l.inicio,
	}

	l.inicio = novo
	l.tamanho++
}

// InserirMeio adiciona um elemento em uma posição específica.
func (l *ListaEncadeada[T]) InserirMeio(posicao int, valor T) {
	if posicao < 0 || posicao > l.tamanho {
		return
	}

	if posicao == 0 {
		l.InserirInicio(valor)
		return
	}

	atual := l.inicio

	for i := 0; i < posicao-1; i++ {
		atual = atual.proximo
	}

	novo := &No[T]{
		valor:   valor,
		proximo: atual.proximo,
	}

	atual.proximo = novo
	l.tamanho++
}

// Consultar retorna o elemento de uma posição.
func (l *ListaEncadeada[T]) Consultar(posicao int) (T, bool) {
	if posicao < 0 || posicao >= l.tamanho {
		var zero T
		return zero, false
	}

	atual := l.inicio

	for i := 0; i < posicao; i++ {
		atual = atual.proximo
	}

	return atual.valor, true
}

// Remover remove um elemento de uma posição.
func (l *ListaEncadeada[T]) Remover(posicao int) bool {
	if posicao < 0 || posicao >= l.tamanho {
		return false
	}

	if posicao == 0 {
		l.inicio = l.inicio.proximo
		l.tamanho--
		return true
	}

	atual := l.inicio

	for i := 0; i < posicao-1; i++ {
		atual = atual.proximo
	}

	atual.proximo = atual.proximo.proximo
	l.tamanho--

	return true
}

// Tamanho retorna a quantidade de elementos.
func (l *ListaEncadeada[T]) Tamanho() int {
	return l.tamanho
}

// Cria uma lista sequencial preenchida.
func criarListaSequencial(n int) ListaSequencial[int] {
	var lista ListaSequencial[int]

	for i := 0; i < n; i++ {
		lista.elementos = append(lista.elementos, i)
	}

	return lista
}

// Cria uma lista encadeada preenchida.
func criarListaEncadeada(n int) ListaEncadeada[int] {
	var lista ListaEncadeada[int]

	for i := 0; i < n; i++ {
		lista.InserirInicio(i)
	}

	return lista
}

// Executa os experimentos de desempenho.

func executarExperimentos(n int) {

	const repeticoes = 1000

	fmt.Printf("\n========== %d ELEMENTOS ==========\n", n)

	var tempoConsultaSeq time.Duration
	var tempoInicioSeq time.Duration
	var tempoMeioSeq time.Duration
	var tempoRemocaoSeq time.Duration

	var tempoConsultaEnc time.Duration
	var tempoInicioEnc time.Duration
	var tempoMeioEnc time.Duration
	var tempoRemocaoEnc time.Duration

	// LISTA SEQUENCIAL

	for i := 0; i < repeticoes; i++ {

		lista := criarListaSequencial(n)
		inicio := time.Now()
		lista.Consultar(n / 2)
		tempoConsultaSeq += time.Since(inicio)

		lista = criarListaSequencial(n)
		inicio = time.Now()
		lista.InserirInicio(-1)
		tempoInicioSeq += time.Since(inicio)

		lista = criarListaSequencial(n)
		inicio = time.Now()
		lista.InserirMeio(n/2, -1)
		tempoMeioSeq += time.Since(inicio)

		lista = criarListaSequencial(n)
		inicio = time.Now()
		lista.Remover(n / 2)
		tempoRemocaoSeq += time.Since(inicio)
	}

	// LISTA ENCADEADA

	for i := 0; i < repeticoes; i++ {

		lista := criarListaEncadeada(n)
		inicio := time.Now()
		lista.Consultar(n / 2)
		tempoConsultaEnc += time.Since(inicio)

		lista = criarListaEncadeada(n)
		inicio = time.Now()
		lista.InserirInicio(-1)
		tempoInicioEnc += time.Since(inicio)

		lista = criarListaEncadeada(n)
		inicio = time.Now()
		lista.InserirMeio(n/2, -1)
		tempoMeioEnc += time.Since(inicio)

		lista = criarListaEncadeada(n)
		inicio = time.Now()
		lista.Remover(n / 2)
		tempoRemocaoEnc += time.Since(inicio)
	}

	// RESULTADOS EM NANOSSEGUNDOS

	fmt.Println("\nOperação          | Sequencial (ns) | Encadeada (ns)")
	fmt.Println("----------------------------------------------------")

	fmt.Printf("Consulta          | %15.2f | %14.2f\n",
		float64(tempoConsultaSeq.Nanoseconds())/repeticoes,
		float64(tempoConsultaEnc.Nanoseconds())/repeticoes)

	fmt.Printf("Inserção início   | %15.2f | %14.2f\n",
		float64(tempoInicioSeq.Nanoseconds())/repeticoes,
		float64(tempoInicioEnc.Nanoseconds())/repeticoes)

	fmt.Printf("Inserção meio     | %15.2f | %14.2f\n",
		float64(tempoMeioSeq.Nanoseconds())/repeticoes,
		float64(tempoMeioEnc.Nanoseconds())/repeticoes)

	fmt.Printf("Remoção meio      | %15.2f | %14.2f\n",
		float64(tempoRemocaoSeq.Nanoseconds())/repeticoes,
		float64(tempoRemocaoEnc.Nanoseconds())/repeticoes)
}

func main() {

	quantidades := []int{
		1000,
		10000,
		100000,
	}

	for _, quantidade := range quantidades {
		executarExperimentos(quantidade)
	}
}
