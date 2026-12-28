package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	qrterminal "github.com/mdp/qrterminal/v3"
	"go.mau.fi/whatsmeow"
	waE2E "go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
	"google.golang.org/protobuf/proto"
	_ "modernc.org/sqlite"
	_ "time/tzdata"
)

const janelaEdicao = 14 * time.Minute

type Bot struct {
	cli    *whatsmeow.Client
	mu     sync.Mutex
	grupos map[string]*Grupo
	dir    string
	fuso   *time.Location
	inicio time.Time

	lat, lon   string
	cacheClima map[string]cachePrevisao

	pendentes []*Pendente
	ovos      map[string]*ovosDoGrupo
}

func main() {
	dir := os.Getenv("VOLEI_DATA")
	if dir == "" {
		dir = "dados"
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fatal(err)
	}

	nomeFuso := os.Getenv("VOLEI_TZ")
	if nomeFuso == "" {
		nomeFuso = "America/Sao_Paulo"
	}
	fuso, err := time.LoadLocation(nomeFuso)
	if err != nil {
		fatal(err)
	}

	ctx := context.Background()
	dsn := "file:" + filepath.Join(dir, "sessao.db") + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(10000)&_pragma=journal_mode(WAL)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		fatal(err)
	}
	db.SetMaxOpenConns(1)

	nivel := os.Getenv("VOLEI_LOG")
	if nivel == "" {
		nivel = "WARN"
	}
	container := sqlstore.NewWithDB(db, "sqlite", waLog.Stdout("DB", nivel, true))
	if err := container.Upgrade(ctx); err != nil {
		fatal(err)
	}
	device, err := container.GetFirstDevice(ctx)
	if err != nil {
		fatal(err)
	}

	bot := &Bot{
		grupos: map[string]*Grupo{},
		dir:    dir,
		fuso:   fuso,
		inicio: time.Now(),
		lat:    envOu("VOLEI_LAT", latPadrao),
		lon:    envOu("VOLEI_LON", lonPadrao),
	}
	if err := bot.Carregar(); err != nil {
		fatal(err)
	}

	bot.cli = whatsmeow.NewClient(device, waLog.Stdout("WA", nivel, true))
	bot.cli.AddEventHandler(bot.handler)

	if bot.cli.Store.ID == nil {
		qrChan, err := bot.cli.GetQRChannel(ctx)
		if err != nil {
			fatal(err)
		}
		if err := bot.cli.Connect(); err != nil {
			fatal(err)
		}
		for evt := range qrChan {
			switch evt.Event {
			case "code":
				fmt.Println("\n📱 WhatsApp > Aparelhos conectados > Conectar aparelho\nEscaneia esse QR:")
				qrterminal.GenerateHalfBlock(evt.Code, qrterminal.L, os.Stdout)
			case "success":
				fmt.Println("✅ Conectado!")
			default:
				fmt.Println("QR:", evt.Event)
			}
		}
	} else if err := bot.cli.Connect(); err != nil {
		fatal(err)
	}

	go bot.lembrar()
	go bot.avisarClima()
	go bot.aniversarios()

	fmt.Println("🏐 bot do vôlei de hoje no ar. manda !volei no grupo. ctrl+c pra sair.")
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	<-c
	bot.cli.Disconnect()
}

func envOu(nome, padrao string) string {
	if v := os.Getenv(nome); v != "" {
		return v
	}
	return padrao
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "erro:", err)
	os.Exit(1)
}

func (b *Bot) handler(raw any) {
	switch evt := raw.(type) {
	case *events.Message:
		b.aoReceber(evt)
	case *events.Connected:
		fmt.Println("conectado ao whatsapp")
	case *events.LoggedOut:
		fmt.Println("sessão encerrada no celular. apague dados/sessao.db e escaneie o QR de novo.")
		os.Exit(1)
	}
}

