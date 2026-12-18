package main

import (
	"strings"
	"testing"
	"time"

	"go.mau.fi/whatsmeow/types"
)

func membrosNiver() []Membro {
	return []Membro{
		{IDs: []string{"1"}, Nome: "Luana", JID: types.NewJID("1", types.DefaultUserServer)},
		{IDs: []string{"2"}, Nome: "Jose", JID: types.NewJID("2", types.DefaultUserServer)},
		{IDs: []string{"3"}, Nome: "Bot", Proprio: true},
	}
}

func dia(a, m, d int) time.Time {
	return time.Date(a, time.Month(m), d, 0, 0, 0, 0, time.UTC)
}

func TestNiverProprioEDeOutro(t *testing.T) {
	b := &Bot{grupos: map[string]*Grupo{}}
	g := b.grupo("g")
	todos := membrosNiver()
	hoje := dia(2026, 12, 18)
	eu := []string{"1"}
	if r := b.comandoNiver("g", eu, "Luana", "26/11", todos, hoje); !strings.Contains(r, "26/11") {
		t.Fatalf("resposta %q", r)
	}
	if r := b.comandoNiver("g", eu, "Luana", "jo 3/1", todos, hoje); !strings.Contains(r, "Jose") {
		t.Fatalf("resposta %q", r)
	}
	// recadastrar troca a data, não duplica
	b.comandoNiver("g", eu, "Luana", "27/11", todos, hoje)
	if len(g.Nivers) != 2 || g.Nivers[0].Dia != 27 {
		t.Fatalf("nivers %+v", g.Nivers)
	}
	if r := b.comandoNiver("g", eu, "Luana", "31/02", todos, hoje); !strings.Contains(r, "não é uma data") {
		t.Fatalf("resposta %q", r)
	}
	if r := b.comandoNiver("g", eu, "Luana", "Jose", todos, hoje); !strings.Contains(r, "Faltou a data") {
		t.Fatalf("resposta %q", r)
	}
}

func TestNiverVariosEPerguntaSeAdiciona(t *testing.T) {
	b := &Bot{grupos: map[string]*Grupo{}}
	g := b.grupo("g")
	todos := membrosNiver()
	hoje := dia(2026, 12, 18)
	eu := []string{"1"}
	r := b.comandoNiver("g", eu, "Luana", `luana 26/11 "Tia Maria" 29/02 Primo 01/05 jose 28/11`, todos, hoje)
	if !strings.Contains(r, "Tia Maria") || len(g.Nivers) != 0 {
		t.Fatalf("esperava pergunta sobre Tia Maria, veio %q (nivers %+v)", r, g.Nivers)
	}
	p := b.pendenteDe("g", eu)
	if p == nil || p.etapa != perguntaNiver {
		t.Fatal("pergunta devia estar aberta")
	}
	if r = b.responderNiver(p, g, 1); !strings.Contains(r, "Primo") {
		t.Fatalf("esperava pergunta sobre Primo, veio %q", r)
	}
	r = b.responderNiver(p, g, 2)
	if len(g.Nivers) != 3 || !strings.Contains(r, "Tia Maria") || strings.Contains(r, "Primo") || b.pendenteDe("g", eu) != nil {
		t.Fatalf("resposta %q nivers %+v", r, g.Nivers)
	}
	// cancelar não grava nada
	b.comandoNiver("g", eu, "Luana", "Fulano 01/01", todos, hoje)
	if r = b.responderNiver(b.pendenteDe("g", eu), g, 3); r != cancelado || len(g.Nivers) != 3 {
		t.Fatalf("resposta %q nivers %+v", r, g.Nivers)
	}
}

func TestListaNiverMarcaQuemFalta(t *testing.T) {
	todos := membrosNiver()
	hoje := dia(2026, 12, 18)
	g := &Grupo{}
	g.cadastrarNiver([]string{"1"}, "Luana", 10, 1)
	g.cadastrarNiver([]string{idExtra("Tia")}, "Tia", 20, 12)
	l := g.ListaNiver(todos, hoje)
	if !strings.Contains(l, "🔴 Jose") || !strings.Contains(l, "🔴 Bot") {
		t.Fatalf("lista %q", l)
	}
	if strings.Index(l, "Tia") > strings.Index(l, "Luana") {
		t.Fatalf("20/12 devia vir antes de 10/01: %q", l)
	}
}

