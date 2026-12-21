<!-- translated from docs/how-to/workspace.md sha256:9b413d62632e -->
# Usar o workspace

> Rodando seus agentes de código lado a lado com o `ouija`: projetos, abas,
> splits e o que volta depois. Audience: user

```sh
ouija
```

<p align="center">
  <img src="../../assets/workspace.gif" alt="O workspace do ouija: um projeto novo abre um terminal, o claude inicia nele, o codex entra ao lado, o opencode roda num segundo projeto e um atalho volta" width="800">
</p>

Rode num terminal. Com pipe ou num script, o `ouija` mostra a ajuda.

## Abrir um projeto {#open-a-project}

Escolha **+ New project** (clique, aperte `n`, ou aperte `Enter` na tela de
boas-vindas). Um terminal abre com o seu shell, na pasta em que o ouija foi
iniciado. Entre com `cd` na pasta do projeto e rode o que quiser ali.

A tela de boas-vindas também tem um botão para cada agente que o ouija encontra
no seu `PATH` (até quatro: `claude`, `codex`, `opencode`…). Ao clicar num deles,
a planchette soletra o nome dele embaixo do logo e depois abre um projeto na
mesma pasta e inicia o agente ali, como se você tivesse digitado o nome. Clique
no próprio logo e o tabuleiro responde.
Os que seus projetos já rodam vêm primeiro, e o ouija olha o `PATH` de novo a
cada poucos segundos, então um agente que você instala com ele aberto aparece.

