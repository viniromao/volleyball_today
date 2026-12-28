# 🏐 Bot do Vôlei de Hoje

Bot de WhatsApp em Go pra confirmar presença no vôlei. Cada grupo tem uma
votação por dia: virou o dia, a contagem recomeça do zero. A lista mostra
todo mundo do grupo, com ✅ em quem vai, ❌ em quem não vai, 🤔 em quem está na
dúvida e ▫️ em quem ainda não respondeu:

```
🏐 Volei — Hoje Dia 11/09

✅ Ana
❌ Bruno
✅ Carla
🤔 Diego
▫️ Elisa

📊 Resumo
✅ Confirmados: 2
🤔 Talvez: 1
❌ Não vão: 1
▫️ Sem resposta: 1

Comente !eu pra confirmar presença no vôlei de hoje, !talvez se estiver na dúvida ou !nao se não for. Dá pra trocar quantas vezes quiser.
```

Mesmo mecanismo do `copa-volei-bot`: conecta como **aparelho conectado** usando
`whatsmeow`.

## Comandos

| Comando | O que faz |
|---|---|
| `!volei` | mostra a votação de hoje (cria se ainda não existe) |
| `!volei 17/09` | monta a lista pro dia 17/09 (título `Volei — Dia 17/09`) |
| `!volei churrasco 17/09` | lista com outro nome: `churrasco — Dia 17/09` |
| `!volei 17/09 19h` / `!volei churrasco 17/09 19h30` | idem, com horário (`Volei — Dia 17/09 às 19h`) |
| `!volei "churrasco"` / `!volei churrasco 19h` | dá um título à lista atual (sem mudar o dia), com horário opcional |
| `!volei 19h` | marca o horário da lista atual (vale `19h`, `19h30`, `19:30`) |
| `!volei semhora` | tira o horário (e o lembrete e a previsão) |
| `!tempo` | mostra na hora a previsão de chuva pro horário marcado |
| `!clima` | explica o clima de São Paulo (que não é a mesma coisa que o tempo) |
| `!volei ajuda` | mostra todos os comandos com explicação (também `!volei comandos`) |
| `!volei zerar` | limpa os confirmados do dia |
| `!eu` | confirma presença |
| `!nao` | marca que não vai (❌) |
| `!talvez` | marca que está na dúvida (🤔) |
| `!eu Andressa` / `!nao Andressa Rosa` / `!talvez Andressa` | marca outra pessoa |
| `!temquepagar` | cria a lista de pagamento do grupo (separada do `!volei`) ou mostra a que já existe |
| `!temquepagar 82,20` | define o valor por pessoa |
| `!temquepagar 82,20 chave "Nome"` | idem, com a chave Pix e o nome de quem recebe |
| `!temquepagar churrasco 17/09 82,20 chave "Nome"` | idem, com título e data (tudo opcional, nessa ordem) |
| `!paguei` / `!paguei Andressa` | marca que pagou (💰) |
| `!naopaguei` / `!naopaguei Andressa` | desfaz o pagamento (volta pra 💸) |
| `!temquepagar add Jose` / `!temquepagar remove Jose` | quem entra e quem sai da lista de pagamento (não mexe no vôlei) |
| `!temquepagar config` | mostra quem foi tirado e quem foi incluído à mão no pagamento |
| `!temquepagar zerar` | desmarca todos os pagamentos, mantendo valor, Pix e título |
| `!temquepagar fechar` | encerra a lista de pagamento |
| `!add Jose` / `!add "Jose Maria"` | adiciona um nome que não está no grupo, ou põe de volta quem foi removido |
| `!remove Jose` / `!remove "Jose Maria"` | tira alguém da lista de vez (ou apaga um nome adicionado com `!add`) |
| `!volei config` | mostra quem está fora da lista e quem foi incluído à mão |
| `!niver 26/11` | cadastra o seu aniversário |
| `!niver Fulano 26/11` | cadastra o de outra pessoa |
| `!niver vini 26/11 luana 28/11` | vários de uma vez; quem não for achado no grupo, o bot pergunta se é pra adicionar (1 adiciona, 2 pula, 3 cancela tudo) |
| `!niver proximo` | mostra o próximo aniversário e quantos dias faltam |
| `!niver remove Fulano` | apaga o aniversário de alguém (`!niver remove` sozinho apaga o seu) |
| `!niver` | lista os aniversários, com 🔴 em quem ainda não cadastrou |

`!eu`, `!nao` e `!talvez` trocam a resposta quantas vezes a pessoa quiser — vale sempre a
última.

