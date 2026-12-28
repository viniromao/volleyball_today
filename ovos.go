package main

import (
	"math/rand/v2"
	"strings"
	"time"

	"go.mau.fi/whatsmeow/types"
)

const (
	intervaloOvos = 3 * time.Second
	pausaVar      = 4 * time.Second
	semGenteOvo   = "🦗 Ninguém confirmou ainda, não tenho de quem falar mal. Manda `!eu`."
	soUmOvo       = "🧍 Só *{a}* confirmou. Dupla de um não dá."
)

var frasesOvos = map[string][]string{
	"!bola":     {"🏐 Todo mundo achou que alguém ia levar."},
	"!atrasado": {"🚗 \"Tô chegando\" (ainda nem saiu do banho)"},
	"!rede":     {"🕸️ Encostou. Eu vi. Todo mundo viu."},
	"!juiz":     {"👨‍⚖️ Foi dentro. Não, foi fora. Volta o ponto."},
	"!ace":      {"🎯 Foi ace ou ninguém quis ir na bola?"},
	"!futebol":  {"⚽ Grupo errado, amigo."},
	"!cerveja":  {"🍺 Único fundamento em que o grupo tem 100% de aproveitamento."},
	"!ultima":   {"⏱️ \"Só mais uma\" (foram mais quatro)"},
	"!bot":      {"🤖 Eu organizo a lista, vejo a chuva e cobro o pix. E vocês não conseguem passar uma bola."},
	"!desculpa": {
		"🙏 Meu cachorro comeu minha joelheira.",
		"🙏 Tô com uma lesão no dedo mindinho do pé reserva.",
		"🙏 Mercúrio retrógrado no meu saque.",
		"🙏 Lavei o tênis e ele encolheu.",
		"🙏 Minha manchete tá na revisão.",
		"🙏 Tenho o aniversário do vizinho do primo do meu dentista.",
		"🙏 Eu ia, mas sentei no sofá.",
		"🙏 Tô me poupando pras Olimpíadas.",
	},
	"!saque": {
		"🏐 Na rede.",
		"🏐 Na quadra do lado.",
		"🏐 ACE! Pena que ninguém filmou.",
		"🏐 Na nuca do próprio time.",
		"🏐 Passou! Ninguém tá mais surpreso que você.",
		"🏐 A bola subiu e ainda não voltou.",
		"🏐 Pisou na linha. Mas foi bonito.",
	},
	"!vidente": {
		"🔮 Os astros riram.",
		"🔮 Sim, mas não do jeito que você imagina.",
		"🔮 Vejo uma bola na rede. Várias, na verdade.",
		"🔮 Melhor não saber.",
		"🔮 Com certeza! (a bola de cristal tá sem bateria)",
		"🔮 Só se você chegar no horário. Então não.",
		"🔮 Tudo indica que sim. Pode confiar, eu sou um bot.",
		"🔮 Pergunta de novo depois do aquecimento.",
	},
	"!nota": {
		"🏅 4,5. O 0,5 foi pelo uniforme.",
		"🏅 10! Em simpatia. No vôlei a gente conversa depois.",
		"🏅 7. Os outros três pontos ficaram na rede.",
		"🏅 Nota: compareceu.",
		"🏅 8,5. O jurado não viu o jogo.",
		"🏅 6. Passou de ano, mas não passou a bola.",
	},
	"!tecnico": {
		"🧢 Tenta acertar a bola.",
		"🧢 O segredo é fazer mais pontos que eles.",
		"🧢 Joga no que tá de óculos.",
		"🧢 Grita \"minha!\" e vê o que acontece.",
		"🧢 Se errar, olha feio pra mão. Todo mundo acredita.",
		"🧢 São três toques. Três. Não cinco.",
		"🧢 Na dúvida, pede tempo e bebe água.",
	},
	"!lesao": {
		"🩺 Você tem *tendinite de sofá*. Tratamento: jogar mesmo assim e reclamar amanhã.",
		"🩺 Você tem *joelho de segunda-feira*. Some misteriosamente na hora do vôlei.",
		"🩺 Você tem *braço curto agudo*. A bola tava ali, você é que não foi.",
		"🩺 Você tem *ombro de quem não aqueceu*. Eu avisei. Ninguém avisou, mas eu avisei.",
		"🩺 Você tem *orgulho deslocado*. Repouso até o próximo saque.",
		"🩺 Você tem *mais de 30 anos*. Não tem cura.",
	},
	"!motivacao": {
		"💪 Você erra 100% dos saques que dá. Mas dá com confiança.",
		"💪 Cair faz parte. No seu caso, a maior parte.",
		"💪 Acredite em você. Alguém tem que acreditar.",
		"💪 Todo campeão já foi iniciante. Nem todo iniciante vira campeão, mas foca na primeira parte.",
		"💪 Não desista! Já pagou a quadra.",
		"💪 O importante é competir. Ainda bem, né?",
	},
	"!var": {
		"🖥️ Decisão: ninguém sabe a regra. Volta o ponto.",
		"🖥️ Decisão: foi dentro. A câmera era um celular com 3% de bateria.",
		"🖥️ Decisão: ponto de quem gritou mais alto.",
		"🖥️ Decisão: os dois times erraram. Ponto da rede.",
		"🖥️ Decisão: lance anulado porque foi feio demais.",
	},
	"!mvp": {
		"🏆 MVP de hoje: *{a}*. Critério: nenhum.",
		"🏆 MVP de hoje: *{a}*. A votação teve um voto. Foi de *{a}*.",
		"🏆 MVP de hoje: *{a}*. O troféu chega em 90 dias úteis.",
		"🏆 MVP de hoje: *{a}*. O jogo nem precisa acontecer.",
	},
	"!culpado": {
		"🔍 Após análise do VAR, a culpa foi de *{a}*.",
		"🔍 Todas as pistas levam a *{a}*.",
		"🔍 *{a}* nem tocou na bola. Exatamente por isso a culpa é de *{a}*.",
		"🔍 Foi o vento. Mentira, foi *{a}*.",
	},
	"!dupla": {
		"💞 A dupla de hoje: *{a}* e *{b}*. Entrosamento: 3%.",
		"💞 A dupla de hoje: *{a}* e *{b}*. Os dois vão gritar \"sua!\".",
		"💞 A dupla de hoje: *{a}* e *{b}*. Os astros foram contra.",
		"💞 A dupla de hoje: *{a}* e *{b}*. Entrosamento: 100%, só que no bar.",
	},
	"!fofoca": {
		"🤫 Dizem que *{a}* treina manchete no banheiro, escondido de todo mundo.",
		"🤫 Dizem que *{a}* comprou joelheira nova só pra foto.",
		"🤫 Dizem que *{a}* conversa com a bola antes de sacar. E a bola não responde.",
		"🤫 Dizem que *{a}* já comemorou ponto do outro time.",
		"🤫 Dizem que *{a}* ainda não entendeu o rodízio e tem vergonha de perguntar.",
	},
	"!estatistica": {
		"📊 Hoje *{a}* tem 87% de chance de sacar na rede e 100% de culpar o vento.",
		"📊 *{a}* acerta 9 em cada 10 manchetes. A décima é sempre no match point.",
		"📊 73% das bolas de *{a}* são \"quase\".",
		"📊 *{a}* corre 4 km por jogo, 3 deles buscando a bola.",
	},
	"!profecia": {
		"📜 Está escrito: *{a}* dirá \"minha!\" e não irá na bola.",
		"📜 Está escrito: *{a}* sacará na rede e olhará para a própria mão.",
		"📜 Está escrito: *{a}* pedirá \"só mais uma\" e serão mais quatro.",
		"📜 Está escrito: *{a}* fará o ponto mais bonito do dia. Ninguém estará olhando.",
	},
}

