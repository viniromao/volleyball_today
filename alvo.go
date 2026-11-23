package main

import (
	"fmt"
	"strings"
	"time"
)

type Alvo struct {
	Vol   bool
	Datas []string
	Pag   bool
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
	l := listaDe(g, vs[0], todos, false)
	if len(vs) > 1 {
		l.vs = vs
		l.r = todosVoleis(vs)
	}
	return l
}

func (g *Grupo) lista(a Alvo, todos []Membro) *Lista {
	var l *Lista
	if vs := g.voleisDe(a); a.Vol && len(vs) > 0 {
		l = listaDeAlvo(g, vs, todos)
		if a.Pag && g.Pagamento != nil {
			l.outra = listaDe(g, nil, todos, true)
		}
	} else {
		l = listaDe(g, nil, todos, true)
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
	case "semhora", "semhorario", "semhorário", "zerar":
		return true
	}
	return false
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

func (g *Grupo) decidirAlvo(cmd, resto string, hoje time.Time) (Alvo, []Alvo, []string) {
	todas := g.datas()
	switch {
	case ehCobranca(cmd):
		return Alvo{Pag: true}, nil, nil
	case cmd == "!add" || cmd == "!remove":
		vol := Alvo{Vol: true, Datas: todas}
		if g.Pagamento == nil {
			return vol, nil, nil
		}
		return Alvo{}, []Alvo{vol, {Pag: true}, {Vol: true, Datas: todas, Pag: true}},
			[]string{"Lista do vôlei (vale pra todos os voleis)", "Lista de pagamento", "As duas listas"}
	case porEvento(cmd, resto) && len(g.Votacoes) > 1:
		var opcoes []Alvo
		var rotulos []string
		for _, v := range g.Votacoes {
			opcoes = append(opcoes, Alvo{Vol: true, Datas: []string{v.Data}})
			rotulos = append(rotulos, g.rotuloVolei(v, hoje))
		}
		opcoes = append(opcoes, Alvo{Vol: true, Datas: todas})
		rotulos = append(rotulos, "Todos os voleis")
		return Alvo{}, opcoes, rotulos
	}
	return Alvo{Vol: true, Datas: todas[:1]}, nil, nil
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