func desembrulha(msg *waE2E.Message) *waE2E.Message {
	for i := 0; i < 4 && msg != nil; i++ {
		switch {
		case msg.GetEphemeralMessage().GetMessage() != nil:
			msg = msg.GetEphemeralMessage().GetMessage()
		case msg.GetViewOnceMessage().GetMessage() != nil:
			msg = msg.GetViewOnceMessage().GetMessage()
		case msg.GetViewOnceMessageV2().GetMessage() != nil:
			msg = msg.GetViewOnceMessageV2().GetMessage()
		default:
			return msg
		}
	}
	return msg
}

func textoDe(msg *waE2E.Message) string {
	if msg == nil {
		return ""
	}
	if c := msg.GetConversation(); c != "" {
		return c
	}
	if e := msg.GetExtendedTextMessage(); e != nil {
		return e.GetText()
	}
	return ""
}

func (b *Bot) hoje() time.Time {
	agora := time.Now().In(b.fuso)
	return time.Date(agora.Year(), agora.Month(), agora.Day(), 0, 0, 0, 0, b.fuso)
}

func (b *Bot) grupo(chat string) *Grupo {
	g, ok := b.grupos[chat]
	if !ok {
		g = &Grupo{}
		b.grupos[chat] = g
	}
	return g
}

