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
	"• `!niver Fulano 26/11` — cadastra o de outra pessoa (vale um pedaço do nome)\n" +
	"• `!niver vini 26/11 luana 28/11` — vários de uma vez. Quem o bot não achar, ele pergunta se é pra adicionar\n" +
	"• `!niver` — mostra a lista, com 🔴 em quem ainda não cadastrou\n" +
	"• `!niver proximo` — mostra o próximo aniversário e quantos dias faltam\n" +
	"• `!niver remove Fulano` — apaga o aniversário de alguém (`!niver remove` sozinho apaga o seu)\n\n" +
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

// proxima é a próxima vez que o aniversário cai, contando hoje.
func (n Niver) proxima(hoje time.Time) time.Time {
	for ano := hoje.Year(); ; ano++ {
		dia := n.Dia
		if n.Dia == 29 && n.Mes == 2 && time.Date(ano, 2, 29, 0, 0, 0, 0, time.UTC).Day() != 29 {
			dia = 28
		}
		d := time.Date(ano, time.Month(n.Mes), dia, 0, 0, 0, 0, hoje.Location())
		if !d.Before(hoje) {
			return d
		}
	}
}

// ProximoNiver mostra quem faz o próximo aniversário (pode ser mais de uma
// pessoa no mesmo dia) e quantos dias faltam.
func (g *Grupo) ProximoNiver(todos []Membro, hoje time.Time) string {
	var quando time.Time
	var nomes []string
	for _, p := range g.pessoasNiver(todos) {
		if p.niver == nil {
			continue
		}
		d := p.niver.proxima(hoje)
		switch {
		case len(nomes) == 0 || d.Before(quando):
			quando, nomes = d, []string{nomeNiver(p)}
		case d.Equal(quando):
			nomes = append(nomes, nomeNiver(p))
		}
	}
	if len(nomes) == 0 {
		return "Ninguém cadastrou aniversário ainda. Manda `!niver 26/11` pra cadastrar o seu. 🎂"
	}
	sort.Slice(nomes, func(i, j int) bool { return simplifica(nomes[i]) < simplifica(nomes[j]) })
	quem := "*" + nomes[0] + "*"
	if len(nomes) > 1 {
		quem = "*" + strings.Join(nomes[:len(nomes)-1], "*, *") + "* e *" + nomes[len(nomes)-1] + "*"
	}
	dias := int(quando.Sub(hoje).Hours()/24 + 0.5)
	data := quando.Format(formatoDia)
	switch dias {
	case 0:
		return fmt.Sprintf("🥳 O próximo aniversário é *hoje* (%s): %s! Bora dar os parabéns! 🎉", data, quem)
	case 1:
		return fmt.Sprintf("🎂 O próximo aniversário é *amanhã* (%s): %s!", data, quem)
	}
	return fmt.Sprintf("🎂 O próximo aniversário é dia *%s*: %s. Faltam %d dias!", data, quem, dias)
}

