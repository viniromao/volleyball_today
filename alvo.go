package main

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type Alvo struct {
	Vol   bool
	Datas []string
	Pags  []string
}

type decisao struct {
	alvo    Alvo
	opcoes  []Alvo
	rotulos []string
	erro    string
}

type todosVoleis []*Votacao

func (t todosVoleis) linhas(membros []Membro) []linha { return t[0].linhas(membros) }

func (t todosVoleis) Desmarcar(ids []string) {
	for _, v := range t {
		v.Desmarcar(ids)
	}
}

func (g *Grupo) datas() []string {
	var out []string
	for _, v := range g.Votacoes {
		out = append(out, v.Data)
	}
	return out
}

func (g *Grupo) voleisDe(a Alvo) []*Votacao {
	var out []*Votacao
	for _, v := range g.Votacoes {
		if contem(a.Datas, v.Data) {
			out = append(out, v)
		}
	}
	if a.Vol && len(out) == 0 && len(g.Votacoes) > 0 {
		out = g.Votacoes[:1]
	}
	return out
}

func listaDeAlvo(g *Grupo, vs []*Votacao, todos []Membro) *Lista {
	l := listaDe(g, vs[0], nil, todos)
	if len(vs) > 1 {
		l.vs = vs
		l.r = todosVoleis(vs)
	}
	return l
}

func (g *Grupo) Cobranca(data string) *Cobranca {
	for _, c := range g.Pagamentos {
		if c.Data == data {
			return c
		}
	}
	return nil
}

func (g *Grupo) CobrancaDoDia(dia time.Time) (*Cobranca, bool) {
	if c := g.Cobranca(dia.Format(formatoData)); c != nil {
		return c, false
	}
	c := &Cobranca{Confirmacao: true, Dia: dia.Format(formatoDia), Data: dia.Format(formatoData)}
	g.Pagamentos = append(g.Pagamentos, c)
	g.ordenarPagamentos()
	return c, true
}

func (g *Grupo) ordenarPagamentos() {
	sort.SliceStable(g.Pagamentos, func(i, j int) bool { return g.Pagamentos[i].Data < g.Pagamentos[j].Data })
}

func (g *Grupo) RemoverCobranca(c *Cobranca) {
	for i, x := range g.Pagamentos {
		if x == c {
			g.Pagamentos = append(g.Pagamentos[:i], g.Pagamentos[i+1:]...)
			return
		}
	}
}

func (g *Grupo) temCobranca(c *Cobranca) bool {
	for _, x := range g.Pagamentos {
		if x == c {
			return true
		}
	}
	return false
}

func (g *Grupo) cobrancasDe(a Alvo) []*Cobranca {
	var out []*Cobranca
	for _, c := range g.Pagamentos {
		if contem(a.Pags, c.Data) {
			out = append(out, c)
		}
	}
	return out
}

func (g *Grupo) lista(a Alvo, todos []Membro) *Lista {
	var l *Lista
	cs := g.cobrancasDe(a)
	if vs := g.voleisDe(a); a.Vol && len(vs) > 0 {
		l = listaDeAlvo(g, vs, todos)
	} else if len(cs) > 0 {
		l = listaDe(g, nil, cs[0], todos)
		cs = cs[1:]
	} else {
		l = listaVazia(todos)
	}
	for _, c := range cs {
		l.outras = append(l.outras, listaDe(g, nil, c, todos))
	}
	l.alvo = a
	return l
}

func (l *Lista) voleis() []*Votacao {
	if len(l.vs) > 0 {
		return l.vs
	}
	return []*Votacao{l.v}
}

func porEvento(cmd, resto string) bool {
	switch cmd {
	case "!eu", "!nao", "!não", "!talvez", "!abortarmissao", "!abortarmissão":
		return true
	case "!volei", "!vôlei":
	default:
		return false
	}
	campos := strings.Fields(resto)
	if len(campos) == 0 {
		return false
	}
	if _, erro, ok := LerHora(campos[len(campos)-1]); ok {
		if erro != "" {
			return false
		}
		campos = campos[:len(campos)-1]
		if len(campos) == 0 {
			return true
		}
	}
	if reData.MatchString(campos[len(campos)-1]) {
		return false
	}
	switch strings.ToLower(campos[0]) {
	case "config", "ajuda", "comandos":
		return false
	}
	// semhora, zerar ou um título novo: tudo isso muda um vôlei específico.
	return true
}

func (g *Grupo) rotuloVolei(v *Votacao, hoje time.Time) string {
	quando := "dia " + v.Dia
	if v.Data == hoje.Format(formatoData) {
		quando = "hoje, " + v.Dia
	}
	if v.Hora != "" {
		quando += " às " + v.horario()
	}
	if v.Nome == "" {
		return fmt.Sprintf("Vôlei (%s)", quando)
	}
	return fmt.Sprintf("Vôlei %s (%s)", v.Nome, quando)
}

func (c *Cobranca) rotulo() string {
	if c.Nome == "" {
		return fmt.Sprintf("Pagamento (dia %s)", c.Dia)
	}
	return fmt.Sprintf("Pagamento %s (dia %s)", c.Nome, c.Dia)
}

func subDe(resto string) string {
	campos := strings.Fields(resto)
	if len(campos) == 0 {
		return ""
	}
	switch s := strings.ToLower(campos[0]); s {
	case "add", "adicionar", "remove", "remover", "zerar", "fechar", "encerrar", "config", "ajuda", "comandos":
		return s
	}
	return ""
}