func (b *Bot) aoReceber(evt *events.Message) {
	if evt.Info.Timestamp.Before(b.inicio) {
		return
	}
	msg := desembrulha(evt.Message)
	texto := normalizaComando(strings.TrimSpace(textoDe(msg)))
	campos := strings.Fields(texto)
	if len(campos) == 0 {
		return
	}
	cmd := strings.ToLower(campos[0])
	remetente := usuarios(evt.Info.Sender, evt.Info.SenderAlt)
	resposta := 0
	ovo := simplifica(cmd)
	switch cmd {
	case "!eu", "!nao", "!não", "!volei", "!vôlei", "!abortarmissao", "!abortarmissão", "!add", "!remove", "!talvez", "!temquepagar", "!paguei", "!naopaguei", "!nãopaguei", "!vou", "!naovou", "!ajustado", "!clima", "!tempo", "!niver":
	default:
		if ehOvo(ovo) {
			break
		}
		n, err := strconv.Atoi(texto)
		if err != nil || n <= 0 || strconv.Itoa(n) != texto {
			return
		}
		b.mu.Lock()
		esperando := b.pendenteDe(evt.Info.Chat.String(), remetente) != nil
		b.mu.Unlock()
		if !esperando {
			return
		}
		resposta = n
	}
	resto := strings.TrimSpace(texto[len(campos[0]):])

	chat := evt.Info.Chat
	if chat.Server != types.GroupServer {
		b.responder(chat, "Isso só funciona dentro do grupo. 🏐")
		return
	}

	if ehOvo(ovo) {
		b.mandarOvo(chat, ovo, resto)
		return
	}

	if cmd == "!clima" {
		b.responder(chat, mensagemClimaSP)
		return
	}

	if cmd == "!tempo" {
		b.climaSobDemanda(chat)
		return
	}

	ctx := context.Background()
	info, err := b.cli.GetGroupInfo(ctx, chat)
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro ao buscar o grupo:", err)
		b.responder(chat, "⚠️ Não consegui ver quem está no grupo agora, tenta de novo daqui a pouco.")
		return
	}
	todos, eu := b.membros(ctx, info.Participants)
	nome := evt.Info.PushName
	if nome == "" {
		nome = b.nomeDe(ctx, evt.Info.Sender, evt.Info.SenderAlt)
	}

	if resposta > 0 {
		b.mu.Lock()
		if p := b.pendenteDe(chat.String(), remetente); p != nil && p.etapa == perguntaNiver {
			texto := b.responderNiver(p, b.grupo(chat.String()), resposta)
			if err := b.Salvar(); err != nil {
				fmt.Fprintln(os.Stderr, "erro ao salvar:", err)
			}
			b.mu.Unlock()
			b.responder(chat, texto)
			return
		}
		b.mu.Unlock()
	}
	if cmd == "!niver" {
		b.mu.Lock()
		texto := b.comandoNiver(chat.String(), idsDoRemetente(evt.Info, info.Participants), nome, resto, todos, b.hoje())
		if err := b.Salvar(); err != nil {
			fmt.Fprintln(os.Stderr, "erro ao salvar:", err)
		}
		b.mu.Unlock()
		b.responder(chat, texto)
		return
	}

	b.mu.Lock()
	g := b.grupo(chat.String())
	hoje := b.hoje()
	g.Vigentes(hoje)
	var pendente *Pendente
	var escolhido *Alvo
	if resposta > 0 {
		pendente = b.pendenteDe(chat.String(), remetente)
		if pendente != nil && pendente.etapa == perguntaAlvo {
			n := resposta
			total := len(pendente.opcoes)
			switch {
			case n >= 1 && n <= total:
				escolhido = &pendente.opcoes[n-1]
				cmd, resto, resposta = pendente.cmd, pendente.texto, 0
				b.esquecer(pendente)
				pendente = nil
			case n == total+1:
				b.esquecer(pendente)
				b.mu.Unlock()
				b.responder(chat, cancelado)
				return
			default:
				b.mu.Unlock()
				b.responder(chat, fmt.Sprintf("Responde com um número de 1 a %d.", total+1))
				return
			}
		}
	}
	var alvo Alvo
	if resposta > 0 {
		if pendente != nil {
			alvo = pendente.alvo
		}
	} else {
		if antiga := b.pendenteDe(chat.String(), remetente); antiga != nil {
			b.esquecer(antiga)
		}
		if escolhido != nil {
			alvo = *escolhido
		} else {
			d := g.decidirAlvo(cmd, resto, hoje)
			if d.erro != "" {
				b.mu.Unlock()
				b.responder(chat, d.erro)
				return
			}
			if len(d.opcoes) > 0 {
				b.guardar(&Pendente{chat: chat.String(), ids: remetente, cmd: cmd, texto: resto, etapa: perguntaAlvo, opcoes: d.opcoes})
				b.mu.Unlock()
				b.responder(chat, perguntaAlvoTexto(cmd, d.rotulos))
				return
			}
			alvo = d.alvo
		}
	}
	novas := map[*Cobranca]bool{}
	if cmd == "!temquepagar" {
		for _, data := range alvo.Pags {
			if g.Cobranca(data) == nil {
				if dia, err := time.ParseInLocation(formatoData, data, hoje.Location()); err == nil {
					c, _ := g.CobrancaDoDia(dia)
					novas[c] = true
				}
			}
		}
	}
	l := g.lista(alvo, todos)
	vs := g.voleisDe(alvo)
	cs := g.cobrancasDe(alvo)
	var cobPub []*Cobranca
	cobEspecifico := false
	var aviso string
	publica := true
	abortou := cmd == "!abortarmissao" || cmd == "!abortarmissão"
	var abortadas []*Votacao
	switch {
	case resposta > 0:
		switch p := pendente; {
		case p == nil:
			publica = false
		case p.pag && len(cs) == 0:
			b.esquecer(p)
			aviso, publica = semListaDePagamento, false
		default:
			aviso, publica = b.responderPergunta(p, l, resposta)
		}
	case abortou:
		hojeData := hoje.Format(formatoData)
		for _, x := range vs {
			abortadas = append(abortadas, x)
			if x.Data == hojeData {
				x.Nome = ""
				x.Zerar()
				x.MarcarHora("")
			} else {
				g.Remover(x)
			}
		}
	case ehCobranca(cmd) && len(cs) == 0 && !ajudaCobranca(cmd, resto):
		aviso, publica = semListaDePagamento, false
	case comNome(cmd) && resto != "":
		aviso, publica = b.iniciar(chat.String(), remetente, cmd, resto, l)
	case cmd == "!add" || cmd == "!remove":
		aviso, publica = pedirNome(cmd), false
	case cmd == "!volei" || cmd == "!vôlei":
		campos := strings.Fields(resto)
		if len(campos) == 0 {
			vs = []*Votacao{g.DoDia(hoje)}
			break
		}
		hora, erro, temHora := LerHora(campos[len(campos)-1])
		if erro != "" {
			aviso, publica = erro, false
			break
		}
		if temHora {
			campos = campos[:len(campos)-1]
			if len(campos) == 0 {
				for _, x := range vs {
					x.MarcarHora(hora)
				}
				break
			}
		}
		if dia, erro, ok := LerData(campos[len(campos)-1], hoje); ok {
			if erro != "" {
				aviso, publica = erro, false
				break
			}
			nome := strings.TrimFunc(normaliza(strings.Join(campos[:len(campos)-1], " ")), ehAspas)
			x := g.DoDia(dia)
			x.Nome = normaliza(nome)
			if temHora {
				x.MarcarHora(hora)
			}
			vs = []*Votacao{x}
			break
		}
		switch strings.ToLower(campos[0]) {
		case "semhora", "semhorario", "semhorário":
			for _, x := range vs {
				x.MarcarHora("")
			}
		case "zerar":
			for _, x := range vs {
				x.Zerar()
			}
		case "config":
			aviso, publica = g.Elenco.Config("do Volei", "!add", "!remove"), false
		case "ajuda", "comandos":
			aviso, publica = mensagemAjuda, false
		default:
			nome := normaliza(strings.TrimFunc(normaliza(strings.Join(campos, " ")), ehAspas))
			for _, x := range vs {
				x.Nome = nome
				if temHora {
					x.MarcarHora(hora)
				}
			}
		}
	case cmd == "!temquepagar":
		aviso, cobPub = b.comandoCobranca(chat.String(), remetente, resto, l, g, cs, hoje, novas)
		cobEspecifico, publica = true, len(cobPub) > 0
	case cmd == "!paguei" || cmd == "!naopaguei" || cmd == "!nãopaguei" || cmd == "!vou" || cmd == "!naovou" || cmd == "!ajustado":
		ids := idsDoRemetente(evt.Info, info.Participants)
		var avisos []string
		for _, c := range cs {
			var erro string
			switch cmd {
			case "!paguei":
				erro = c.Pagar(ids, nome)
			case "!naopaguei", "!nãopaguei":
				c.Despagar(ids)
			case "!vou":
				erro = c.Confirmar(ids, nome)
			case "!naovou":
				erro = c.Desconfirmar(ids)
			case "!ajustado":
				erro = c.Ajustar(ids)
			}
			if erro != "" {
				avisos = append(avisos, prefixoCobranca(cs, c, erro))
			} else {
				cobPub = append(cobPub, c)
			}
		}
		aviso = strings.Join(avisos, "\n")
		cobEspecifico, publica = true, len(cobPub) > 0
	default:
		r := Vai
		switch cmd {
		case "!nao", "!não":
			r = NaoVai
		case "!talvez":
			r = Talvez
		}
		ids := idsDoRemetente(evt.Info, info.Participants)
		for _, x := range vs {
			x.Marcar(ids, nome, r)
		}
		if len(cs) > 0 {
			var avisos []string
			for _, c := range cs {
				var erro string
				if r == Vai {
					erro = c.Confirmar(ids, nome)
				} else {
					erro = c.Desconfirmar(ids)
				}
				if erro != "" {
					avisos = append(avisos, prefixoCobranca(cs, c, erro))
				} else {
					cobPub = append(cobPub, c)
				}
			}
			aviso = strings.Join(avisos, "\n")
			cobEspecifico = true
			if len(vs) == 0 && len(cobPub) == 0 {
				publica = false
			}
		}
	}
	membros := l.membros
	membrosDe := map[*Cobranca][]Membro{}
	for _, x := range append([]*Lista{l}, l.outras...) {
		if x.c != nil {
			membrosDe[x.c] = x.membros
		}
	}
	type publicacao struct {
		saida, chamada string
		hist           *Historico
	}
	var pubs []publicacao
	if publica {
		switch {
		case abortou:
			for _, x := range abortadas {
				pubs = append(pubs, publicacao{mensagemAbortada, "*Missão abortada*", &x.Historico})
			}
		default:
			if alvo.Vol {
				for _, x := range vs {
					pubs = append(pubs, publicacao{x.Render(membros, hoje), x.Chamada(), &x.Historico})
				}
			}
			publicar := cs
			if cobEspecifico {
				publicar = cobPub
			}
			for _, c := range publicar {
				if g.temCobranca(c) {
					pubs = append(pubs, publicacao{c.Render(membrosDe[c], hoje), c.Chamada(), &c.Historico})
				}
			}
		}
	}
	if len(pubs) == 0 {
		if err := b.Salvar(); err != nil {
			fmt.Fprintln(os.Stderr, "erro ao salvar:", err)
		}
	}
	b.mu.Unlock()

	if aviso != "" {
		b.responder(chat, aviso)
	}
	for _, p := range pubs {
		b.publicar(ctx, chat, eu, p.hist, p.saida, p.chamada)
	}
	if len(pubs) > 0 && (cmd == "!volei" || cmd == "!vôlei") {
		b.lembrarAgora()
	}
}