Pra marcar outra pessoa, vale qualquer pedaço do nome dela como aparece na
lista (`!nao Andressa`, `!nao rosa`), sem ligar pra maiúscula nem acento. Se o
pedaço bate com mais de uma pessoa, o bot mostra quem achou numerado e não marca
ninguém — aí é só mandar mais do nome ou o número no fim (`!eu jose 2`), que
vale até pra duas pessoas com o nome igualzinho. Um nome que bate inteiro ganha
dos que só contêm o pedaço. No `!add`/`!remove`, o número solto vai junto com o
nome de antes: `!remove jose 2`.

Quando o nome tem várias palavras sem aspas (`!eu irmao da luana`), o bot pergunta
se é uma pessoa só ou várias, e a pessoa responde com o número da opção (1 um nome
só, 2 vários nomes, 3 cancelar). Se alguém de `!eu`/`!nao`/`!talvez`/`!paguei` não
existe na lista, ele diz isso e pergunta, pessoa por pessoa, se é pra adicionar
(1 sim, 2 cancelar — cancelar não faz nada). A pergunta vale por 5 minutos e só
a resposta de quem mandou o comando conta. Entre aspas (`!eu "irmao da luana"`)
ele não pergunta o formato.

`!abortarmissao` (ou `!abortarmissão`) manda o aviso de missão abortada e limpa
os confirmados do dia — um `!volei` depois disso começa do zero.

A data do título é o dia de hoje no fuso de `VOLEI_TZ`. Qualquer comando depois
da virada do dia começa uma votação nova, sem ninguém confirmado — a do dia
anterior não volta.

Com `!volei 17/09` (ou `!volei churrasco 17/09`) a lista passa a ser pra esse
dia e continua valendo até ele acabar — `!eu`, `!nao`, `!talvez` e `!volei` seguem nela, e
no próprio dia o título ganha o "Hoje". A data é sempre a próxima vez que esse
dia chega (em dezembro, `03/01` é janeiro do ano seguinte); data que já passou
é recusada. Mudar pra outra data começa a lista do zero; mandar a mesma data
com outro nome só troca o nome e mantém quem já respondeu. `!abortarmissao`
cancela o evento marcado e volta pro vôlei de hoje.

## Lembrete 2h antes

Se a lista tem horário, 2h antes do evento o bot manda uma mensagem marcando
(com @) todo mundo do grupo que ainda não respondeu, perguntando se vai ou não.
Quem foi tirado com `!remove` e quem entrou com `!add` (não está no grupo) não
é marcado; se todo mundo já respondeu, não manda nada. O lembrete sai uma vez
só por horário — trocar o horário arma de novo. Se o horário for marcado já
dentro das 2h, o lembrete sai na hora. Mudar a data começa sem horário; mandar
a mesma data sem horário mantém o que estava. `!abortarmissao` tira o horário.

## Lista de pagamento

`!temquepagar` é uma lista própria, separada do `!volei`: cada grupo tem uma
lista de pagamento, com seu título, data, valor, Pix, mensagens e elenco. Ela
não depende de quem confirmou presença no vôlei e **não some na virada do dia**:
fica até alguém mandar `!temquepagar fechar`. `!abortarmissao` e `!volei 17/09`
não mexem nela.

```
💰 Pagamento — churrasco — Dia 17/09
Valor por pessoa 82,20 R$
Pix fulano@email.com (Fulano de Tal)

💰 Ana
💸 Bruno
💸 Carla

📊 Resumo
💰 Pagaram: 1
💸 Faltam pagar: 2
💵 Arrecadado: R$ 82,20 de R$ 246,60
```

Todo mundo do grupo começa com 💸. Quem não vai pagar sai com
`!temquepagar remove Fulano`, e quem não está no grupo entra com
`!temquepagar add Fulano` (nome composto entre aspas). Esses ajustes valem só
pra lista de pagamento; o `!add`/`!remove` do vôlei é outro. Como nos outros
comandos com nome, nome com várias palavras sem aspas gera uma pergunta, e
`!paguei Fulano` oferece adicionar quem não está na lista.

Configuração: `!temquepagar [título] [data] [valor] [chave Pix] ["Nome"]`, tudo
opcional e nessa ordem; o que não vier fica como estava. O valor aceita `82,20`,
`82.20`, `R$ 82,20` ou `82`. Mandar de novo troca o que foi enviado e quem já
pagou continua pago.

`!paguei` marca quem mandou (ou `!paguei Fulano` marca outra pessoa);
`!naopaguei` desfaz. Quem sai da lista com `remove` perde o pagamento marcado.

Listas de cobrança criadas na versão antiga (dentro do `!volei`) foram
movidas pra lista de pagamento ao atualizar.

## Config do grupo

Sem aspas, cada palavra é um nome: `!add Jose Pedro` adiciona duas pessoas.
Nome composto vai entre aspas: `!add "Jose Maria"`. Dá pra misturar:
`!add Pedro "Ana Clara"`.