A não ser que você [dê um nome](#rename-tabs-and-projects), a barra lateral dá ao
projeto o nome da pasta do primeiro terminal dele. Ela também mostra a branch git
em uso ali. Nada é adivinhado nem varrido: um projeto é o que você abre.

## Adicionar abas e splits {#add-tabs-and-splits}

| Você quer | Faça |
|---|---|
| Outro terminal numa tela só dele | **+** na barra de abas, ou `t` no tabuleiro |
| Outro terminal ao lado do atual | **split**, ou `s` no tabuleiro |

Para dar todo o espaço a um terminal de uma aba com split, aperte `z` no
tabuleiro ou `Alt+Shift+Z` em qualquer lugar, e de novo para ver todos. Fazer
outro split encerra o zoom.

Para dar a um terminal mais espaço que aos outros, arraste o divisor entre eles:
o vão entre duas colunas, ou as bordas entre duas linhas. Com quatro terminais,
cada linha tem o seu próprio divisor entre as colunas, então os dois de cima e os
dois de baixo têm tamanhos separados. Onde dois divisores se encontram, você move
os dois de uma vez. As bordas de um divisor acendem sob o mouse. No tabuleiro,
`<` e `>` movem o divisor entre as colunas da linha em que você está, `-` e `+` o
que fica entre as linhas, e `=` divide a aba por igual de novo, assim como um
duplo clique num divisor. Um terminal fica com pelo menos algumas colunas e
linhas. Cada aba guarda os próprios tamanhos, também depois de reiniciar, e eles
acompanham a janela quando ela muda de tamanho.

Uma aba comporta até quatro terminais. Um novo começa na pasta do terminal de
onde foi aberto. A não ser que você dê um nome, a aba leva o nome do que o
terminal em foco roda.

Para saber o que um botão da barra de abas faz, pare o mouse sobre ele: uma linha
embaixo diz o que ele faz e a tecla dele, como `Split · s` no tabuleiro, ou
`Split · ctrl+q s` enquanto você digita num terminal.

Quando as abas não cabem todas na barra, um marcador em cada ponta conta as que
estão fora de vista daquele lado: `‹2` antes das abas e `3›` depois. Clique num
marcador, ou gire a roda sobre a barra, para rolar até a próxima aba daquele lado.
Você continua na aba em que está, mesmo que ela saia de vista; ir para outra aba
traz a barra de volta para ela.

<p align="center">
  <img src="../../assets/screens/workspace-split.png" alt="Dois projetos na barra lateral, claude e codex lado a lado no primeiro, e os três agentes rodando listados por projeto, com o que cada um está fazendo" width="800">
</p>

## Renomear abas e projetos {#rename-tabs-and-projects}

| Você quer renomear | Faça |
|---|---|
| Uma aba | Clique com o botão direito e escolha **Rename**, ou aperte `r` no tabuleiro para a ativa |
| Um projeto | Clique com o botão direito no painel dele, ou aperte `R` (`Shift+R`) no tabuleiro para o selecionado |
| Um terminal de uma aba com split | Clique com o botão direito no cabeçalho dele, ou aperte `N` (`Shift+N`) no tabuleiro para o que está em foco |

Digite o nome e aperte `Enter` ou clique em **Save**. `Esc` ou **Cancel** mantém
o antigo. O clique com o botão direito não troca para o que você está
renomeando. Com a barra lateral escondida, renomeie um projeto com `R`.

No board, `Espaço` abre o menu da aba atual; com o mouse, clique com o botão
direito em qualquer aba. O menu abre embaixo dela: **Rename** `r`,
**Pin** `p` (**Unpin** numa aba fixada), **Rest in Limbo** `o`, **Remind me…** `m`
e **Close** `x`. Clique num item ou aperte a letra dele, ou escolha um com `↑` `↓` e aperte
`Enter`. `Esc` ou um clique fora fecha o menu.

Um nome que você dá fica, seja qual for a pasta ou o comando depois, e volta na
próxima vez. Uma aba com split ainda mostra ` +N` depois do nome, e uma aba
mantém a cor do que roda. Para voltar ao nome automático, salve o campo vazio. Um
nome tem no máximo 40 caracteres.

O nome de um terminal substitui o comando no cabeçalho dele; a pasta continua ao
lado. Uma aba sem nome próprio leva o nome do terminal em foco.

## Ordenar projetos e abas {#order-your-projects-and-tabs}

Arraste o painel de um projeto para cima ou para baixo na lista (ou a linha dele
no trilho, com a barra lateral escondida),
um projeto pelo nome na lista de agentes,
um agente para cima ou para baixo entre os do seu projeto (a aba vai junto), ou
uma aba pela barra de abas. O que você arrasta fica aceso até você soltar. Para
levar uma aba a um lugar fora de vista, segure-a sobre o marcador daquela ponta
da barra, `‹2` ou `3›`: ela anda um lugar por vez e a barra rola junto. Uma aba
que só passa pela ponta da barra, a caminho de **☾ limbo**, fica entre as abas
em vista.

Pelo teclado, no tabuleiro:

| Para mover | Aperte |
|---|---|
| O projeto selecionado para cima ou para baixo | `Shift+↑` / `Shift+↓`, ou `K` / `J` |
| A aba ativa para a esquerda ou a direita | `Shift+←` / `Shift+→`, ou `H` / `L` |

Só a ordem muda, e ela volta na próxima vez. Um projeto mantém nome, pasta e
branch, mesmo com outra aba na frente.

## Fixar projetos e abas {#pin-projects-and-tabs}

Aperte `p` no tabuleiro para fixar a aba ativa e `P` (`Shift+P`) para fixar o
projeto selecionado, ou clique na bandeira (`⚑`) ao lado do `×`. Um item fixado
fica rosa e vai para a frente da sua lista, e continua entre os fixados quando
você o arrasta ou move com as teclas.

Um projeto ou aba fixados não fecham por acidente: `×`, `x` ou `d` pedem que
você dê **Unpin** antes. Fixe de novo para soltar. Os itens fixados voltam na
próxima vez.

## Trazer de volta uma aba fechada {#bring-back-a-closed-tab}

O ouija lembra das últimas 10 abas que você fechou, até você sair. Aperte `T` no
tabuleiro, ou `Alt+Shift+T` em qualquer lugar, para trazer de volta a última, no
lugar dela e com os agentes iniciados de novo nas suas conversas. Aperte `C` no
tabuleiro para escolher qual das abas fechadas trazer, ou clique no botão para
isso na barra de abas.

## Pôr abas para descansar no Limbo {#rest-tabs-in-limbo}

Uma aba de que você vai precisar depois mantém os agentes rodando até lá, e eles
ocupam memória. Em vez disso, ponha-a para descansar no **Limbo**: os terminais
dela terminam e liberam o que ocupavam. Quando você a invoca, ela volta para o
seu lugar, com os agentes nas suas conversas. A tela e o histórico de rolagem
dela não voltam.

| Para pôr para descansar | Faça |
|---|---|
| A aba ativa | Aperte `o` no tabuleiro |
| Qualquer aba | Clique com o botão direito e escolha **Rest in Limbo** |
| Qualquer aba | Arraste-a para **☾ limbo**, que fica depois de **split** na barra de abas |
| Uma aba sobre a qual o ouija pergunta | Clique em **Rest** na notificação dela ([abaixo](#rest-the-tabs-ouija-asks-about)) |

Enquanto você arrasta uma aba que pode descansar, **☾ limbo** se destaca. Sobre
ele, a aba volta para onde você a pegou e mostra `☾` no lugar das setas: solte
ali, ela descansa a partir daquele lugar e volta para ele quando for invocada.
Tirando de cima, a aba segue o mouse de novo.

A aba sai da barra, **☾ limbo** pisca e as outras são numeradas de novo, como
quando uma aba fecha. Com a última aba, o projeto sai da barra lateral e volta
com ela. O que os agentes dela avisaram sai da caixa de entrada. A linha de
status diz `☾ auth-fix rests in Limbo.`

Se um dos agentes dela estiver trabalhando ou esperando por você, o ouija
pergunta antes, já que descansar o interrompe. A conversa dele é mantida. Aperte
`y` ou clique em **Rest** para seguir.

Só agentes descansam, e só os que o ouija consegue iniciar de novo nas suas
conversas, para que descansar nunca perca uma. Uma aba com um shell, outro
programa ou um agente que o ouija não consegue retomar fica na barra, e a linha de
status nomeia o terminal como a barra lateral faz:
`Only agents rest in Limbo: #2[2] runs a shell.` Uma aba fixada também não
descansa: tire o pin antes. No menu de uma aba que não pode descansar,
**Rest in Limbo** fica apagado, com o motivo embaixo. Sobre **☾ limbo**, uma aba
que não pode descansar mostra um `✗` vermelho: soltar ali deixa a aba no lugar
dela, e a linha de status diz por quê.

<p align="center">
  <img src="../../assets/screens/workspace-limbo.png" alt="A lista do Limbo: uma aba descansando, com o agente dela, o projeto e há quanto tempo foi posta para descansar" width="800">
</p>

### Invocar uma aba de volta {#invoke-a-tab-back}

Enquanto houver abas descansando, **☾ limbo** na barra de abas conta quantas são
(`☾ limbo 3`). Clique nele, aperte `O` (`Shift+O`) no tabuleiro, ou aperte
`Alt+Shift+O` em qualquer lugar para abrir a lista do Limbo embaixo dele. Ela
mostra as abas descansando sob os seus projetos, as mais recentes primeiro, com
os agentes e há quanto tempo descansam. Vazia, ela diz para que serve o Limbo e
como mandar uma aba para lá.

| Você quer | Faça |
|---|---|
| Invocar uma aba | Clique nela, ou escolha com `↑` `↓` (ou `j` `k`) e aperte `Enter` |
| Esquecer uma aba | Clique no `×` dela, clique com o botão direito, ou escolha e aperte `x` |
| Fechar a lista | `Esc`, `O`, **☾ limbo**, ou um clique fora |

A aba sob o mouse, ou escolhida, mostra `invoke` no lugar da idade. Uma aba
invocada volta para o seu projeto, no seu lugar, e você entra nela. Os agentes
dela iniciam de novo nas suas conversas, como quando o ouija abre
([Voltar depois](#come-back-later)). A linha de status diz
`auth-fix invoked from Limbo.`

Esquecer pergunta antes. O agente mantém a conversa, mas o ouija não traz a aba de
volta.

O Limbo é mantido entre execuções. Uma aba fica nele até você invocá-la ou
esquecê-la, e nada nela inicia até lá. Numa tela pequena demais para a lista, ela
não abre.

### Pôr para descansar as abas sobre as quais o ouija pergunta {#rest-the-tabs-ouija-asks-about}

Quando uma aba fica fora de vista por duas horas (o padrão), o ouija pergunta se
deve pô-la para descansar, com um balão embaixo do envelope: `☾ auth-fix · api` e
`idle for 2h, rest it?`, com **Rest** e **Keep**. Ele não faz som nem toca o
sino. Conta no `✉` e fica na lista da caixa de entrada com os mesmos botões. Ali,
`o` põe a aba para descansar, `x` a mantém, e um clique na entrada vai até a aba.

O ouija só pergunta sobre uma aba que pode descansar e não está fixada, cujos
agentes não estejam trabalhando nem esperando, e sem nada deles não lido na caixa
de entrada. Só conta o tempo com o ouija aberto. Dispensar os avisos de uma aba
sem ir até ela recomeça a contagem.

**Keep** deixa a aba em paz até a sua próxima visita: depois que você entrou nela
e saiu, a contagem recomeça. A pergunta também some quando você entra na aba,
quando um dos agentes dela começa a trabalhar, espera ou manda um aviso, e quando
a aba fecha ou descansa.

A lista do Limbo define quanto tempo o ouija espera: embaixo das abas
descansando, ela mostra `auto-rest: ask after 2h ‹›`. Clique em `‹` ou `›`, ou
aperte `←` ou `→` com a lista aberta, para escolher `off`, `1h`, `2h` (o padrão),
`4h` ou `8h`. A escolha é mantida para a próxima execução.

## Ir para um projeto ou aba pelo nome {#go-to-a-project-or-tab-by-name}

Aperte `/` no tabuleiro, ou `Alt+Shift+F` em qualquer lugar. Digite para
filtrar, ande com `↑` e `↓`, e aperte `Enter` para ir até lá.

## Buscar texto na saída {#find-text-in-the-output}

Aperte `f` ou `Ctrl+F` no tabuleiro, ou `Alt+Shift+S` em qualquer lugar. Digite,
e a janela lista as linhas da saída do terminal que têm o texto, as mais novas
primeiro. Ande com `↑` e `↓`, e aperte `Enter` para rolar o terminal até aquela
linha, que aparece no meio da tela dele. Um terminal lembra das últimas 10000
linhas; um programa que usa a tela inteira, como o Claude Code em tela cheia,
guarda o próprio histórico, então busque nele.

## Ligar ou desligar plugins {#turn-plugins-on-or-off}

A última linha começa com **plugins**, e os plugins que você usa ficam ao lado.
Clique nele, aperte `w` no tabuleiro, ou aperte `Alt+Shift+W` em qualquer lugar.
Uma janela lista os outros, cada um com um interruptor: ande com `↑` `↓`, ligue
ou desligue um com `Space` (ou clicando), e aperte `a` para ligar todos, ou
desligar todos quando todos estiverem ligados. Vale na hora.

Um plugin desligado não tem botão nem tecla, e não faz nada em segundo plano. O
que você escolheu é mantido entre execuções. O próprio **plugins** está sempre
lá, para você poder trazer um de volta. Um plugin ligado ainda pode não mostrar
botão: num projeto que não tem nada para ele, como o **changes** fora de um
repositório git, ou sem o programa dele, como o **docker** onde o Docker não está
instalado. A janela então mostra **unavailable** e diz o que falta. Reinicie o
ouija depois de instalar o programa.

<p align="center">
  <img src="../../assets/screens/workspace-plugins.png" alt="A janela de plugins: files, changes, docker e liber, cada um com sua tecla e um interruptor" width="800">
</p>

Um clique fora de uma janela a fecha. Sobre um projeto, um agente, uma aba, um
botão da barra de abas ou da barra lateral, **✉** ou **☾ limbo**, o mesmo clique
também vai até lá ou faz a ação. Sobre um `×`, um pin, um terminal ou um lugar
vazio, ele só fecha a janela. Um editor aberto na janela de arquivos continua
rodando. O balão de avisos aparece por cima de uma janela. As listas de **✉** e
**☾ limbo** fecham do mesmo jeito, e um botão da última linha recebe o clique
através delas.

## Revisar e commitar mudanças {#review-and-commit-changes}

Clique em **changes** (ele mostra quantos arquivos mudaram), aperte `g` no
tabuleiro, ou aperte `Alt+Shift+G` em qualquer lugar, num projeto que seja um
repositório git. Um painel abre com dois blocos à esquerda, **CHANGES** e
**HISTORY**, e o diff do item marcado à direita.

- **Marque o que commitar.** `Space` marca um arquivo, ou um hunk quando você está
  no diff (`→`); `a` marca todos. Escreva a mensagem com `c`, e `Enter` faz o
  commit. `p` faz pull (só quando não exige merge), `P` faz push, `d` descarta o
  arquivo ou hunk depois de perguntar, e `s` digita onde ele está no agente da aba.
- **O histórico é um grafo.** Cada commit tem o seu lugar nas linhas que os ligam,
  cada linha com uma cor própria, para dar para seguir branches e merges. A branch
  em que você está, as outras branches, os remotes e as tags aparecem como
  etiquetas: azul, verde, cinza e amarelo. Um commit ainda não enviado é `○`.
- **Cada bloco rola sozinho.** A roda move o bloco sobre o qual está, e o
  cabeçalho diz quais linhas estão em vista (`13–22 of 40`).
- **Arraste o divisor.** Segure o cabeçalho de **HISTORY** e arraste para cima ou
  para baixo para dar mais espaço a um bloco ou ao outro. `=` devolve os tamanhos
  ao painel.
- **Branches.** `b`, ou um clique no nome da branch no cabeçalho, mostra as
  branches no lugar das mudanças: as deste repositório, depois as dos remotes, com
  a distância de cada uma para a que ela segue. `enter` vai para a marcada (uma de
  um remote vira uma branch local que a segue), `n` cria uma nova a partir de onde
  você está, `d` apaga uma local depois de você dizer `y`, e `f` faz fetch. O botão
  direito numa branch abre o menu dela: ir para ela, criar uma branch nova a partir
  dela, fazer merge dela na branch em que você está, ou apagá-la. Um merge
  pergunta antes. Se as branches entrarem em conflito, o painel lista os arquivos
  em conflito e mostra **abort merge** no cabeçalho: resolva os arquivos no seu
  editor, marque-os com `space` (um arquivo que ainda tem as marcas `<<<<<<<` é
  recusado) e faça o commit, ou aborte para ter a branch de volta como estava.
  Quando o git recusa algo, o motivo aparece inteiro numa caixa no meio do painel,
  e a primeira tecla a fecha. O git decide o que é seguro: uma troca que perderia
  suas mudanças é recusada, e uma branch com commits que não estão em nenhum outro
  lugar é mantida, já que o ouija nunca força uma exclusão.
- **Arraste a linha entre as listas e o diff** para a esquerda ou a direita; ela
  fica grossa e rosa quando o mouse está sobre ela, e um clique uma célula para
  qualquer lado também a pega. A lista do **files** e a do **docker** têm a mesma
  linha, e nenhuma delas pode ser arrastada a ponto de perder a lista ou o que
  está ao lado. Cada painel mantém a largura quando você o fecha e abre de novo,
  até o ouija sair.

<p align="center">
  <img src="../../assets/screens/workspace-changes.png" alt="O painel changes: três arquivos com um marcado para o commit, o histórico como grafo embaixo deles e o diff do arquivo marcado ao lado" width="800">
</p>

## Ver seus containers {#look-at-your-containers}

Clique em **docker** (ele mostra quantos containers estão rodando), aperte `D`
(`Shift+D`) no tabuleiro, ou aperte `Alt+Shift+D` em qualquer lugar. O botão
aparece quando o comando `docker` está no seu `PATH`. Um painel abre com todos os
containers da máquina à esquerda, não só os do projeto, e o estado, as portas, a
imagem e as últimas 200 linhas do log do marcado à direita. Os dois são lidos de
novo a cada dois segundos.

Os containers são agrupados por projeto do Compose, os que têm algo rodando
primeiro, e os que não são de nenhum projeto ficam em **others**. Um grupo sem
nada rodando começa recolhido.

| Para | Faça |
|---|---|
| Escolher um container ou grupo | `↑` `↓`, ou clique nele |
| Recolher ou abrir um grupo | `←` `→` ou `Enter` no cabeçalho dele, ou clique nele |
| Rolar o log | `PgUp` e `PgDn`, ou a roda sobre ele |
| Acompanhar o log enquanto é escrito | `Enter`, ou clique em **logs** |
| Abrir um shell dentro do container | `s`, ou clique em **shell** (`bash` onde houver, se não `sh`) |
| Iniciar ou parar | `Space`, ou clique em **start** / **stop**. Parar pergunta antes: aperte `y` |
| Reiniciar | `r`, ou clique em **restart**. Não pergunta |
| Limitar CPU e memória | `m`, ou clique em **limit**: arraste os controles, ou mova-os com `←` `→` (`Tab` vai para o outro), depois `Enter` ou **apply**. No fim deles, não há limite |
| Copiar o endereço | Clique no IP ao lado das portas |
| Fechar o painel | `Esc`, ou clique fora dele |

No cabeçalho de um grupo, `Space` e `r` agem sobre todos os containers dele.

Ao lado de cada container rodando ficam a CPU e a memória que ele ocupa, e o
marcado mostra o endereço dele nas suas redes. Um limite é aplicado com
`docker update`, com tanto swap quanto memória: um processo que passa dele é
morto, e um container que o Compose recria o perde, então coloque o que precisa
ficar no arquivo do compose. Não existe para containers Windows.

Um shell ou um log acompanhado roda dentro do painel e recebe todas as teclas
menos `Ctrl+Q`, que volta para a lista. **to tab** o move para uma aba do
projeto, onde ele continua. Um shell continua rodando quando você volta ou fecha
o painel: aperte `s` no mesmo container para voltar a ele.

<p align="center">
  <img src="../../assets/screens/workspace-docker.png" alt="O painel docker: os containers de um projeto com suas portas e os logs do selecionado, com seus botões" width="800">
</p>

## Quando o ouija pede que você confie em algo {#when-ouija-asks-you-to-trust-something}

Os plugins **changes** e **docker** rodam `git` e `docker` para você. Os dois
podem ser apontados, por uma configuração que não está no ouija, para algo que não
é seu, então o ouija pergunta antes de usá-los ali. Ele pergunta uma vez para cada
um, e só quando há algo a perguntar: um repositório normal e um Docker na sua
própria máquina nunca perguntam.

**Um repositório cuja configuração roda programas.** O próprio `.git/config` de um
repositório pode nomear programas que o git roda: para filtrar um arquivo, para
enviar, para assinar. Uma pasta copiada de outro lugar (um zip, `cp`, `rsync`;
não `git clone`, que não leva a configuração) pode trazer um que não é seu. Se a
configuração nomeia um que o ouija não consegue dizer que é seu, o painel do
**changes** diz qual configuração é, e não usa git ali até você apertar `t` e
depois `y`. Os que o ouija reconhece como seus não perguntam: `git-lfs`, um `ssh`
simples com opções, um credential helper pelo nome. Um hook em `.git/hooks` (um
arquivo que não é `.sample`) só bloqueia o que o roda, que é commitar ou fazer
push; ver as mudanças continua funcionando. Se os programas ou um hook mudarem
depois, o ouija pergunta de novo.

**Um Docker em outra máquina.** O Docker vai para a máquina que `DOCKER_HOST`
nomeia, ou então para a do context em uso (`docker context ls`). O ouija lê isso e
nada mais. Se não estiver na sua máquina, o painel **docker** diz isso e não manda
nada para lá até você apertar `t` e depois `y`. Um Docker acessado com `ssh://`,
ou com TLS (`DOCKER_TLS_VERIFY=1`), pergunta. Um acessado com `tcp://` e sem
criptografia nunca é usado: qualquer um no caminho poderia responder no lugar
dele. Use `ssh://` ou TLS.

A sua resposta vale até o ouija fechar, e cobre só aquele repositório, com a
configuração que ele tem agora, ou aquele endereço. Ela não é salva: a próxima
execução pergunta de novo.

## Ver arquivos {#look-at-files}

Para ler um arquivo ou apontá-lo ao seu agente, clique em **files** na barra de
abas, aperte `e` no tabuleiro, ou aperte `Alt+Shift+E` em qualquer lugar. Um
painel abre por cima da tela, com os arquivos à esquerda e o selecionado à
direita. O seu terminal continua rodando por baixo, do mesmo tamanho.

O painel encontra e mostra arquivos, copia trechos deles, busca neles, edita e
salva, e manda para o seu agente onde eles estão. Veja
[Ver e editar arquivos](files.md) para tudo isso.

<p align="center">
  <img src="../../assets/screens/workspace-files.png" alt="O painel de arquivos: dois arquivos encontrados pelo nome e o código do primeiro ao lado, com o botão que o manda para o agente" width="800">
</p>

## Guardar notas no liber {#keep-notes-in-liber}

Cada aba tem uma página do **liber** para o que você quer lembrar sobre ela: o que
falta fazer, um token que expira, por que a aba está ali. Ela é só sua: nada dela
chega a um agente a não ser que você mande, como explicado abaixo.

Clique em **liber** na última linha, aperte `B` no tabuleiro, ou aperte
`Alt+Shift+L` em qualquer lugar. Uma janela abre à direita com a página da aba em
vista; digite nela. `Esc`, a mesma tecla ou o `×` dela a fecha. O que você digita
é guardado enquanto você digita. Vá para outra aba com a janela aberta e ela
mostra a página daquela aba.

Arraste sobre a página e solte para copiar, como num terminal; uma linha que só
quebra por causa da largura da janela é copiada inteira, e segurar o mouse acima
ou abaixo do texto o rola, assim como a roda e a barra à direita numa página
longa. O que foi copiado fica marcado até você digitar, colar ou clicar. Um clique
coloca o cursor ali, e a sua tecla de colar adiciona o que você copiou em outro
lugar.

Clique com o botão direito na página para mandar texto para o agente da aba, ou
para um shell no prompt: **Send to agent** (**Send to terminal** para um shell),
ou `S`. Ele digita o texto no prompt e fecha a janela, para você ler e apertar
`Enter` você mesmo. Ele manda o que está marcado, quando o clique é sobre a
marcação, e se não a linha sob o clique, inteira mesmo onde a janela a quebra. O
texto vai numa linha só, já que uma quebra de linha o enviaria.

O texto vai para o terminal em foco, se ele for um agente ou um shell no prompt,
e se não para um agente ao lado. Ele nunca vai para um programa que esteja
rodando, como um editor, que o receberia como teclas. Distinguir um shell no
prompt de um que está rodando um programa funciona no Linux, no macOS e no
Windows. Não dá para ver dentro de um terminal cujo próprio programa é WSL ou SSH,
nem, no Windows, um comando do PowerShell esperando entrada: ali o texto é
digitado como num prompt. Sem para onde mandar, ou sem nada na linha, o menu diz
isso e não manda nada. `Esc` fecha o menu e deixa a janela aberta.

No sentido contrário, clique com o botão direito num texto que você acabou de
copiar de um terminal para [mandá-lo ao liber](#copy-text).

Uma aba com página mostra `✎` ao lado do nome, e em **☾ limbo** a primeira linha
da página vem depois do nome da aba, para lembrar por que ela está descansando.

A página é da aba, e vai aonde a aba vai:

| A aba | A página dela |
|---|---|
| O ouija sai e abre de novo | Fica |
| Descansa no Limbo e depois é invocada | Descansa e volta com ela |
| É fechada | Vai para as abas fechadas: `T` a traz de volta, até você sair do ouija ou fechar mais 10 abas |
| É esquecida no Limbo | Some. A pergunta avisa |
| O projeto dela é removido | Some. A pergunta avisa, mesmo quando nada roda ali |

Quando uma aba com página fecha, o ouija avisa: na pergunta que faz, ou na linha
de status quando não pergunta nada, como quando o último programa dela termina.
Desligar o **liber** esconde o botão e o `✎`, e mantém todas as páginas.

<p align="center">
  <img src="../../assets/screens/workspace-liber.png" alt="As notas de uma aba, numa janela sobre a metade direita do workspace" width="800">
</p>

## Lembrar de voltar a uma aba {#remind-yourself-to-come-back}

Vai sair de uma aba e tem medo de esquecer dela? Clique nela com o botão direito,
escolha **Remind me…** (ou aperte `m`) e digite quanto tempo esperar: minutos (`90`), ou `45m`, `1h30`.
O que você digita é o que vale, e a janela mostra **In 1h30m** antes do `Enter`.
Sem nada digitado, ela sugere 15 minutos, 30 minutos, 1 hora, 2 horas e 4 horas:
`↑` `↓` escolhem. É sempre uma espera a partir de agora, nunca um horário do dia.

Uma segunda janela pede uma nota, se você quiser uma: o que você vai fazer ao
voltar. `Enter` com o campo vazio pula, e `Esc` não cria lembrete.

Enquanto um lembrete espera, a aba mostra `◷` ao lado do nome. O menu dela passa
a dizer **Cancel reminder** (`m`), com o tempo que falta e a nota na última linha:
passe para o item para ver quando outro item aparece apagado ali com o motivo.

Quando chega a hora, o ouija avisa do jeito que avisa que um agente precisa de
você, sem nunca te mover: o sino e o som (a não ser que o som esteja desligado), e
um aviso com a aba e a sua nota, guardado no inbox até você abrir. Clique nele
para ir à aba.

Um lembrete vai aonde a aba vai:

| A aba | O lembrete dela |
|---|---|
| O ouija fecha e abre de novo | Fica. O que venceu nesse meio-tempo aparece quando o ouija abre |
| Descansa no Limbo | Continua esperando lá, e `◷` o marca na lista. O aviso invoca a aba de volta |
| É esquecida no Limbo | Some, com o aviso |
| É fechada | Espera com a aba fechada: `T` a traz de volta, e o lembrete junto |

Um lembrete que você ainda não leu continua no inbox mesmo que você invoque a aba
pela lista do Limbo, e quando o inbox enche os outros avisos saem antes dele.

Um lembrete que você ainda não leu também volta a avisar quando o ouija reabre.
Se a aba fechar enquanto você ainda cria um, a janela fecha e nada é criado.

## Encontrar seus agentes {#find-your-agents}

A metade de baixo da barra lateral lista cada terminal rodando um agente
conhecido, sob o nome do seu projeto. Um clique num agente vai até ele, e um no
projeto abre o projeto. Cada agente é identificado pela aba, numerada como a barra
de abas a numera, e pelo nome que você deu à aba, ou então pelo do próprio agente:
`#2 auth-fix`, ou `#1 claude` para uma aba sem nome. Agentes que dividem uma aba
também dizem o seu lugar nela, `#3[1] api` e `#3[2] api`. Os nomes que ele
conhece estão na [referência da CLI](../reference/cli.md#ouija).

Cada agente tem a sua própria cor, escolhida pelo nome e usada na aba, na borda do
terminal e no painel do projeto.

Embaixo de cada agente, a lista mostra a última coisa que você pediu a ele, tirada
do que você digita ou cola, e da caixa de mensagem dele na tela quando você aperta
`Enter`, então funciona com qualquer um. Respostas como `y`, `yes` ou `2` e
comandos `/` não a substituem, e editar no meio de uma linha pode deixá-la
inexata. Ela só é exibida: o ouija não a salva. Não digite segredos para um agente
com outras pessoas olhando.

Arraste a linha sobre **AGENTS** para dar mais ou menos linhas à lista. O ouija
guarda a altura entre execuções, e um duplo clique na linha a devolve ao ouija.

## Recolher a barra lateral {#fold-the-sidebar}

`b`, ou um clique em `«`, recolhe a barra lateral num trilho estreito: cada
projeto com os agentes embaixo, uma barra ao lado do atual e as mesmas marcas que
a lista usa. Projetos com o mesmo nome são numerados. Um clique vai até um projeto
ou agente, o mouse sobre um mostra o nome inteiro, e `»` mostra a barra lateral
inteira. Ao lado de `+ new`, `!2` conta os agentes que esperam, mesmo os fora de
vista.

Uma janela pequena demais para o trilho (menos de 70 colunas ou 12 linhas) esconde
a barra lateral de vez, e o botão que a traz de volta diz quantos agentes esperam
(`» ! 2`).

### Ver o que cada um está fazendo {#see-what-each-one-is-doing}

| Marcador | Na lista | O agente |
|---|---|---|
| `●` | `idle` | Está quieto |
| spinner | `working` | Está gerando ou rodando ferramentas |
| `✓` | `done` | Parou de trabalhar, e você ainda não voltou a ele |
| `✗` vermelho | `error` | Terminou com um erro |
| `!` âmbar | `waiting` | Precisa de uma aprovação ou de uma resposta |

Um agente novo mostra `●` e nenhuma palavra por alguns segundos. Os marcadores
também aparecem na aba, que mostra o mais urgente dentro dela, no cabeçalho do
terminal e no painel do projeto, um para cada agente. Um painel mostra no máximo
quatro, os mais urgentes primeiro, e quantos mais existem. Com as animações
desligadas, um agente trabalhando mostra um `⠿` parado.

O cabeçalho de um terminal com `claude` também mostra o modelo e o esforço da
última resposta, como `claude (opus 5.5 · high)`. Depois de um `/model` ou um
`/effort`, ele muda com a próxima resposta.

Enquanto um agente espera por você, ou terminou e você ainda não voltou, os nomes
da aba e do projeto dele mudam de cor devagar, como se respirassem, até você ir
até ele. Uma aba ou projeto que você acabou de abrir acende por um instante, para
o seu olho achar.

Quando um agente termina, falha ou começa a esperar, o ouija toca o sino do
terminal e um som suave que ele mesmo gera, pelo áudio do sistema, então é igual
no Linux, no macOS e no Windows e não precisa de player nem de arquivo de som.
Cada aviso tem o seu: três notas subindo quando um agente termina, duas descendo
quando ele falha, e duas batidas quando ele espera por você. Onde não há áudio, só
o sino avisa. O terminal em que você está digitando também toca, mas não ganha
balão nem nada no envelope, já que está em vista.

O que um agente avisa é guardado até você ir até ele, e aparece em dois lugares.

- **Um envelope ✉** no fim da barra de abas, sempre lá. Ele conta o que você não
  abriu e fica âmbar quando chega um aviso.
- **Um balão embaixo do envelope**, apontando para ele, para não cobrir nada do
  terminal em que você trabalha: `✓ #2 auth-fix is done` e `api — fix the login`,
  nomeando o agente como a barra lateral faz e acompanhando a aba dele se você a
  mover ou renomear. Ele entra deslizando, espera enquanto o mouse está sobre ele e
  sai sozinho depois de oito segundos. Clique para ir até o agente, em `+2 more`
  para abrir a lista, e em `×` ou com o botão direito para escondê-lo. O aviso
  continua na lista.
- **A lista, embaixo do envelope, à direita.** Clique no envelope, ou aperte `i`
  no tabuleiro ou `Alt+Shift+I` em qualquer lugar. Ela mostra cada agente que não
  foi aberto, o mais novo primeiro, com o projeto, a tarefa e há quanto tempo.
  Clique numa entrada para ir até o agente dela, o que fecha a lista e limpa a
  entrada; o `×` dela ou o botão direito a limpa sem ir. `clear all` (ou `c`)
  esvazia a lista. Pelo teclado, `↑` `↓` (ou `j` `k`) escolhem uma entrada,
  `Enter` vai até ela e `x` a limpa; a roda rola. `Esc`, `i`, o envelope ou um
  clique fora a fecha, assim como uma tecla do próprio ouija, `Ctrl+Q` ou um
  atalho `Alt+Shift`, que então faz a sua parte.

Uma entrada sai da lista sozinha quando o agente continua ou você vai até ele, e
um aviso novo de um agente substitui o que ele disse antes. Dois projetos com o
mesmo nome aparecem como `api #1` e `api #2`. As duas coisas são do próprio ouija,
então funcionam em qualquer terminal; numa tela pequena demais para a lista, ela
não abre.

Um aviso nunca leva você a lugar nenhum sozinho, então o que você está digitando
fica com o agente para quem você digita. Para ir até o que mandou o aviso, clique
no balão ou na linha dele na lista.

Aperte `m` no tabuleiro, ou clique em `♪ on` no título AGENTS, para silenciar o
sino e o som; ele passa a mostrar `♪ off`, em vermelho, e a escolha é mantida para
a próxima execução.

Se o som estiver alto demais, abaixe sem silenciar. No título AGENTS, ao lado de
`on` / `off`, `-` e `+` (ou `[` e `]` no tabuleiro) abaixam e aumentam o volume
dos sons, e a escadinha ao lado acende conforme sobe; clique num degrau para ir
direto a ele. Os níveis vão de 0 (sem sons) a 4, o nível em que os sons ficavam
antes de existir volume; um workspace que nunca o definiu começa em 3. Cada
mudança para um nível acima de 0 toca uma amostra. O sino do terminal não tem
volume, porque é o terminal que o toca, então ele fica com o `m`. Os controles
somem quando o título não tem espaço para eles, como com "waiting" numa barra
lateral estreita, e as teclas continuam funcionando. O volume é mantido para a
próxima execução.

O título conta os agentes que esperam (`AGENTS · 1 waiting`). Aperte `a` no
tabuleiro, ou `Alt+Shift+A` em qualquer lugar, para ir até o que mais precisa de
você: primeiro os que esperam, depois os com erro, depois os que terminaram.
Aperte de novo para outro. O `done` some quando você digita naquele terminal,
clica nele ou entra nele.

> **O ouija lê a tela, então pode errar.** Depois que você manda algo a um agente,
> uma tela que continua mudando quer dizer trabalhando, e `done` vem quando ela
> para; algumas frases comuns indicam aprovações, perguntas e erros. As três
> linhas de baixo ficam de fora, já que uma linha de status com relógio ou custo
> continua mudando quando o trabalho acaba. Um agente que anima o título do
> terminal com um spinner em braille, ou define o seu progresso (OSC 9;4),
> aparece como trabalhando enquanto faz isso, e um que toca o sino ou manda uma
> notificação (OSC 9, 777 ou 99) aparece como pronto até você digitar nele: igual
> para todo agente, em todo sistema e em todo terminal. Uma pergunta acima da
> linha que diz que o agente trabalha, como uma citada num comando que ele roda,
> não é tomada como pergunta. Um agente que trabalha sem desenhar nada parece
> pronto, e uma aprovação ou erro escrito de outro jeito parece pronto ou
> parado. Para ter certeza, [deixe o agente dizer o que faz](#let-the-agent-say-what-it-does).

## Deixar o agente dizer o que faz {#let-the-agent-say-what-it-does}

Um agente com hooks pode avisar o próprio ouija, com `ouija status working`,
`waiting`, `done` ou `idle`: aí a tela dele não é lida, e nada é mais seguro, em
todo sistema e em todo terminal. Cada terminal do workspace se identifica em
`OUIJA_PANE`; fora do workspace o comando não faz nada, então os hooks podem
ficar configurados para toda execução. `waiting`, `done` e `idle` valem até você
digitar no terminal, e então a tela dele volta a indicar o estado até o agente
dizer mais: um agente que só avisa quando termina ainda aparece trabalhando.
`working` vale até o agente dizer mais, até você apertar `Esc` ou `Ctrl+C` no
terminal dele, já que um agente que você interrompe nem sempre avisa, ou até
passar um minuto sem sinal de trabalho: nenhum movimento na tela, nenhum spinner
no título, nenhum progresso. Para conferir se um terminal escuta isso, rode
`ouija doctor` nele.

Claude Code, em `~/.claude/settings.json`:

```json
{
  "hooks": {
    "UserPromptSubmit": [{ "hooks": [{ "type": "command", "command": "ouija status working" }] }],
    "PostToolUse": [{ "hooks": [{ "type": "command", "command": "ouija status working" }] }],
    "PermissionRequest": [{ "hooks": [{ "type": "command", "command": "ouija status waiting" }] }],
    "Stop": [{ "hooks": [{ "type": "command", "command": "ouija status done" }] }]
  }
}
```

Codex, em `~/.codex/config.toml`, avisa quando a vez dele acaba:

```toml
notify = ["ouija", "status", "done"]
```

Qualquer outro agente: rode os mesmos comandos a partir dos hooks que ele tiver,
no começo do trabalho, quando pedir uma aprovação e no fim.

## Alternar entre tabuleiro e terminal {#move-between-board-and-terminal}

A linha de status diz para onde vão as suas teclas:

- **TERMINAL**: para o programa. O ouija fica só com o `Ctrl+Q`, que volta ao
  tabuleiro, e estes atalhos `Alt+Shift`:

  | Atalho | Faz |
  |---|---|
  | `Alt+Shift+←` `→` / `↑` `↓` | Trocar de aba / projeto |
  | `Alt+Shift+A` | Ir até o agente que precisa de você |
  | `Alt+Shift+Z` | Dar zoom num terminal de uma aba com split |
  | `Alt+Shift+T` | Trazer de volta a última aba fechada |
  | `Alt+Shift+F` | Ir para um projeto ou aba pelo nome |
  | `Alt+Shift+S` | Buscar texto na saída |
  | `Alt+Shift+I` | Abrir o que os agentes avisaram |
  | `Alt+Shift+O` | Abrir o Limbo |
  | `Alt+Shift+E` | Ver os arquivos do projeto |
  | `Alt+Shift+G` | Revisar e commitar mudanças |
  | `Alt+Shift+D` | Ver seus containers |
  | `Alt+Shift+L` | Escrever notas para a aba |
  | `Alt+Shift+W` | Ligar ou desligar plugins |

  Num Mac, `Alt` é a tecla Option, e o ouija escreve os atalhos assim nas próprias
  telas: `Option+Shift+A`, `Option+Shift+Z` e assim por diante. Veja
  [Num Mac](#on-a-mac) se eles não fizerem nada.

- **BOARD**: para o ouija. Ande com as setas, e aperte `?` para ver todas as
  teclas.

O mouse funciona nos dois. Numa janela pequena, a barra lateral não consegue
mostrar todos os projetos ou agentes: `↑2 ↓3` ao lado de um título conta os que
estão acima e abaixo, e a roda sobre a lista rola até eles, assim como arrastar a
barra na borda direita dela. A roda volta pela saída de um terminal; programas que
pedem o mouse o recebem no lugar. Um terminal com histórico mostra uma barra à
direita do texto: clique nela para rolar até ali, ou arraste. Isso funciona com
qualquer programa, assim como `Shift+PgUp` / `Shift+PgDn` e `Shift+roda`.

### Num Mac {#on-a-mac}

O Linux e o Windows mandam o `Alt` para o programa como ele é. Num Mac, a tecla
Option digita símbolos (`Option+Shift+W` digita `„`), e um terminal só a manda
como `Alt` se você pedir. Até lá, os atalhos `Alt+Shift` não fazem nada; na
primeira vez que o ouija vê a Option digitando um símbolo, ele avisa na linha de
status, com a configuração do seu terminal. As mesmas ações nunca precisam disso:
aperte `Ctrl+Q`, depois a letra do tabuleiro.

| Terminal | Configuração |
|---|---|
| Ghostty | `macos-option-as-alt = true` (ou `left`, para manter a Option da direita para símbolos) |
| iTerm2 | Profiles › Keys › **Left Option key: Esc+** |
| Terminal | Ajustes › Perfis › Teclado › **Usar Option como tecla Meta** |
| kitty | `macos_option_as_alt yes` |

## Copiar texto {#copy-text}

Arraste sobre o texto de um terminal e solte: o que ficou marcado é copiado. A
seleção fica dentro daquele terminal, e a tela dele fica parada enquanto você
arrasta. Depois de copiado, ele continua marcado, por cima do que a tela mostrar
até lá, até você apertar uma tecla, clicar ou girar a roda.

- Segure o mouse na borda de cima ou de baixo do terminal, ou além dela, e a tela
  rola e continua selecionando pela saída anterior. Solte para copiar tudo.
- As linhas quebram onde quebram na tela.
- Os agentes recebem os seus cliques como antes, mas arrastar sobre eles
  seleciona. O Claude Code em tela cheia (`"tui": "fullscreen"`) é a exceção: ele
  guarda o próprio histórico, que o ouija não enxerga, então o arraste é do
  Claude. Arraste até o topo ou o pé da tela dele e ele rola e continua
  selecionando, e depois copia tudo. Outros programas que pedem o mouse, como
  editores, também ficam com o arraste: use o deles, ou segure `Shift`.
- Clique com o botão direito no que você acabou de copiar para **Send to liber**
  (ou aperte `S`): o texto vai para o fim da página do [liber](#keep-notes-in-liber)
  da aba, em linhas próprias, e a página abre ali para você ler (`Esc` fecha). O
  terminal não vê o clique. Uma tecla, outro clique ou a roda, e a seleção é
  esquecida, então o botão direito volta a ser do programa. Uma página cheia, ou o
  liber desligado, avisa e não recebe nada.
  Onde um programa fica com o arraste, como o Claude Code em tela cheia, o ouija
  não vê o que ele copiou. Ele vê por onde o arraste passou, então um clique com
  o botão direito ali lê a área de transferência do sistema, só nessa hora, e
  mostra a primeira linha no menu antes de escrever qualquer coisa. Isso precisa
  de `wl-paste`, `xclip`, `xsel` ou `pbpaste`; sem nenhum, o menu diz que não
  consegue ler a área de transferência.
- `Shift`+arrastar seleciona com o seu próprio terminal (na maioria dos
  terminais), por tudo o que está na tela.

O ouija copia pela área de transferência do sistema e pelo terminal (OSC 52), o
que também funciona via SSH onde o terminal permite. Nada precisa ser instalado:
no Linux o ouija usa `wl-clipboard`, `xclip` ou `xsel` se houver um, e se não
guarda o texto ele mesmo, pelo X11 ou pelo XWayland. Onde não consegue, como via
SSH num terminal sem OSC 52, ele avisa: aí `Shift`+arrastar seleciona com o seu
terminal.

A lista completa está na [referência da CLI](../reference/cli.md#ouija).

## Fechar coisas {#close-things}

Todo projeto, aba e terminal tem um `×`. Quando algo nele ainda está rodando, o
ouija pergunta antes, com **Cancel** selecionado. Aperte `y` para seguir. Remover
um projeto o tira da lista e encerra os terminais dele; os seus arquivos ficam.

<p align="center">
  <img src="../../assets/screens/workspace-delete.png" alt="A pergunta feita antes de remover um projeto: quantos terminais terminam, e que os arquivos não são tocados" width="800">
</p>

Quando o programa de um terminal termina, como quando você digita `exit` no shell
dele, o terminal fecha do mesmo jeito, sem pergunta: o último terminal de uma aba
fecha a aba, e a última aba fecha o projeto. Uma aba fechada assim pode ser
[trazida de volta](#bring-back-a-closed-tab). Três coisas ficam abertas, mostrando
`(exited)`, para você poder ler o que está nelas:

- o último terminal de uma aba fixada, e o da única aba de um projeto fixado;
- um comando que não iniciou, que mostra por quê;
- um programa que terminou até três segundos depois de iniciar, o que quer dizer
  que ele falhou ao iniciar, por exemplo um shell com um erro no arquivo rc.

## Voltar depois {#come-back-later}

O ouija salva os projetos, as abas deles, os nomes que você deu, a pasta de cada
terminal, o agente que rodava nele e as flags que você passou. A próxima execução
abre no projeto em que você estava e **inicia todos os agentes de novo**, em vista
ou não, retomando a conversa de cada um:

| Agente | Iniciado de novo com |
|---|---|
| `claude` | `claude --resume <id>`, a própria conversa; `claude --continue` onde o ouija não consegue saber qual |
| `opencode` | `opencode --continue` |
| `codex` | `codex resume --last` |
| `ouija` | `ouija chat --continue` |
| `aider` | `aider --restore-chat-history` |
| `copilot` | `copilot --continue` |
| `cursor-agent` | `cursor-agent resume` |
| `gemini` | `gemini --resume latest` |
| `crush` | `crush --continue` |
| `amp` | `amp`, sem conversa |
| `agy` | `agy --continue` (Antigravity) |
| `goose` | `goose session --resume` |
| `qwen` | `qwen --continue` |
| `kimi` | `kimi --continue` |

Qualquer outro agente: `ouija agents add my-agent` (veja [`ouija agents`](../reference/cli.md#ouija-agents-list--add-name--remove-name)),
ou `"agents": ["my-agent"]` na configuração (veja o
[schema de configuração](../reference/config-schema.md)). O workspace passa a
listá-lo como os outros a partir da próxima vez que abrir, e o inicia de novo por
esse nome, sem conversa para retomar.

Se você inicia um agente com outro nome, como um alias `claude2` ou `codex2` para
uma segunda conta, o ouija o inicia de novo por esse nome. Ele lê o nome da linha
que você digita no shell, e só guarda um que contenha o nome do próprio agente,
como `claude-work` ou `mycodex`; um alias como `cc` não é reconhecido. O programa
que roda ainda precisa ter o nome do agente: um script ou link que mantém outro
não é visto como agente.

As flags que você digita depois do nome de um agente voltam com ele, para
qualquer agente: `claude --model opus` volta como `claude --model opus --continue`,
e um agente que você iniciou com uma flag que desliga os pedidos de permissão,
como o `--dangerously-skip-permissions` do Claude Code, volta sem pedir
permissão, sem confirmação do ouija. Um agente que você iniciou sem elas volta sem
elas.

Só flags simples são guardadas, e o único valor que uma flag recebe: letras,
dígitos e `_ . / : @ , + - =`. A leitura para na primeira palavra que for outra
coisa, como uma aspa, um `;` ou `$(…)`, ou num prompt. Onde uma palavra depois de
uma flag poderia ser o valor dela ou o começo de um prompt, a flag fica de fora,
para uma tarefa nunca ser enviada de novo. As flags que desligam as perguntas ou o
sandbox de um agente não recebem valor, então são mantidas antes de um prompt: as
que têm no nome `dangerously`, `yolo`, `bypass`, `skip-permissions`,
`auto-approve`, `always-approve` ou `no-sandbox`.

As flags que escolhem a conversa ou não abrem o agente (`--resume`, `--continue`,
`-p`, `--help`…) nunca são guardadas, nem variáveis. As flags vão logo depois do
nome do agente, antes do que o ouija adiciona para retomar, como em
`codex --yolo resume --last`. Um arquivo salvo com qualquer outra coisa nele tem
todas as flags ignoradas.

Para o `claude`, o ouija procura a conversa em `~/.claude` e nas outras pastas do
seu home com nome `.claude…`. Uma segunda conta guardada em outro lugar retoma a
conversa mais recente.

Um agente de que você saiu antes de fechar o ouija não é iniciado de novo. Com
exceção do `claude`, dois terminais de um mesmo agente na mesma pasta retomariam a
mesma conversa, a mais recente, e escreveriam nela ao mesmo tempo: só um deles
inicia, e o outro fica dormindo, com um aviso, até você entrar nele. Um agente que
já está rodando conta como o primeiro. Os comandos para agentes que não são
`claude`, `opencode` e `ouija` vêm da documentação deles e não foram testados.

O comando é digitado no shell quando ele fica quieto e mostra o prompt, para que
um arquivo de inicialização que pergunta algo antes, como um aviso de
atualização, não tome o comando como resposta. Um shell com um prompt que o ouija
não reconhece o recebe depois de três segundos de silêncio, e qualquer shell
depois de oito. Se você digitar no terminal antes disso, nada mais é digitado por
você.

Um agente só é iniciado de novo na pasta em que rodava. Um cuja pasta o ouija não
conseguiu ler, como um programa rodando como administrador no Windows, não é
iniciado de novo. Se uma pasta não existe mais, o terminal dela volta dormindo, e
o agente inicia numa próxima vez, quando a pasta voltar. Entrar nesse terminal
antes disso abre um shell na pasta em que o ouija foi iniciado e esquece o agente.

Os outros terminais voltam **dormindo**: cada um só abre quando você entra na aba
dele, na pasta em que estava. Outros programas não são reiniciados.

Só um workspace fica aberto por vez. Um segundo `ouija` avisa isso e sai; outros
comandos, como `ouija chat`, continuam rodando.

Fechar o ouija, ou um terminal, encerra todos os processos nele: primeiro eles
recebem o pedido para terminar, como um terminal fechado faria, e um terço de
segundo depois o que sobrou é morto, no grupo do shell e no que roda em primeiro
plano. Um programa que inicia uma sessão própria, como um daemon, não é
alcançado. No Windows, o ouija encerra o programa que iniciou, e não cada processo
embaixo dele. O arquivo que ele salva, e onde fica, estão na
[referência da CLI](../reference/cli.md#ouija).

## Relatar um problema ou mandar feedback {#report-a-problem-or-send-feedback}

Aperte `F`, ou clique em **feedback** no pé da barra lateral. O ouija mostra o que
o relato leva, e **Open** leva você a uma issue nova no GitHub, que você lê e
envia você mesmo; isso precisa de uma conta no GitHub. Ele leva a versão do ouija,
o sistema, o nome do terminal e os nomes dos agentes abertos que o ouija conhece,
nunca os que você adicionou, e nada das suas sessões. Sem navegador, o ouija copia
o link e o mostra.

## Conhecer os limites {#know-the-limits}

Algo não funciona como descrito aqui? Veja
[Resolver problemas comuns](troubleshooting.md).

- **Sem sandbox.** Os programas rodam com as suas próprias permissões. Veja
  [Segurança](../explanation/security.md#the-workspace-is-not-confined).
- **Agentes no macOS e no Windows não foram testados.** O ouija procura por eles
  lá também, mas só o Linux foi usado com agentes de verdade. O Windows não diz
  qual programa está em primeiro plano, então um deixado em segundo plano também
  aparece na lista.
- **Os estados dos agentes são uma leitura da tela**, a não ser que o agente
  [diga o que faz](#let-the-agent-say-what-it-does).
- **Teclas que o seu terminal guarda para si** nunca chegam ao ouija. Confira os
  atalhos do seu terminal se uma não fizer nada.
- Alguns emoji formados por vários caracteres podem deslocar a borda de um
  terminal.