const semListaDePagamento = "Não tem lista de pagamento. Manda `!temquepagar` (ou `!temquepagar 82,20`) pra criar."

func prefixoCobranca(cs []*Cobranca, c *Cobranca, texto string) string {
	if len(cs) > 1 {
		return "*" + c.rotulo() + "*: " + texto
	}
	return texto
}

func ajudaCobranca(cmd, resto string) bool {
	if cmd != "!temquepagar" {
		return false
	}
	sub := subDe(resto)
	return sub == "ajuda" || sub == "comandos"
}

// comandoCobranca trata o que vem depois de !temquepagar nas listas de
// pagamento cs: configurar (título, data, valor, Pix), mexer em quem está nelas
// (add/remove), zerar, fechar, config e ajuda. novas são as listas que esse
// comando acabou de criar. Devolve o aviso e as listas que devem ser mostradas
// de novo. Chamar com b.mu travado.
func (b *Bot) comandoCobranca(chat string, ids []string, resto string, l *Lista, g *Grupo, cs []*Cobranca, hoje time.Time, novas map[*Cobranca]bool) (string, []*Cobranca) {
	campos := strings.Fields(resto)
	sub, args := "", ""
	if len(campos) > 0 {
		sub = strings.ToLower(campos[0])
		args = strings.TrimSpace(resto[len(campos[0]):])
	}
	desfazNovas := func() {
		for _, c := range cs {
			if novas[c] {
				g.RemoverCobranca(c)
			}
		}
	}
	switch sub {
	case "ajuda", "comandos":
		return mensagemAjuda, nil
	case "":
		var avisos []string
		var pub []*Cobranca
		for _, c := range cs {
			if novas[c] {
				pub = append(pub, c)
				continue
			}
			if erro := c.Iniciar(); erro != "" {
				avisos = append(avisos, prefixoCobranca(cs, c, erro))
			} else {
				pub = append(pub, c)
			}
		}
		return strings.Join(avisos, "\n"), pub
	case "add", "adicionar", "remove", "remover":
		cmd := cmdPagAdd
		if strings.HasPrefix(sub, "rem") {
			cmd = cmdPagRemove
		}
		if args == "" {
			return pedirNome("!temquepagar " + sub), nil
		}
		aviso, publica := b.iniciar(chat, ids, cmd, args, l)
		if publica {
			return aviso, cs
		}
		return aviso, nil
	case "zerar":
		for _, c := range cs {
			c.Zerar()
		}
		return "", cs
	case "fechar", "encerrar":
		for _, c := range cs {
			g.RemoverCobranca(c)
		}
		if len(cs) > 1 {
			return "Listas de pagamento encerradas. ✅ Manda `!temquepagar` pra criar outra.", nil
		}
		return "Lista de pagamento encerrada. ✅ Manda `!temquepagar` pra criar outra.", nil
	case "config":
		var partes []string
		for _, c := range cs {
			partes = append(partes, prefixoCobranca(cs, c, c.Elenco.Config("do Pagamento", "!temquepagar add", "!temquepagar remove")))
		}
		desfazNovas()
		return strings.Join(partes, "\n\n"), nil
	}
	var avisos []string
	var pub []*Cobranca
	for _, c := range cs {
		if erro := c.Configurar(resto, hoje); erro != "" {
			avisos = append(avisos, prefixoCobranca(cs, c, erro))
			if novas[c] {
				g.RemoverCobranca(c)
			}
		} else {
			pub = append(pub, c)
		}
	}
	return strings.Join(avisos, "\n"), pub
}

