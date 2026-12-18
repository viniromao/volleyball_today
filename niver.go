package main

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	waE2E "go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

// Niver é o aniversário de alguém do grupo. Quem está no grupo é guardado
// pelos IDs do WhatsApp; quem não está, por um ID de nome (idExtra).
type Niver struct {
	IDs  []string `json:"ids"`
	Nome string   `json:"nome"`
	Dia  int      `json:"dia"`
	Mes  int      `json:"mes"`
}

// AvisosNiver guarda o que já foi anunciado, pra não repetir depois de um
// restart: NiverMes é o mês ("2006-01") da lista do dia 1 e NiverDia o dia
// ("2006-01-02") dos parabéns.
type AvisosNiver struct {
	NiverMes string `json:"niverMes,omitempty"`
	NiverDia string `json:"niverDia,omitempty"`
}

// horaNiver é a hora em que saem a lista do mês e os parabéns.
const horaNiver = 9

var nomesMes = []string{"", "janeiro", "fevereiro", "março", "abril", "maio", "junho",
	"julho", "agosto", "setembro", "outubro", "novembro", "dezembro"}

const ajudaNiver = "🎂 *Aniversários*\n\n" +
	"• `!niver 26/11` — cadastra o seu aniversário\n" +
	"• `!niver Fulano 26/11` — cadastra o de outra pessoa (vale um pedaço do nome; quem não está no grupo entra só pelo nome)\n" +
	"• `!niver` — mostra a lista, com 🔴 em quem ainda não cadastrou\n\n" +
	"Todo dia 1 o bot lista os aniversariantes do mês, e no dia do aniversário dá os parabéns."

// lerNiver entende "26/11" como dia e mês, sem ano. 29/02 vale.
func lerNiver(s string) (dia, mes int, ok bool) {
	m := reData.FindStringSubmatch(s)
	if m == nil {
		return 0, 0, false
	}
	dia, _ = strconv.Atoi(m[1])
	mes, _ = strconv.Atoi(m[2])
	d := time.Date(2024, time.Month(mes), dia, 0, 0, 0, 0, time.UTC) // 2024 é bissexto
	if d.Day() != dia || int(d.Month()) != mes {
		return 0, 0, false
	}
	return dia, mes, true
}

func (n Niver) data() string {
	return fmt.Sprintf("%02d/%02d", n.Dia, n.Mes)
}

// eHoje diz se o aniversário cai em hoje. Quem nasceu em 29/02 comemora no
// 28/02 nos anos que não são bissextos.
func (n Niver) eHoje(hoje time.Time) bool {
	d, m := hoje.Day(), int(hoje.Month())
	if n.Dia == d && n.Mes == m {
		return true
	}
	bissexto := time.Date(hoje.Year(), 2, 29, 0, 0, 0, 0, time.UTC).Day() == 29
	return n.Dia == 29 && n.Mes == 2 && !bissexto && d == 28 && m == 2
}

func (g *Grupo) niverDe(ids []string) int {
	for i, n := range g.Nivers {
		if temAlgum(n.IDs, ids) {
			return i
		}
	}
	return -1
}

func (g *Grupo) cadastrarNiver(ids []string, nome string, dia, mes int) {
	if i := g.niverDe(ids); i >= 0 {
		g.Nivers[i] = Niver{IDs: ids, Nome: nome, Dia: dia, Mes: mes}
		return
	}
	g.Nivers = append(g.Nivers, Niver{IDs: ids, Nome: nome, Dia: dia, Mes: mes})
}

// pessoaNiver é uma linha da lista de aniversários: um membro do grupo (com
// ou sem data) ou alguém de fora cadastrado pelo nome.
type pessoaNiver struct {
	m     Membro
	niver *Niver
}

// pessoasNiver junta quem aparece na lista do vôlei (membros, sem os
// removidos, mais os incluídos à mão) e quem foi cadastrado só pelo nome.
// Quem tem data mas saiu do grupo não aparece.
func (g *Grupo) pessoasNiver(todos []Membro) []pessoaNiver {
	var out []pessoaNiver
	usados := map[int]bool{}
	for _, m := range g.Ajustar(todos) {
		if m.Proprio {
			continue
		}
		p := pessoaNiver{m: m}
		if i := g.niverDe(m.IDs); i >= 0 {
			p.niver = &g.Nivers[i]
			usados[i] = true
		}
		out = append(out, p)
	}
	for i := range g.Nivers {
		n := &g.Nivers[i]
		if usados[i] || len(n.IDs) == 0 || !strings.HasPrefix(n.IDs[0], prefixoExtra) {
			continue
		}
		out = append(out, pessoaNiver{m: Membro{IDs: n.IDs, Nome: n.Nome}, niver: n})
	}
	return out
}