// removerNiver apaga o aniversário de quem bate com a busca ou, sem busca,
// o de quem mandou.
func (g *Grupo) removerNiver(busca string, ids []string, todos []Membro) string {
	if busca == "" {
		i := g.niverDe(ids)
		if i < 0 {
			return "Você não tem aniversário cadastrado."
		}
		g.Nivers = append(g.Nivers[:i], g.Nivers[i+1:]...)
		return "🗑️ Apaguei o seu aniversário."
	}
	var linhas []linha
	for _, p := range g.pessoasNiver(todos) {
		if p.niver != nil {
			linhas = append(linhas, linha{ids: p.niver.IDs, nome: nomeNiver(p)})
		}
	}
	ln, erro, _ := buscar(linhas, busca)
	if erro != "" {
		return strings.Replace(erro, "Não achei ninguém", "Não achei aniversário de ninguém", 1)
	}
	i := g.niverDe(ln.ids)
	if i < 0 {
		return fmt.Sprintf("*%s* não tem aniversário cadastrado.", ln.nome)
	}
	g.Nivers = append(g.Nivers[:i], g.Nivers[i+1:]...)
	return fmt.Sprintf("🗑️ Apaguei o aniversário de *%s*.", ln.nome)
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
// Quem tem data mas saiu do grupo não aparece. O dono do bot (Proprio)
// entra: ele também faz aniversário.
func (g *Grupo) pessoasNiver(todos []Membro) []pessoaNiver {
	var out []pessoaNiver
	usados := map[int]bool{}
	for _, m := range g.Ajustar(todos) {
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
			marca := "🎂"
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

// itemNiver é um par nome + data de um !niver. ids vazio quer dizer que a
// pessoa não foi achada e o bot ainda vai perguntar se é pra adicionar.
type itemNiver struct {
	busca    string
	ids      []string
	nome     string
	dia, mes int
}

// lerItensNiver separa "vini 26/11 luana 28/11" em pares nome + data. Data sem
// nome antes é de quem mandou.
func lerItensNiver(resto string) ([]itemNiver, string) {
	var itens []itemNiver
	var nome []string
	for _, t := range strings.Fields(resto) {
		if !reData.MatchString(t) {
			nome = append(nome, t)
			continue
		}
		dia, mes, ok := lerNiver(t)
		if !ok {
			return nil, fmt.Sprintf("*%s* não é uma data que existe. Manda no formato dia/mês, tipo `!niver 26/11`.", t)
		}
		busca := normaliza(strings.TrimFunc(normaliza(strings.Join(nome, " ")), ehAspas))
		itens = append(itens, itemNiver{busca: busca, dia: dia, mes: mes})
		nome = nil
	}
	if len(nome) > 0 {
		sobra := normaliza(strings.TrimFunc(strings.Join(nome, " "), ehAspas))
		return nil, fmt.Sprintf("Faltou a data de *%s*. Manda `!niver 26/11` pro seu, `!niver Fulano 26/11` pro de outra pessoa ou `!niver Fulano 26/11 Ciclano 28/11` pra vários.", sobra)
	}
	return itens, ""
}

// comandoNiver trata o !niver. ids e nome são de quem mandou. Chamar com
// b.mu travado.
func (b *Bot) comandoNiver(chat string, ids []string, nome, resto string, todos []Membro, hoje time.Time) string {
	g := b.grupo(chat)
	campos := strings.Fields(resto)
	if len(campos) == 0 {
		return g.ListaNiver(todos, hoje)
	}
	switch strings.ToLower(campos[0]) {
	case "ajuda", "comandos":
		return ajudaNiver
	case "proximo", "próximo", "proximos", "próximos":
		if len(campos) == 1 {
			return g.ProximoNiver(todos, hoje)
		}
	case "remove", "remover", "apagar", "tirar":
		return g.removerNiver(normaliza(strings.TrimFunc(normaliza(strings.Join(campos[1:], " ")), ehAspas)), ids, todos)
	}
	itens, erro := lerItensNiver(resto)
	if erro != "" {
		return erro
	}
	var linhas []linha
	for _, p := range g.pessoasNiver(todos) {
		linhas = append(linhas, linha{ids: p.m.IDs, nome: nomeNiver(p)})
	}
	for i := range itens {
		it := &itens[i]
		if it.busca == "" {
			it.ids, it.nome = ids, nome
			continue
		}
		ln, erro, achou := buscar(linhas, it.busca)
		if achou && erro != "" {
			return erro
		}
		if achou {
			it.ids, it.nome = ln.ids, ln.nome
		}
	}
	p := &Pendente{chat: chat, ids: ids, cmd: "!niver", etapa: perguntaNiver, nivers: itens}
	return b.seguirNiver(p, g)
}

// seguirNiver pergunta sobre o próximo nome que não foi achado ou, se não
// sobrou nenhum, grava tudo.
func (b *Bot) seguirNiver(p *Pendente, g *Grupo) string {
	for _, it := range p.nivers {
		if len(it.ids) == 0 {
			b.guardar(p)
			return fmt.Sprintf("Não achei *%s* no grupo nem na lista de aniversários. Quer adicionar? Responde com o número:\n1. Sim, adicionar *%s* (%02d/%02d)\n2. Não, pular esse\n3. Cancelar tudo", it.busca, it.busca, it.dia, it.mes)
		}
	}
	b.esquecer(p)
	var feitos []itemNiver
	for _, it := range p.nivers {
		if it.nome == "" {
			continue // pulado
		}
		g.cadastrarNiver(it.ids, it.nome, it.dia, it.mes)
		feitos = append(feitos, it)
	}
	switch len(feitos) {
	case 0:
		return "Ok, não cadastrei ninguém. 👍"
	case 1:
		return fmt.Sprintf("🎂 Anotado: o aniversário de *%s* é dia *%02d/%02d*!", feitos[0].nome, feitos[0].dia, feitos[0].mes)
	}
	var s strings.Builder
	s.WriteString("🎂 Anotado!\n")
	for _, it := range feitos {
		fmt.Fprintf(&s, "\n• *%s* — %02d/%02d", it.nome, it.dia, it.mes)
	}
	return s.String()
}

// responderNiver trata o número da pergunta de adicionar alguém. Chamar com
// b.mu travado.
func (b *Bot) responderNiver(p *Pendente, g *Grupo, n int) string {
	i := 0
	for i < len(p.nivers) && len(p.nivers[i].ids) > 0 {
		i++
	}
	if i == len(p.nivers) {
		return b.seguirNiver(p, g)
	}
	it := &p.nivers[i]
	switch n {
	case 1:
		it.ids, it.nome = []string{idExtra(it.busca)}, it.busca
	case 2:
		it.ids, it.nome = []string{"pulado"}, ""
	case 3:
		b.esquecer(p)
		return cancelado
	default:
		return "Responde com 1, 2 ou 3."
	}
	return b.seguirNiver(p, g)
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