func (b *Bot) publicar(ctx context.Context, chat, eu types.JID, h *Historico, texto, chamada string) {
	resp, err := b.cli.SendMessage(ctx, chat, &waE2E.Message{
		ExtendedTextMessage: &waE2E.ExtendedTextMessage{Text: proto.String(texto)},
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro ao enviar:", err)
	}

	b.mu.Lock()
	var antigas []string
	var numero int
	if err == nil {
		antigas, numero = h.Registrar(resp.ID, time.Now(), time.Now().Add(-janelaEdicao))
	}
	if err := b.Salvar(); err != nil {
		fmt.Fprintln(os.Stderr, "erro ao salvar:", err)
	}
	b.mu.Unlock()

	if len(antigas) == 0 {
		return
	}
	hora := time.Now().In(b.fuso).Format("15:04")
	aponta := &waE2E.ExtendedTextMessage{
		Text: proto.String(fmt.Sprintf("⬇️ %s mais abaixo — #%d às %s.", chamada, numero, hora)),
	}
	if !eu.IsEmpty() {
		aponta.ContextInfo = &waE2E.ContextInfo{
			StanzaID:      proto.String(resp.ID),
			Participant:   proto.String(eu.String()),
			QuotedMessage: &waE2E.Message{Conversation: proto.String(texto)},
		}
	}
	for _, id := range antigas {
		edit := b.cli.BuildEdit(chat, id, &waE2E.Message{ExtendedTextMessage: aponta})
		if _, err := b.cli.SendMessage(ctx, chat, edit); err != nil {
			fmt.Fprintln(os.Stderr, "erro ao editar:", err)
		}
	}
}

const antecedencia = 2 * time.Hour

// lembrar confere de tempos em tempos se algum evento com horário começa
// daqui a 2h e marca quem ainda não respondeu. Cada horário lembra uma vez só.
func (b *Bot) lembrar() {
	for {
		b.lembrarAgora()
		time.Sleep(30 * time.Second)
	}
}

func (b *Bot) lembrarAgora() {
	if !b.cli.IsConnected() {
		return
	}
	agora := time.Now()
	b.mu.Lock()
	type lembreteDevido struct {
		chat string
		v    *Votacao
	}
	var pendentes []lembreteDevido
	for chat, g := range b.grupos {
		for _, v := range g.Votacoes {
			inicio, ok := v.Inicio(b.fuso)
			if ok && !v.Lembrado && !agora.Before(inicio.Add(-antecedencia)) && agora.Before(inicio) {
				pendentes = append(pendentes, lembreteDevido{chat, v})
			}
		}
	}
	b.mu.Unlock()

	ctx := context.Background()
	for _, devido := range pendentes {
		chat, v := devido.chat, devido.v
		jid, err := types.ParseJID(chat)
		if err != nil {
			continue
		}
		info, err := b.cli.GetGroupInfo(ctx, jid)
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro ao buscar o grupo pro lembrete:", err)
			continue
		}
		todos, _ := b.membros(ctx, info.Participants)

		b.mu.Lock()
		g := b.grupos[chat]
		if !g.tem(v) || v.Lembrado {
			b.mu.Unlock()
			continue
		}
		v.Lembrado = true
		faltam := v.SemResposta(g.Ajustar(todos))
		var texto string
		var marcados []string
		if len(faltam) > 0 {
			texto, marcados = v.Lembrete(faltam)
		}
		if err := b.Salvar(); err != nil {
			fmt.Fprintln(os.Stderr, "erro ao salvar:", err)
		}
		b.mu.Unlock()

		if texto == "" {
			continue
		}
		_, err = b.cli.SendMessage(ctx, jid, &waE2E.Message{
			ExtendedTextMessage: &waE2E.ExtendedTextMessage{
				Text:        proto.String(texto),
				ContextInfo: &waE2E.ContextInfo{MentionedJID: marcados},
			},
		})
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro ao mandar lembrete:", err)
		}
	}
}