func dataDe(resto string, hoje time.Time) (time.Time, bool, string) {
	for _, t := range strings.Fields(resto) {
		if reData.MatchString(t) {
			d, erro, _ := LerData(t, hoje)
			return d, true, erro
		}
	}
	return time.Time{}, false, ""
}

func (g *Grupo) decidirCobrancas(criavel bool, hoje time.Time) decisao {
	n := len(g.Pagamentos)
	switch {
	case n == 0 && criavel:
		return decisao{alvo: Alvo{Pags: []string{hoje.Format(formatoData)}}}
	case n == 0:
		return decisao{}
	case n == 1:
		return decisao{alvo: Alvo{Pags: []string{g.Pagamentos[0].Data}}}
	}
	var d decisao
	var todas []string
	for _, c := range g.Pagamentos {
		d.opcoes = append(d.opcoes, Alvo{Pags: []string{c.Data}})
		d.rotulos = append(d.rotulos, c.rotulo())
		todas = append(todas, c.Data)
	}
	d.opcoes = append(d.opcoes, Alvo{Pags: todas})
	d.rotulos = append(d.rotulos, "Todas as listas de pagamento")
	return d
}

func (g *Grupo) decidirAlvo(cmd, resto string, hoje time.Time) decisao {
	todas := g.datas()
	switch {
	case cmd == "!temquepagar":
		sub := subDe(resto)
		if sub == "ajuda" || sub == "comandos" {
			return decisao{}
		}
		if sub == "" {
			if d, achou, erro := dataDe(resto, hoje); achou {
				if erro != "" {
					return decisao{erro: erro}
				}
				return decisao{alvo: Alvo{Pags: []string{d.Format(formatoData)}}}
			}
		}
		return g.decidirCobrancas(sub == "", hoje)
	case ehCobranca(cmd):
		return g.decidirCobrancas(false, hoje)
	case cmd == "!add" || cmd == "!remove":
		vol := Alvo{Vol: true, Datas: todas}
		if len(g.Pagamentos) == 0 {
			return decisao{alvo: vol}
		}
		d := decisao{opcoes: []Alvo{vol}, rotulos: []string{"Lista do vôlei (vale pra todos os voleis)"}}
		var datas []string
		for _, c := range g.Pagamentos {
			d.opcoes = append(d.opcoes, Alvo{Pags: []string{c.Data}})
			d.rotulos = append(d.rotulos, "Lista de "+strings.ToLower(c.rotulo()[:1])+c.rotulo()[1:])
			datas = append(datas, c.Data)
		}
		d.opcoes = append(d.opcoes, Alvo{Vol: true, Datas: todas, Pags: datas})
		if len(datas) == 1 {
			d.rotulos = append(d.rotulos, "As duas listas")
		} else {
			d.rotulos = append(d.rotulos, "Todas as listas")
		}
		return d
	case cmd == "!eu" || cmd == "!nao" || cmd == "!não":
		var confirmaveis []*Cobranca
		for _, c := range g.Pagamentos {
			if c.Confirmacao {
				confirmaveis = append(confirmaveis, c)
			}
		}
		if len(confirmaveis) == 0 && len(g.Votacoes) == 1 {
			break
		}
		var d decisao
		var datasCob []string
		for _, v := range g.Votacoes {
			d.opcoes = append(d.opcoes, Alvo{Vol: true, Datas: []string{v.Data}})
			d.rotulos = append(d.rotulos, g.rotuloVolei(v, hoje))
		}
		for _, c := range confirmaveis {
			d.opcoes = append(d.opcoes, Alvo{Pags: []string{c.Data}})
			d.rotulos = append(d.rotulos, c.rotulo())
			datasCob = append(datasCob, c.Data)
		}
		if len(g.Votacoes) > 1 {
			d.opcoes = append(d.opcoes, Alvo{Vol: true, Datas: todas})
			d.rotulos = append(d.rotulos, "Todos os voleis")
		}
		if len(confirmaveis) > 1 {
			d.opcoes = append(d.opcoes, Alvo{Pags: datasCob})
			d.rotulos = append(d.rotulos, "Todas as listas de pagamento")
		}
		if len(confirmaveis) > 0 {
			d.opcoes = append(d.opcoes, Alvo{Vol: true, Datas: todas, Pags: datasCob})
			d.rotulos = append(d.rotulos, "Tudo: vôlei e pagamento")
		}
		return d
	case porEvento(cmd, resto) && len(g.Votacoes) > 1:
		var d decisao
		for _, v := range g.Votacoes {
			d.opcoes = append(d.opcoes, Alvo{Vol: true, Datas: []string{v.Data}})
			d.rotulos = append(d.rotulos, g.rotuloVolei(v, hoje))
		}
		d.opcoes = append(d.opcoes, Alvo{Vol: true, Datas: todas})
		d.rotulos = append(d.rotulos, "Todos os voleis")
		return d
	}
	return decisao{alvo: Alvo{Vol: true, Datas: todas[:1]}}
}

func perguntaAlvoTexto(cmd string, rotulos []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "`%s` vale pra qual evento? Responde com o número:\n", cmd)
	for i, r := range rotulos {
		fmt.Fprintf(&b, "%d. %s\n", i+1, r)
	}
	fmt.Fprintf(&b, "%d. Cancelar", len(rotulos)+1)
	return b.String()
}
