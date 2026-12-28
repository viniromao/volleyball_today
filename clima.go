package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	waE2E "go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

const (
	// chance de chuva (%) a partir da qual o bot pode avisar com 4h, 3h e 2h de antecedência
	limiarChuva = 60
	// o aviso com a previsão sai quando falta 1h; os de alerta, de 4h até 2h
	maxAntecedenciaClima = 4
	validadeCache        = 10 * time.Minute

	// Presidente Altino, Osasco/SP; dá pra trocar com VOLEI_LAT, VOLEI_LON e VOLEI_LOCAL
	latPadrao = "-23.5262"
	lonPadrao = "-46.7686"
)

var nomeLocal = envOu("VOLEI_LOCAL", "Presidente Altino")

type Previsao struct {
	Chance int     // probabilidade de chuva, em %
	Mm     float64 // chuva esperada na hora, em mm
	Temp   float64 // °C
}

type cachePrevisao struct {
	em   time.Time
	prev Previsao
}

type respostaOpenMeteo struct {
	Hourly struct {
		Time   []string  `json:"time"`
		Chance []float64 `json:"precipitation_probability"`
		Mm     []float64 `json:"precipitation"`
		Temp   []float64 `json:"temperature_2m"`
	} `json:"hourly"`
}

// chaveHora é como o Open-Meteo escreve cada hora: "2026-11-05T19:00".
func chaveHora(t time.Time, fuso *time.Location) string {
	return t.In(fuso).Format("2006-01-02T15:00")
}

func lerPrevisao(corpo []byte, chave string) (Previsao, error) {
	var r respostaOpenMeteo
	if err := json.Unmarshal(corpo, &r); err != nil {
		return Previsao{}, err
	}
	for i, t := range r.Hourly.Time {
		if t != chave {
			continue
		}
		if i >= len(r.Hourly.Chance) || i >= len(r.Hourly.Mm) || i >= len(r.Hourly.Temp) {
			break
		}
		return Previsao{
			Chance: int(r.Hourly.Chance[i] + 0.5),
			Mm:     r.Hourly.Mm[i],
			Temp:   r.Hourly.Temp[i],
		}, nil
	}
	return Previsao{}, fmt.Errorf("sem previsão pra %s", chave)
}

func (b *Bot) buscarPrevisao(ctx context.Context, quando time.Time) (Previsao, error) {
	chave := chaveHora(quando, b.fuso)
	if c, ok := b.cacheClima[chave]; ok && time.Since(c.em) < validadeCache {
		return c.prev, nil
	}

	q := url.Values{}
	q.Set("latitude", b.lat)
	q.Set("longitude", b.lon)
	q.Set("hourly", "precipitation_probability,precipitation,temperature_2m")
	q.Set("timezone", b.fuso.String())
	q.Set("forecast_days", "3")

	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.open-meteo.com/v1/forecast?"+q.Encode(), nil)
	if err != nil {
		return Previsao{}, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return Previsao{}, err
	}
	defer resp.Body.Close()
	corpo, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return Previsao{}, err
	}
	if resp.StatusCode != http.StatusOK {
		return Previsao{}, fmt.Errorf("open-meteo respondeu %s", resp.Status)
	}
	prev, err := lerPrevisao(corpo, chave)
	if err != nil {
		return Previsao{}, err
	}
	if b.cacheClima == nil {
		b.cacheClima = map[string]cachePrevisao{}
	}
	b.cacheClima[chave] = cachePrevisao{em: time.Now(), prev: prev}
	return prev, nil
}

// JanelaClima diz em qual janela de aviso o evento está: k = quantas horas
// (arredondando pra cima) faltam. Só vale de 1 a 4; fora disso devolve 0.
func JanelaClima(agora, inicio time.Time) int {
	falta := inicio.Sub(agora)
	if falta <= 0 {
		return 0
	}
	k := int((falta + time.Hour - 1) / time.Hour)
	if k > maxAntecedenciaClima {
		return 0
	}
	return k
}

func virgula(f float64) string {
	return strings.Replace(fmt.Sprintf("%.1f", f), ".", ",", 1)
}

// Intensidade classifica a chuva pela quantidade esperada na hora (mm/h).
type Intensidade int

const (
	SemChuva Intensidade = iota
	MuitoFraca
	Fraca
	Media
	Forte
	MuitoForte
)

func ClassificarChuva(mm float64) Intensidade {
	switch {
	case mm < 0.1:
		return SemChuva
	case mm < 0.5:
		return MuitoFraca
	case mm < 2.5:
		return Fraca
	case mm < 7.6:
		return Media
	case mm < 20:
		return Forte
	default:
		return MuitoForte
	}
}

func (i Intensidade) Texto() string {
	switch i {
	case MuitoFraca:
		return "🌦️ Chuvisco bem fraquinho, dá pra jogar de boa"
	case Fraca:
		return "🌧️ Chuva fraca, dá pra jogar"
	case Media:
		return "🌧️ Chuva média, vai molhar e o jogo fica complicado"
	case Forte:
		return "⛈️ Chuva forte, esquece o jogo"
	case MuitoForte:
		return "🌊 Chuva muito forte, deus nos acuda!"
	default:
		return "☀️ Sem chuva prevista"
	}
}