func (b *Bot) membros(ctx context.Context, participantes []types.GroupParticipant) ([]Membro, types.JID) {
	var proprios []string
	if id := b.cli.Store.ID; id != nil {
		proprios = append(proprios, id.User)
	}
	if lid := b.cli.Store.LID; !lid.IsEmpty() {
		proprios = append(proprios, lid.User)
	}

	var eu types.JID
	var out []Membro
	for _, p := range participantes {
		ids := usuarios(p.JID, p.LID, p.PhoneNumber)
		m := Membro{IDs: ids, Nome: b.nomeDe(ctx, p.JID, p.PhoneNumber, p.LID), JID: p.JID.ToNonAD()}
		if temAlgum(ids, proprios) {
			m.Proprio = true
			eu = p.JID.ToNonAD()
			// o WhatsApp não costuma guardar o próprio contato: usa o nome do perfil.
			if nome := strings.TrimSpace(b.cli.Store.PushName); nome != "" && (m.Nome == "Sem nome" || strings.HasPrefix(m.Nome, "+")) {
				m.Nome = nome
			}
		}
		out = append(out, m)
	}
	return out, eu
}

func (b *Bot) nomeDe(ctx context.Context, jids ...types.JID) string {
	var redigido string
	for _, j := range jids {
		if j.IsEmpty() {
			continue
		}
		c, err := b.cli.Store.Contacts.GetContact(ctx, j.ToNonAD())
		if err != nil || !c.Found {
			continue
		}
		for _, n := range []string{c.PushName, c.FullName, c.FirstName, c.BusinessName} {
			if n = strings.TrimSpace(n); n != "" {
				return n
			}
		}
		if redigido == "" {
			redigido = c.RedactedPhone
		}
	}
	for _, j := range jids {
		if j.Server == types.DefaultUserServer {
			return "+" + j.User
		}
	}
	if redigido != "" {
		return redigido
	}
	return "Sem nome"
}