func nomeNiver(p pessoaNiver) string {
	if p.m.Nome != "" && p.m.Nome != "Sem nome" {
		return p.m.Nome
	}
	if p.niver != nil && p.niver.Nome != "" {
		return p.niver.Nome
	}
	return p.m.Nome
}

// ListaNiver mostra os aniversários do ano em ordem, a partir do próximo, e
// no fim, com 🔴, quem ainda não cadastrou.
func (g *Grupo) ListaNiver(todos []Membro, hoje time.Time) string {
	var com, sem []pessoaNiver
	for _, p := range g.pessoasNiver(todos) {
		if p.niver != nil {
			com = append(com, p)
		} else {
			sem = append(sem, p)
		}
	}
	// ordem do ano começando por hoje: quem já fez aniversário vai pro fim.
	chave := func(n *Niver) int {
		k := n.Mes*100 + n.Dia
		if k < int(hoje.Month())*100+hoje.Day() && !n.eHoje(hoje) {
			k += 10000
		}
		return k
	}
	sort.SliceStable(com, func(i, j int) bool {
		a, b := chave(com[i].niver), chave(com[j].niver)
		if a != b {
			return a < b
		}
		return simplifica(nomeNiver(com[i])) < simplifica(nomeNiver(com[j]))
	})
	sort.SliceStable(sem, func(i, j int) bool {
		return simplifica(nomeNiver(sem[i])) < simplifica(nomeNiver(sem[j]))
	})

	var b strings.Builder
	b.WriteString("🎂 *Aniversários da galera*\n")
	if len(com) == 0 {
		b.WriteString("\nNinguém cadastrou ainda.\n")
	} else {
		b.WriteString("\n")
		for _, p := range com {
			marca := "🎈"
			if p.niver.eHoje(hoje) {
				marca = "🥳"
			}
			fmt.Fprintf(&b, "%s %s — %s\n", marca, p.niver.data(), nomeNiver(p))
		}
	}
	if len(sem) > 0 {
		fmt.Fprintf(&b, "\n*Sem data (%d):*\n", len(sem))
		for _, p := range sem {
			fmt.Fprintf(&b, "🔴 %s\n", nomeNiver(p))
		}
	}
	b.WriteString("\nCadastra o seu com `!niver 26/11` ou o de alguém com `!niver Fulano 26/11`.")
	return b.String()
}

// comandoNiver trata o !niver. ids e nome são de quem mandou.
func (g *Grupo) comandoNiver(resto string, ids []string, nome string, todos []Membro, hoje time.Time) string {
	campos := strings.Fields(resto)
	if len(campos) == 0 {
		return g.ListaNiver(todos, hoje)
	}
	switch strings.ToLower(campos[0]) {
	case "ajuda", "comandos":
		return ajudaNiver
	}
	ultimo := campos[len(campos)-1]
	dia, mes, ok := lerNiver(ultimo)
	if !ok {
		if reData.MatchString(ultimo) {
			return fmt.Sprintf("*%s* não é uma data que existe. Manda no formato dia/mês, tipo `!niver 26/11`.", ultimo)
		}
		return "Faltou a data. Manda `!niver 26/11` pro seu ou `!niver Fulano 26/11` pro de outra pessoa."
	}
	busca := strings.TrimFunc(normaliza(strings.Join(campos[:len(campos)-1], " ")), ehAspas)
	busca = normaliza(busca)
	if busca == "" {
		g.cadastrarNiver(ids, nome, dia, mes)
		return fmt.Sprintf("🎂 Anotado, %s: seu aniversário é dia *%02d/%02d*!", nome, dia, mes)
	}
	var linhas []linha
	for _, p := range g.pessoasNiver(todos) {
		linhas = append(linhas, linha{ids: p.m.IDs, nome: nomeNiver(p)})
	}
	ln, erro, achou := buscar(linhas, busca)
	if erro != "" && achou {
		return erro
	}
	if !achou {
		ln = linha{ids: []string{idExtra(busca)}, nome: busca}
	}
	g.cadastrarNiver(ln.ids, ln.nome, dia, mes)
	return fmt.Sprintf("🎂 Anotado: o aniversário de *%s* é dia *%02d/%02d*!", ln.nome, dia, mes)
}

