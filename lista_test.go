package main

import (
	"fmt"
	"testing"
)

var resultadoConsulta int
var consultaValida bool

// Mede uma operação por vez, deixando a criação da lista fora do cronômetro.
func benchmarkOperacao[T any](
	b *testing.B,
	criar func() T,
	operacao func(T),
) {
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		b.StopTimer()
		lista := criar()

		b.StartTimer()
		operacao(lista)
	}
}

func BenchmarkListas(b *testing.B) {

	quantidades := []int{1000, 10000, 100000}

	for _, quantidade := range quantidades {
		n := quantidade

		// LISTA SEQUENCIAL

		b.Run(fmt.Sprintf("Sequencial/%d/Consulta", n), func(b *testing.B) {
			benchmarkOperacao(b,
				func() *ListaSequencial[int] {
					lista := criarListaSequencial(n)
					return &lista
				},
				func(l *ListaSequencial[int]) {
					resultadoConsulta, consultaValida = l.Consultar(n / 2)
				},
			)
		})

		b.Run(fmt.Sprintf("Sequencial/%d/InsercaoInicio", n), func(b *testing.B) {
			benchmarkOperacao(b,
				func() *ListaSequencial[int] {
					lista := criarListaSequencial(n)
					return &lista
				},
				func(l *ListaSequencial[int]) {
					l.InserirInicio(-1)
				},
			)
		})

		b.Run(fmt.Sprintf("Sequencial/%d/InsercaoMeio", n), func(b *testing.B) {
			benchmarkOperacao(b,
				func() *ListaSequencial[int] {
					lista := criarListaSequencial(n)
					return &lista
				},
				func(l *ListaSequencial[int]) {
					l.InserirMeio(n/2, -1)
				},
			)
		})

		b.Run(fmt.Sprintf("Sequencial/%d/RemocaoMeio", n), func(b *testing.B) {
			benchmarkOperacao(b,
				func() *ListaSequencial[int] {
					lista := criarListaSequencial(n)
					return &lista
				},
				func(l *ListaSequencial[int]) {
					l.Remover(n / 2)
				},
			)
		})

		// LISTA ENCADEADA

		b.Run(fmt.Sprintf("Encadeada/%d/Consulta", n), func(b *testing.B) {
			benchmarkOperacao(b,
				func() *ListaEncadeada[int] {
					lista := criarListaEncadeada(n)
					return &lista
				},
				func(l *ListaEncadeada[int]) {
					resultadoConsulta, consultaValida = l.Consultar(n / 2)
				},
			)
		})

		b.Run(fmt.Sprintf("Encadeada/%d/InsercaoInicio", n), func(b *testing.B) {
			benchmarkOperacao(b,
				func() *ListaEncadeada[int] {
					lista := criarListaEncadeada(n)
					return &lista
				},
				func(l *ListaEncadeada[int]) {
					l.InserirInicio(-1)
				},
			)
		})

		b.Run(fmt.Sprintf("Encadeada/%d/InsercaoMeio", n), func(b *testing.B) {
			benchmarkOperacao(b,
				func() *ListaEncadeada[int] {
					lista := criarListaEncadeada(n)
					return &lista
				},
				func(l *ListaEncadeada[int]) {
					l.InserirMeio(n/2, -1)
				},
			)
		})

		b.Run(fmt.Sprintf("Encadeada/%d/RemocaoMeio", n), func(b *testing.B) {
			benchmarkOperacao(b,
				func() *ListaEncadeada[int] {
					lista := criarListaEncadeada(n)
					return &lista
				},
				func(l *ListaEncadeada[int]) {
					l.Remover(n / 2)
				},
			)
		})
	}
}