// PedeAlerta diz se vale o aviso antecipado (4h a 2h): chuva provável e que
// atrapalhe, ou seja, de fraca pra cima. Chuvisco não merece alerta.
func (p Previsao) PedeAlerta() bool {
	return p.Chance >= limiarChuva && ClassificarChuva(p.Mm) >= Fraca
}

// MensagemClima monta o aviso. k == 1 é a previsão de 1h antes (sempre sai);
// k de 2 a 4 é o alerta antecipado, que só sai se PedeAlerta.
func (v *Votacao) MensagemClima(p Previsao, k int) string {
	onde := fmt.Sprintf("*%s* às %s", nomeLocal, v.horario())
	if k > 1 {
		onde += fmt.Sprintf(" (daqui a %dh)", k)
	}
	return fmt.Sprintf("🌤️ *Previsão do Tempo pro %s*\n\n%s!\n%s: *%d%%* de chance de chuva, cerca de %s mm na hora, %.0f°C.",
		v.Evento(), ClassificarChuva(p.Mm).Texto(), onde, p.Chance, virgula(p.Mm), p.Temp)
}

// avisarClima confere de tempos em tempos se falta 1h (previsão) ou 2h a 4h
// (alerta de chuva) pro início de algum evento com horário marcado.
func (b *Bot) avisarClima() {
	for {
		b.climaAgora()
		time.Sleep(30 * time.Second)
	}
}

type avisoClima struct {
	chat   string
	v      *Votacao
	inicio time.Time
	k      int
}

func (b *Bot) climaAgora() {
	if !b.cli.IsConnected() {
		return
	}
	agora := time.Now()
	b.mu.Lock()
	var avisos []avisoClima
	for chat, g := range b.grupos {
		for _, v := range g.Votacoes {
			inicio, ok := v.Inicio(b.fuso)
			if !ok {
				continue
			}
			if k := JanelaClima(agora, inicio); k > 0 && v.ChuvaAvisos&(1<<k) == 0 {
				avisos = append(avisos, avisoClima{chat, v, inicio, k})
			}
		}
	}
	b.mu.Unlock()

	ctx := context.Background()
	for _, a := range avisos {
		jid, err := types.ParseJID(a.chat)
		if err != nil {
			continue
		}
		prev, err := b.buscarPrevisao(ctx, a.inicio)
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro ao buscar a previsão do tempo:", err)
			continue
		}

		b.mu.Lock()
		g := b.grupos[a.chat]
		if !g.tem(a.v) || a.v.ChuvaAvisos&(1<<a.k) != 0 {
			b.mu.Unlock()
			continue
		}
		a.v.ChuvaAvisos |= 1 << a.k
		var texto string
		if a.k == 1 || prev.PedeAlerta() {
			texto = a.v.MensagemClima(prev, a.k)
		}
		if err := b.Salvar(); err != nil {
			fmt.Fprintln(os.Stderr, "erro ao salvar:", err)
		}
		b.mu.Unlock()

		if texto == "" {
			continue
		}
		_, err = b.cli.SendMessage(ctx, jid, &waE2E.Message{
			ExtendedTextMessage: &waE2E.ExtendedTextMessage{Text: proto.String(texto)},
		})
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro ao mandar aviso de clima:", err)
		}
	}
}

const mensagemClimaSP = "🌎 O clima de São Paulo é *subtropical úmido de altitude*: verão quente e chuvoso, inverno ameno e mais seco.\n\n" +
	"Se você quer saber se vai chover no vôlei, isso é o *tempo*. Manda `!tempo`. 🤓☝️"

// climaSobDemanda responde ao !tempo com a previsão pro horário do evento
// atual, sem esperar a janela de 1h e sem gastar os avisos automáticos.
func (b *Bot) climaSobDemanda(chat types.JID) {
	b.mu.Lock()
	var v *Votacao
	var inicio time.Time
	var ok bool
	if g, existe := b.grupos[chat.String()]; existe {
		agora := time.Now()
		for _, x := range g.Votacoes {
			i, tem := x.Inicio(b.fuso)
			if !tem {
				continue
			}
			if !ok || (!agora.Before(inicio) && agora.Before(i)) {
				v, inicio, ok = x, i, true
			}
			if agora.Before(inicio) {
				break
			}
		}
	}
	b.mu.Unlock()

	if !ok {
		b.responder(chat, "Sem horário marcado não tem previsão. Manda `!volei 19h` pra marcar. 🏐")
		return
	}
	if !time.Now().Before(inicio) {
		b.responder(chat, "O horário marcado já passou. 🏐")
		return
	}
	prev, err := b.buscarPrevisao(context.Background(), inicio)
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro ao buscar a previsão do tempo:", err)
		b.responder(chat, "⚠️ Não consegui buscar a previsão agora, tenta de novo daqui a pouco.")
		return
	}
	b.responder(chat, v.MensagemClima(prev, 1))
}
