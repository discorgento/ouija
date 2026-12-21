<!-- translated from docs/how-to/install.md sha256:82c275f6d7f4 -->
# Instalar

> Como instalar o ouija. Audience: user

Rode [um comando](#the-quick-way) ou [peça ao seu agente](#let-your-agent-install-it)
que faça isso. O resto da página é para quando você precisar.

## O jeito rápido {#the-quick-way}

Um comando. Sem root nem permissão de administrador, sem Go, sem conta.

**Linux e macOS**

```sh
curl -fsSL https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.sh | sh
```

**Windows (PowerShell)**

```powershell
irm https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.ps1 | iex
```

Ele faz até três perguntas curtas: o seu `PATH`, a fonte de ícones e se você
também quer o chat próprio do ouija. Pode ir apertando `Enter` em todas. Depois,
abra um terminal **novo** e rode:

```sh
cd caminho/do/seu-projeto
ouija
```

O ouija não vem com nenhum agente. Para rodar um nele, instale também a CLI do
agente, como Claude Code (`claude`), Codex (`codex`) ou OpenCode (`opencode`): a
lista, com a página de instalação de cada um, está em
[Primeiros passos](../tutorial/getting-started.md#3-install-an-agent).

## Deixe o seu agente instalar {#let-your-agent-install-it}

Com um agente de código já rodando (Claude Code, Codex, OpenCode, Antigravity,
aider…), cole isto para ele:

```text
Install ouija on this machine, following the section "Let your agent install it"
of https://raw.githubusercontent.com/discorgento/ouija/main/docs/how-to/install.md
```

O resto desta seção é escrito para o agente, que lê a versão em inglês do link
acima.

**1. Rode o instalador sem perguntas.** Ele não precisa de root, baixa a release
mais recente, confere com o `SHA256SUMS` dela e coloca `ouija` e `ouija-mcp` numa
pasta do usuário.

```sh
# Linux, macOS: instala em ~/.local/bin
curl -fsSL https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.sh | sh -s -- --no-prompt
```

```powershell
# Windows (PowerShell): instala em %LOCALAPPDATA%\Programs\ouija
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.ps1))) -NoPrompt -AddToPath
```

**2. Coloque no `PATH`.** No Windows, o `-AddToPath` já fez isso. No Linux e no
macOS, o instalador não muda nada sem ser pedido: se a pasta não estiver no
`PATH`, ele mostra a linha a adicionar e o arquivo onde ela vai. Pergunte ao
usuário antes de adicionar.

**3. Confira**, pelo caminho completo, já que este shell pode não ter o `PATH` novo:

```sh
~/.local/bin/ouija version
```

**4. Diga ao usuário** para abrir um terminal novo, ir até a pasta de um projeto e
rodar `ouija`.

Regras para o agente:

- Não rode `ouija` sem argumentos: é um programa de tela cheia para o usuário, e
  ele prenderia o seu shell.
- Não rode `ouija setup` nem peça uma API key. O workspace não precisa de
  nenhuma; o chat opcional precisa, e o próprio usuário a informa.
- Não use `sudo` e não instale o Go: uma release não precisa de nenhum dos dois.
- A fonte de ícones é opcional. Instale só se o usuário pedir, com
  `ouija font install`, e diga para ele reiniciar o terminal.

## Conferir {#verify}

```sh
ouija version
# ouija 1.2.3 — uma release; um build do código-fonte antes da primeira release mostra 0.0.0
```

## Atualizações {#updates}

Uma release instalada se atualiza sozinha. Quando a barra lateral mostrar
**Update ready**, aperte `u` no tabuleiro ou clique no aviso. Para fazer na mão:

```sh
ouija update              # instala a release mais recente
ouija update --check      # só diz se existe uma
ouija update --rollback   # volta a versão que a última atualização substituiu
```

[Como as atualizações funcionam](#how-updates-work) explica quando ele procura, o
que confere e como desligar.

### Voltar a uma versão anterior {#go-back-to-an-earlier-version}

Uma atualização guarda os binários que substitui ao lado dos novos, como
`.previous-ouija` e `.previous-ouija-mcp`. `ouija update --rollback` coloca eles
de volta. A versão que você deixou não é reinstalada nem anunciada sozinha; a
próxima release depois dela é. `ouija update` instala a mais recente de qualquer
jeito. Se o `ouija` novo nem abrir, coloque o guardado de volta na mão:

```sh
cd ~/.local/bin && cp .previous-ouija ouija && cp .previous-ouija-mcp ouija-mcp
```

Só uma versão anterior fica guardada. Para uma mais antiga, peça ao script de
instalação (`--version 1.2.0`, `-Version` no Windows). Uma versão escolhida
assim fica: o ouija só avisa de releases novas até que `ouija update`, ou uma
instalação da mais recente, a libere.

## Desinstalar {#uninstall}

`ouija uninstall` remove os programas `ouija` e `ouija-mcp`, a linha que colocou a
pasta deles no seu `PATH` (a entrada do `PATH` do usuário, no Windows) e a fonte
de ícones. Ele pergunta antes (`--yes` pula a pergunta). Suas configurações e
seus projetos ficam, e ele diz onde estão, para você apagar também se quiser.

## Ícones mais nítidos (opcional) {#sharper-icons-optional}

O ouija funciona sem eles. Com uma [Nerd Font](https://www.nerdfonts.com/) os
ícones ficam mais nítidos, e um comando a instala:

```sh
ouija font install
```

Depois feche todas as janelas do terminal e abra de novo.
[Ícones](icons.md) diz quais terminais mostram os ícones, o que o comando muda,
como desfazer e o que fazer num Mac.

## Requisitos {#requirements}

- Nada, para instalar uma release pelo [jeito rápido](#the-quick-way): o script e
  o pacote levam tudo.
- **Go 1.27+**, só para compilar do código-fonte. O ouija usa `iter.Seq2`,
  `log/slog`, `slices`, `errors.Join`, `clear` e `range-over-int`.
- Para o workspace, só os agentes que você quer rodar nele, instalados e com
  login feito ([quais, e onde conseguir](../tutorial/getting-started.md#3-install-an-agent)).
- Para o chat opcional e os totems, pelo menos um provedor configurado (o serviço
  que roda o modelo): uma API key informada com `ouija setup`, ou um Ollama local,
  que não precisa de key. O instalador oferece esse passo; pular não tira nada do
  workspace.
- `make` (opcional). Todo target tem um equivalente em `go` puro.
- **Windows:** a ferramenta `bash` precisa de um shell POSIX no `PATH`, como o
  `sh.exe` que o [Git for Windows](https://gitforwindows.org) instala. Sem ele, o
  ouija recusa toda chamada de bash e diz por quê; as outras ferramentas
  continuam funcionando. "Edit in $EDITOR" abre o Bloco de Notas, a não ser que
  `EDITOR` esteja definido.

O `go.mod` declara as dependências de runtime, e o Go as baixa sozinho, então você
não instala nada na mão. São a stack da Charm para a TUI, `alecthomas/chroma`
para o syntax highlighting, `atotto/clipboard` para copiar, `mvdan.cc/sh/v3` para
interpretar bash, `landlock-lsm/go-landlock` para o sandbox de bash no Linux,
`golang.org/x/sync` e `x/sys`, `charmbracelet/x/xpty` e `x/vt` para os terminais
do workspace, `ebitengine/oto` para os sons e `jezek/xgb` para copiar pelo X11; o
resto é a biblioteca padrão. [Convenções](contribute.md#dependencies) traz a lista
completa e o motivo de cada uma.

## Pacotes prontos (sem Go) {#pre-built-archives-no-go-needed}

O CI compila cada [GitHub Release](https://github.com/discorgento/ouija/releases).
Cada release traz um arquivo `SHA256SUMS` e um pacote por plataforma, com o nome
da versão:

- `ouija_<version>_<os>_<arch>.tar.gz` para Linux e macOS (amd64, arm64)
- `ouija_<version>_windows_amd64.zip` para Windows

(A `v0.1.0` usava `ouija-<os>-<arch>.tar.gz`.)

Cada pacote traz `ouija` e `ouija-mcp` (`.exe` no Windows), além dos arquivos
`LICENSE`, `THIRD_PARTY_NOTICES.md` e `THIRD_PARTY_LICENSES.txt`. O último
reproduz o texto completo da licença de cada módulo Go linkado nos binários, como
essas licenças pedem quando os binários são redistribuídos.

O ouija é um programa de terminal, sem janela de instalação nem ícone de app.
Com o `ouija` no seu `PATH`, ele está instalado, e você o roda de um terminal.

### Linux e macOS {#linux-and-macos}

Rode um comando; ele não precisa de root:

```sh
curl -fsSL https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.sh | sh
```

O script escolhe o pacote do seu sistema e CPU na release estável mais recente
(pre-releases só com `--prerelease`), confere com o `SHA256SUMS` e coloca `ouija`
e `ouija-mcp` em `~/.local/bin`, nos passos 1 a 3 de 6 (baixar, com barra de
progresso, conferir, instalar).

Num terminal, ele então passa para o `ouija install`, que continua com a mesma
aparência (passos 4 a 6), desenhado como o `ouija setup`:

4. **PATH.** Se deve adicionar essa pasta ao seu `PATH`, quando ela ainda não
   está lá (em `~/.zshrc`, `~/.bashrc` (`~/.bash_profile` no macOS) ou
   `~/.config/fish/conf.d/ouija.fish`), para o `ouija` funcionar em qualquer
   terminal novo.
5. **Ícones.** Se deve instalar a [fonte de ícones](#sharper-icons-optional),
   quando o ouija tem certeza de que o seu terminal vai mostrá-los (Windows
   Terminal, Terminal no macOS, e GNOME Terminal, Konsole, Alacritty, Terminator
   e os outros listados lá, no Linux). O padrão é sim, e o passo é pulado quando o
   seu terminal já desenha os ícones ou a fonte já está instalada. Os outros
   terminais ficam com os símbolos simples, que todo terminal mostra.
6. **Chat.** Se deve configurar o assistente de IA embutido do ouija, que roda o
   `ouija setup`. O padrão é agora não. Só o assistente e os totems precisam de
   um provedor; o `ouija-mcp` é instalado de qualquer jeito, e o assistente pode
   ser adicionado depois com `ouija setup`.

No CI, ou com `--no-prompt`, ele não pergunta nada e mostra o que fazer. Para
passar opções (`--version 0.2.0`, `--prerelease`, `--dir <dir>`, `--no-prompt`,
`--with-chat`, `--no-chat`, `--with-font`, `--no-font`,
`--require-provenance`), coloque-as depois de `sh -s --`. O `--dir` tem que ser
um caminho absoluto (`$HOME/...`, não `~`) sem `"`, `$`, crase ou `\`.

### Proveniência do build {#build-provenance}

O checksum prova que o pacote bate com o `SHA256SUMS`, mas os dois vêm da mesma
release. Cada pacote também traz um **atestado de proveniência do build**,
assinado (via Sigstore) pelo workflow de release deste repositório no GitHub
Actions: ele prova que o pacote foi compilado do código deste repositório pelo
`.github/workflows/release.yml` rodando na `main` (releases só saem de pushes na
`main` ou, quando uma ficou como rascunho, rodando esse workflow na mão na
`main`, para um commit de release da `main`). Assim, um pacote trocado na página da release, um compilado por qualquer
outro workflow ou um compilado pelo workflow de release rodando em outra branch
falha na verificação. Quando a [GitHub CLI](https://cli.github.com) está
instalada e com login feito, os dois instaladores verificam o atestado e se
recusam a instalar se ele falhar. Sem o `gh`, eles instalam só com o checksum,
mostram um aviso de que a proveniência **não** foi verificada e o repetem na
linha final `installed in …`; `--require-provenance` (`-RequireProvenance` no
Windows) faz com que recusem. Para conferir um pacote na mão:

```sh
gh attestation verify ouija_0.5.1_linux_amd64.tar.gz --repo discorgento/ouija \
  --signer-workflow discorgento/ouija/.github/workflows/release.yml \
  --source-ref refs/heads/main
```

O GitHub só assina atestados de repositórios públicos. Uma release feita enquanto
o repositório era privado não traz nenhum: o run do workflow mostra um aviso, e
um instalador que consegue verificar a proveniência a recusa.

Para instalar na mão, confira e extraia o pacote:

```sh
sha256sum -c SHA256SUMS --ignore-missing      # macOS: shasum -a 256 -c --ignore-missing
tar -xzf ouija_0.2.0_linux_amd64.tar.gz       # ouija + ouija-mcp + arquivos de licença
```

Coloque os dois binários no seu `PATH` (veja o último passo abaixo).

### Windows {#windows}

Rode isto no PowerShell; não precisa de permissão de administrador:

```powershell
irm https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.ps1 | iex
```

O script baixa o zip da release estável mais recente, confere com o `SHA256SUMS`
(e a proveniência do build, como acima) e coloca `ouija.exe` e `ouija-mcp.exe` em
`%LOCALAPPDATA%\Programs\ouija`. Num console, ele então passa para o
`ouija install`, que pergunta se deve adicionar essa pasta ao `PATH` do seu
usuário (no registro, sem precisar de administrador) e se deve configurar o
assistente de IA embutido do ouija, que roda o `ouija setup`. Ele também oferece
os ícones, que todo terminal recebe como símbolos simples: veja
[ícones mais nítidos](#sharper-icons-optional). Depois abra um terminal **novo**
(Windows Terminal ou PowerShell) e rode `ouija` na pasta de um projeto.
Se você salvar o script como arquivo, ele aceita `-Version 0.2.0`, `-Prerelease`
(aceitar uma pre-release como a mais recente), `-InstallDir <dir>` (um caminho
absoluto, como `C:\tools\ouija`), `-AddToPath` (adicionar a pasta sem
perguntar), `-NoPath` (nunca mexer no `PATH`), `-WithChat` e `-NoChat` (responder
a pergunta do assistente), `-WithFont` e `-NoFont` (a da fonte de ícones),
`-NoPrompt` (não perguntar nada: o `PATH` só muda com `-AddToPath`) e
`-RequireProvenance`.

Para instalar na mão, baixe o zip e extraia (o Explorer abre). Depois adicione a
pasta que contém o `ouija.exe` ao seu `PATH` em *Configurações → Sistema → Sobre
→ Configurações avançadas do sistema → Variáveis de Ambiente*. A ferramenta
`bash` também precisa do [Git for Windows](https://gitforwindows.org), como os
requisitos acima explicam.

## Instalar a CLI {#install-the-cli}

```sh
go install ./cmd/ouija
```

Rode a partir de um clone do repositório. Dentro de um clone, `make install`
instala os dois binários para você: este e o
[servidor MCP](#install-the-mcp-server-optional).

Sem um clone, o Go baixa e compila a release mais recente sozinho:

```sh
go install github.com/discorgento/ouija/cmd/ouija@latest
```

O Go coloca o binário em `$(go env GOBIN)`, ou em `$(go env GOPATH)/bin` quando
`GOBIN` não está definido. Isto mostra a pasta exata:

```sh
d="$(go env GOBIN)"; [ -n "$d" ] || d="$(go env GOPATH)/bin"; echo "$d"
```

O comando é o mesmo no Linux e no macOS. Se a pasta não estiver no seu `PATH`,
adicione-a no arquivo de configuração do seu shell. O arquivo depende do shell,
não do sistema: `~/.zshrc` para zsh, `~/.bashrc` para bash,
`~/.config/fish/config.fish` para fish.

## Instalar o servidor MCP (opcional) {#install-the-mcp-server-optional}

```sh
go install ./cmd/ouija-mcp
```

## Detalhes das atualizações {#update-details}

### Como as atualizações funcionam {#how-updates-work}

Um ouija instalado de uma release (por qualquer um dos scripts, ou na mão a
partir de um pacote) se atualiza sozinho. O workspace procura uma release nova ao
abrir e a cada 15 minutos depois disso. Achando uma, ele a baixa, confere e
coloca `ouija` e `ouija-mcp` por cima dos instalados, e um aviso no pé da barra
lateral diz **Update ready**, com a versão que você usa e a nova (num terminal
baixo, aparece uma linha embaixo do logo). Instalar não mexe em nada que esteja
rodando. No tabuleiro, `u` ou um clique no aviso reinicia o ouija na versão nova.
Com terminais rodando, ele pergunta antes, listando as novidades e avisando
quando um agente está ocupado; se não, a versão nova vale na próxima vez que você
abrir o ouija. Nos dois casos
[seus projetos e agentes voltam](workspace.md#come-back-later), mas não o
trabalho em andamento. No Windows não existe reinício por dentro: saia e abra o
ouija de novo.

Quando uma versão nova é encontrada mas não pode ser instalada (um download que
não confere, uma pasta sem permissão de escrita), o aviso diz **Update failed**:
`u` ou um clique mostra o motivo e oferece tentar de novo.

Uma procura que falha (sem conexão, por exemplo) é tentada de novo depois de 90
segundos, esperando o dobro a cada nova falha, até 15 minutos. Uma instalação que
falha (um download que não confere, por exemplo) baixa a release de novo, então é
tentada depois de 15 minutos, com até quatro horas de intervalo. Uma release cujos
arquivos ainda não foram anexados é pulada em favor da anterior.

`ouija update` também é como atualizar uma máquina onde só se usa o chat ou os
totems. `ouija chat` e os totems não instalam nada sozinhos: rodados num
terminal, eles terminam avisando que existe uma release mais nova, procurando no
máximo uma vez por dia.

Para mudar o que acontece sozinho, defina `"update"` na
[configuração global](../reference/config-schema.md#global-config-configouijaconfigjson),
ou `OUIJA_UPDATE` para uma execução:

| Valor | Quando existe uma release nova |
|---|---|
| `auto` (padrão) | Instala |
| `notify` | O aviso diz **New version** e para rodar `ouija update` |
| `off` | Nada: o ouija não procura |

Ele também só avisa, sem instalar, quando não dá para escrever na pasta dos
binários. Ele nem procura quando `CI` está definido, nem num build do
código-fonte (`make install`, `go install`), que você atualiza do jeito que
compilou: `git pull && make install`. Só releases estáveis são instaladas.

Um download é conferido com o `SHA256SUMS` da release e pela
[proveniência do build](#build-provenance), que o próprio ouija verifica: não
precisa da GitHub CLI nem de conta. Ele pede ao GitHub o atestado do arquivo que
baixou e ao Sigstore (`tuf-repo-cdn.sigstore.dev`) as chaves atuais, guardadas na
pasta de cache; quando o Sigstore não responde, ele usa as chaves com que foi
compilado. Um pacote que não passa, ou que não pode ser conferido, não é
instalado, e o aviso diz **Update failed** com o motivo. Se um ouija instalado não
conseguir conferir de jeito nenhum, rode o script de instalação de novo.

Releases até a `v0.9.1` não têm atualizador: rode o script de instalação uma vez
para ter uma que tenha. No Windows, o programa antigo é renomeado enquanto roda e
removido por uma atualização seguinte.