`!add` e `!remove` ficam guardados por grupo e valem em todos
os dias seguintes — a votação zera na virada do dia, a config não. Quem foi
tirado some da lista (e da votação do dia), mas se mandar `!eu` ele mesmo
volta a aparecer naquele dia. Os nomes adicionados com `!add` aparecem com ▫️ como
qualquer um e dá pra marcar com `!eu Fulano` / `!nao Fulano` / `!talvez Fulano`. Qualquer pessoa
do grupo pode mexer na config.

## Lista sem poluir o grupo

Toda vez que a lista (ou o aviso de missão abortada) é mandada de novo, todas as
mensagens anteriores do dia são editadas pra só `⬇️ Lista atualizada do Volei
mais abaixo — #5 às 15:24`, citando a mais nova — tocar na citação leva direto até ela. O
número e a hora mudam a cada lista, senão o WhatsApp ignora a reedição e a
citação antiga fica. O WhatsApp só deixa editar mensagens com menos de 15
minutos, então o bot só reedita as de até 14 minutos; as mais velhas ficam como
estavam.

## Rodar

```bash
go build -buildvcs=false -o volei-hoje-bot .
./volei-hoje-bot
```

Na primeira execução aparece um QR no terminal:
**WhatsApp > Aparelhos conectados > Conectar aparelho**.

A sessão fica em `dados/sessao.db` e as votações em `dados/votacoes.json`.

Variáveis: `VOLEI_DATA` (pasta de dados, padrão `dados`), `VOLEI_LOG`
(`DEBUG`/`INFO`/`WARN`, padrão `WARN`) e `VOLEI_TZ` (fuso da data, padrão
`America/Sao_Paulo`).

## Nomes

O nome de cada um é o nome de perfil do WhatsApp. O bot só conhece o nome de
quem já mandou mensagem enquanto ele estava conectado (ou que está nos contatos
do número do bot) — quem nunca falou aparece pelo telefone até mandar a
primeira mensagem.

## Deploy na VPS

O bot roda 24/7 na VPS como serviço systemd (`volei-hoje-bot.service`, usuário
`voleihoje`, pasta `/opt/volei-hoje-bot`) com `Restart=always`, então volta
sozinho se cair ou se a máquina reiniciar.

Todo push na `main` dispara o workflow `.github/workflows/deploy.yml`, que
compila o binário para linux/amd64, manda por `scp` e reinicia o serviço. Leva
cerca de um minuto.

Secrets usados pelo workflow (em *Settings > Secrets and variables > Actions*):

| Secret | O que é |
|---|---|
| `VPS_HOST` | endereço da VPS |
| `VPS_USER` | usuário do deploy (`voleihoje`) |
| `VPS_SSH_KEY` | chave privada ed25519 só desse usuário |
| `VPS_KNOWN_HOSTS` | linha do `known_hosts` da VPS |

O usuário `voleihoje` não tem senha e só pode usar `sudo` para
`systemctl restart|status|is-active volei-hoje-bot` (`/etc/sudoers.d/voleihoje`).

A pasta `dados/` (sessão do WhatsApp e votações) vive só na VPS e nunca vai pro
git. Primeira instalação numa máquina nova: copiar `dados/sessao.db` de uma
máquina já pareada ou rodar o binário uma vez na mão pra escanear o QR.

Só uma instância pode usar a sessão por vez — rodar o bot localmente enquanto o
serviço está de pé derruba um dos dois.

Logs:

```bash
ssh usuario@vps 'journalctl -u volei-hoje-bot -f'
```

## Previsão de chuva

Com horário marcado, o bot consulta o [Open-Meteo](https://open-meteo.com) (grátis, sem chave):

- **1h antes**: sempre manda a previsão pro horário do jogo (chance de chuva, mm e temperatura).
- **4h, 3h e 2h antes**: só manda um alerta se a chance de chuva for de 60% pra cima e a chuva for de fraca pra cima (chuvisco não alerta).
- A mensagem diz quão forte é a chuva, pelos mm esperados na hora: menos de 0,1 sem chuva, até 0,5 chuvisco (dá pra jogar), até 2,5 fraca, até 7,6 média, até 20 forte, acima disso muito forte.

Cada janela avisa uma vez só; trocar o horário recomeça. Sem horário, não manda nada.
Por padrão usa as coordenadas de Presidente Altino (Osasco) e as mensagens dizem que a previsão é de lá; dá pra trocar com `VOLEI_LAT`, `VOLEI_LON` e `VOLEI_LOCAL`.

## Aniversários

Todo dia 1, às 9h (fuso de `VOLEI_TZ`), o bot manda a lista de quem faz
aniversário no mês, e no dia do aniversário dá os parabéns marcando a pessoa.
Quem nasceu em 29/02 comemora em 28/02 nos anos que não são bissextos. Cada aviso
sai uma vez só por grupo, mesmo se o bot reiniciar.