var funcoesOvos = []string{
	"levanta a bola",
	"reclama do levantamento",
	"busca a bola na rua",
	"grita \"minha!\" e não vai",
	"discute com o juiz que não existe",
	"cuida da caixa de som",
	"pergunta quanto tá o jogo",
	"torce em silêncio",
	"culpa o vento",
	"bebe a água dos outros",
	"pede pra trocar de time",
	"tira a foto",
}

type ovosDoGrupo struct {
	ultimo time.Time
	frase  map[string]int
}

func ehOvo(cmd string) bool {
	return cmd == "!cartola" || len(frasesOvos[cmd]) > 0
}

func (g *Grupo) nomesConfirmados(hoje time.Time) []string {
	dia, data := hoje.Format(formatoDia), hoje.Format(formatoData)
	for _, v := range g.Votacoes {
		if v.Data < data && (v.Data != "" || v.Dia != dia) {
			continue
		}
		var nomes []string
		for _, c := range v.Confirmados {
			if !c.Nao && !c.Talvez {
				nomes = append(nomes, c.Nome)
			}
		}
		return nomes
	}
	return nil
}

func textoOvo(cmd, resto string, nomes []string, anterior int) (string, int) {
	rand.Shuffle(len(nomes), func(i, j int) { nomes[i], nomes[j] = nomes[j], nomes[i] })
	if cmd == "!cartola" {
		if len(nomes) == 0 {
			return semGenteOvo, anterior
		}
		var s strings.Builder
		s.WriteString("📋 *Escalação de hoje*\n")
		for i, f := range rand.Perm(len(funcoesOvos)) {
			if i >= len(nomes) {
				break
			}
			s.WriteString("\n• *" + nomes[i] + "*: " + funcoesOvos[f])
		}
		if len(nomes) > len(funcoesOvos) {
			s.WriteString("\n\nO resto fica no banco, reclamando.")
		}
		return s.String(), anterior
	}
	if cmd == "!vidente" && resto == "" {
		return "🔮 Preciso de uma pergunta. Tipo: `!vidente vou jogar bem hoje?`", anterior
	}

	frases := frasesOvos[cmd]
	i := rand.IntN(len(frases))
	if len(frases) > 1 && i == anterior {
		i = (i + 1 + rand.IntN(len(frases)-1)) % len(frases)
	}
	texto := frases[i]
	if !strings.Contains(texto, "{a}") {
		return texto, i
	}
	if len(nomes) == 0 {
		return semGenteOvo, anterior
	}
	b := ""
	if strings.Contains(texto, "{b}") {
		if len(nomes) < 2 {
			return strings.ReplaceAll(soUmOvo, "{a}", nomes[0]), anterior
		}
		b = nomes[1]
	}
	return strings.NewReplacer("{a}", nomes[0], "{b}", b).Replace(texto), i
}

func (b *Bot) mandarOvo(chat types.JID, cmd, resto string) {
	b.mu.Lock()
	if b.ovos == nil {
		b.ovos = map[string]*ovosDoGrupo{}
	}
	o := b.ovos[chat.String()]
	if o == nil {
		o = &ovosDoGrupo{frase: map[string]int{}}
		b.ovos[chat.String()] = o
	}
	if time.Since(o.ultimo) < intervaloOvos {
		b.mu.Unlock()
		return
	}
	o.ultimo = time.Now()
	var nomes []string
	if g := b.grupos[chat.String()]; g != nil {
		nomes = g.nomesConfirmados(b.hoje())
	}
	anterior, ok := o.frase[cmd]
	if !ok {
		anterior = -1
	}
	texto, i := textoOvo(cmd, resto, nomes, anterior)
	o.frase[cmd] = i
	b.mu.Unlock()

	if cmd != "!var" {
		b.responder(chat, texto)
		return
	}
	b.responder(chat, "🖥️ Analisando o lance...")
	go func() {
		time.Sleep(pausaVar)
		b.responder(chat, texto)
	}()
}