func idsDoRemetente(info types.MessageInfo, participantes []types.GroupParticipant) []string {
	ids := usuarios(info.Sender, info.SenderAlt)
	for _, p := range participantes {
		if temAlgum(usuarios(p.JID, p.LID, p.PhoneNumber), ids) {
			return usuarios(info.Sender, info.SenderAlt, p.JID, p.LID, p.PhoneNumber)
		}
	}
	return ids
}

func usuarios(jids ...types.JID) []string {
	var out []string
	for _, j := range jids {
		if j.User != "" && !contem(out, j.User) {
			out = append(out, j.User)
		}
	}
	return out
}

func (b *Bot) responder(chat types.JID, texto string) {
	_, err := b.cli.SendMessage(context.Background(), chat, &waE2E.Message{
		Conversation: proto.String(texto),
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro ao enviar:", err)
	}
}

// normalizaComando aceita variações do !eu: "eu"/"EU" sozinho (sem !) e "! eu"
// (com espaço depois do !), que viram "!eu" (o resto da mensagem é preservado).
func normalizaComando(texto string) string {
	if strings.EqualFold(texto, "eu") {
		return "!eu"
	}
	if strings.HasPrefix(texto, "!") {
		if resto := strings.TrimSpace(texto[1:]); resto != texto[1:] && resto != "" {
			return "!" + resto
		}
	}
	return texto
}