// MensagemMes é a lista do dia 1 com quem faz aniversário no mês. Vazia se
// ninguém faz.
func (g *Grupo) MensagemMes(todos []Membro, hoje time.Time) string {
	var doMes []pessoaNiver
	for _, p := range g.pessoasNiver(todos) {
		if p.niver != nil && p.niver.Mes == int(hoje.Month()) {
			doMes = append(doMes, p)
		}
	}
	if len(doMes) == 0 {
		return ""
	}
	sort.SliceStable(doMes, func(i, j int) bool {
		if doMes[i].niver.Dia != doMes[j].niver.Dia {
			return doMes[i].niver.Dia < doMes[j].niver.Dia
		}
		return simplifica(nomeNiver(doMes[i])) < simplifica(nomeNiver(doMes[j]))
	})
	var b strings.Builder
	fmt.Fprintf(&b, "🎉 *Aniversariantes de %s*\n\n", nomesMes[hoje.Month()])
	for _, p := range doMes {
		fmt.Fprintf(&b, "🎂 %s — %s\n", p.niver.data(), nomeNiver(p))
	}
	b.WriteString("\nJá separa o abraço! 🥳")
	return b.String()
}

// Parabens é a mensagem do dia do aniversário, com @ pra quem está no grupo.
func (g *Grupo) Parabens(todos []Membro, hoje time.Time) (string, []string) {
	var nomes, jids []string
	for _, p := range g.pessoasNiver(todos) {
		if p.niver == nil || !p.niver.eHoje(hoje) {
			continue
		}
		if !p.m.JID.IsEmpty() {
			nomes = append(nomes, "@"+p.m.JID.User)
			jids = append(jids, p.m.JID.String())
		} else {
			nomes = append(nomes, "*"+nomeNiver(p)+"*")
		}
	}
	if len(nomes) == 0 {
		return "", nil
	}
	quem := nomes[0]
	if len(nomes) > 1 {
		quem = strings.Join(nomes[:len(nomes)-1], ", ") + " e " + nomes[len(nomes)-1]
	}
	texto := fmt.Sprintf("🎉🎂 *Hoje é dia de festa!*\n\nParabéns, %s! 🥳\nQue o novo ano venha cheio de saúde, alegria e muitos pontos de saque! 🏐✨", quem)
	return texto, jids
}

// aniversarios confere de tempos em tempos se já é hora de mandar a lista do
// mês (dia 1) ou os parabéns do dia. Cada um sai uma vez só por grupo.
func (b *Bot) aniversarios() {
	for {
		b.aniversariosAgora()
		time.Sleep(time.Minute)
	}
}

func (b *Bot) aniversariosAgora() {
	if !b.cli.IsConnected() {
		return
	}
	agora := time.Now().In(b.fuso)
	if agora.Hour() < horaNiver {
		return
	}
	hoje := b.hoje()
	mes, dia := hoje.Format("2006-01"), hoje.Format(formatoData)

	b.mu.Lock()
	var chats []string
	for chat, g := range b.grupos {
		if len(g.Nivers) == 0 {
			continue
		}
		if g.NiverDia != dia || (hoje.Day() == 1 && g.NiverMes != mes) {
			chats = append(chats, chat)
		}
	}
	b.mu.Unlock()

	ctx := context.Background()
	for _, chat := range chats {
		jid, err := types.ParseJID(chat)
		if err != nil {
			continue
		}
		info, err := b.cli.GetGroupInfo(ctx, jid)
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro ao buscar o grupo pros aniversários:", err)
			continue
		}
		todos, _ := b.membros(ctx, info.Participants)

		b.mu.Lock()
		g := b.grupos[chat]
		var lista, parabens string
		var marcados []string
		if hoje.Day() == 1 && g.NiverMes != mes {
			g.NiverMes = mes
			lista = g.MensagemMes(todos, hoje)
		}
		if g.NiverDia != dia {
			g.NiverDia = dia
			parabens, marcados = g.Parabens(todos, hoje)
		}
		if err := b.Salvar(); err != nil {
			fmt.Fprintln(os.Stderr, "erro ao salvar:", err)
		}
		b.mu.Unlock()

		if lista != "" {
			b.responder(jid, lista)
		}
		if parabens != "" {
			_, err := b.cli.SendMessage(ctx, jid, &waE2E.Message{
				ExtendedTextMessage: &waE2E.ExtendedTextMessage{
					Text:        proto.String(parabens),
					ContextInfo: &waE2E.ContextInfo{MentionedJID: marcados},
				},
			})
			if err != nil {
				fmt.Fprintln(os.Stderr, "erro ao mandar os parabéns:", err)
			}
		}
	}
}