func TestMesEParabens(t *testing.T) {
	g := &Grupo{}
	todos := membrosNiver()
	g.cadastrarNiver([]string{"1"}, "Luana", 5, 3)
	g.cadastrarNiver([]string{idExtra("Tia")}, "Tia", 29, 2)
	if m := g.MensagemMes(todos, dia(2027, 3, 1)); !strings.Contains(m, "março") || !strings.Contains(m, "Luana") || strings.Contains(m, "Tia") {
		t.Fatalf("mês %q", m)
	}
	if m := g.MensagemMes(todos, dia(2027, 4, 1)); m != "" {
		t.Fatalf("abril devia vir vazio: %q", m)
	}
	texto, jids := g.Parabens(todos, dia(2027, 3, 5))
	if !strings.Contains(texto, "@1") || len(jids) != 1 {
		t.Fatalf("parabéns %q %v", texto, jids)
	}
	// 29/02 comemora no 28/02 em ano não bissexto
	if texto, _ := g.Parabens(todos, dia(2027, 2, 28)); !strings.Contains(texto, "Tia") {
		t.Fatalf("parabéns %q", texto)
	}
	if texto, _ := g.Parabens(todos, dia(2028, 2, 28)); texto != "" {
		t.Fatalf("2028 é bissexto, não devia ter parabéns em 28/02: %q", texto)
	}
}

func TestProximoNiver(t *testing.T) {
	g := &Grupo{}
	todos := membrosNiver()
	if r := g.ProximoNiver(todos, dia(2026, 12, 18)); !strings.Contains(r, "Ninguém") {
		t.Fatalf("vazio %q", r)
	}
	g.cadastrarNiver([]string{"1"}, "Luana", 10, 1)
	g.cadastrarNiver([]string{"2"}, "Jose", 10, 1)
	g.cadastrarNiver([]string{idExtra("Tia")}, "Tia", 1, 12)
	r := g.ProximoNiver(todos, dia(2026, 12, 18))
	if !strings.Contains(r, "10/01") || !strings.Contains(r, "*Jose* e *Luana*") || !strings.Contains(r, "23 dias") {
		t.Fatalf("próximo %q", r)
	}
	if r := g.ProximoNiver(todos, dia(2027, 1, 10)); !strings.Contains(r, "hoje") {
		t.Fatalf("hoje %q", r)
	}
	if r := g.ProximoNiver(todos, dia(2027, 11, 30)); !strings.Contains(r, "amanhã") || !strings.Contains(r, "Tia") {
		t.Fatalf("amanhã %q", r)
	}
}

func TestRemoverNiver(t *testing.T) {
	b := &Bot{grupos: map[string]*Grupo{}}
	g := b.grupo("g")
	todos := membrosNiver()
	hoje := dia(2026, 12, 18)
	eu := []string{"1"}
	g.cadastrarNiver([]string{"1"}, "Luana", 10, 1)
	g.cadastrarNiver([]string{idExtra("Tia Maria")}, "Tia Maria", 1, 12)
	if r := b.comandoNiver("g", eu, "Luana", "remove tia", todos, hoje); !strings.Contains(r, "Tia Maria") || len(g.Nivers) != 1 {
		t.Fatalf("resposta %q nivers %+v", r, g.Nivers)
	}
	if r := b.comandoNiver("g", eu, "Luana", "remove jose", todos, hoje); !strings.Contains(r, "Não achei") || len(g.Nivers) != 1 {
		t.Fatalf("resposta %q nivers %+v", r, g.Nivers)
	}
	if r := b.comandoNiver("g", eu, "Luana", "remove", todos, hoje); !strings.Contains(r, "seu") || len(g.Nivers) != 0 {
		t.Fatalf("resposta %q nivers %+v", r, g.Nivers)
	}
}
