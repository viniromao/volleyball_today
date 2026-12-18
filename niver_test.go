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
	g := &Grupo{}
	todos := membrosNiver()
	hoje := dia(2026, 12, 18)
	if r := g.comandoNiver("26/11", []string{"1"}, "Luana", todos, hoje); !strings.Contains(r, "26/11") {
		t.Fatalf("resposta %q", r)
	}
	if r := g.comandoNiver("jo 3/1", []string{"1"}, "Luana", todos, hoje); !strings.Contains(r, "Jose") {
		t.Fatalf("resposta %q", r)
	}
	if r := g.comandoNiver(`"Tia Maria" 29/02`, []string{"1"}, "Luana", todos, hoje); !strings.Contains(r, "Tia Maria") {
		t.Fatalf("resposta %q", r)
	}
	if len(g.Nivers) != 3 {
		t.Fatalf("nivers %+v", g.Nivers)
	}
	// recadastrar troca a data, não duplica
	g.comandoNiver("27/11", []string{"1"}, "Luana", todos, hoje)
	if len(g.Nivers) != 3 || g.Nivers[0].Dia != 27 {
		t.Fatalf("nivers %+v", g.Nivers)
	}
	if r := g.comandoNiver("31/02", []string{"1"}, "Luana", todos, hoje); !strings.Contains(r, "não é uma data") {
		t.Fatalf("resposta %q", r)
	}
	if r := g.comandoNiver("Jose", []string{"1"}, "Luana", todos, hoje); !strings.Contains(r, "Faltou a data") {
		t.Fatalf("resposta %q", r)
	}
}

func TestListaNiverMarcaQuemFalta(t *testing.T) {
	g := &Grupo{}
	todos := membrosNiver()
	hoje := dia(2026, 12, 18)
	g.comandoNiver("10/01", []string{"1"}, "Luana", todos, hoje)
	g.comandoNiver("Tia 20/12", []string{"1"}, "Luana", todos, hoje)
	l := g.ListaNiver(todos, hoje)
	if !strings.Contains(l, "🔴 Jose") || strings.Contains(l, "Bot") {
		t.Fatalf("lista %q", l)
	}
	if strings.Index(l, "Tia") > strings.Index(l, "Luana") {
		t.Fatalf("20/12 devia vir antes de 10/01: %q", l)
	}
}

func TestMesEParabens(t *testing.T) {
	g := &Grupo{}
	todos := membrosNiver()
	g.comandoNiver("05/03", []string{"1"}, "Luana", todos, dia(2026, 12, 18))
	g.comandoNiver("Tia 29/02", []string{"1"}, "Luana", todos, dia(2026, 12, 18))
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
