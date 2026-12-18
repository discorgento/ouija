<!-- translated from docs/how-to/troubleshooting.md sha256:95e3ff3ecae6 -->
# Resolver problemas comuns

> O que conferir quando o workspace não faz o que você espera. Audience: user

Comece com `ouija doctor`, rodado num terminal do workspace. Ele olha a sua
instalação, os ícones e se o ouija escuta o que um agente diz, e mostra o comando
que corrige o que encontrar.

| O que você vê | Vá para |
|---|---|
| `ouija: command not found` | [O comando não é encontrado](#the-command-is-not-found) |
| `Alt+Shift` e uma letra não faz nada, ou digita um símbolo | [Uma tecla não faz nada](#a-key-does-nothing) |
| Um agente aparece como pronto enquanto trabalha, ou o contrário | [Um agente mostra o estado errado](#an-agent-shows-the-wrong-state) |
| Quadrados no lugar dos ícones | [Os ícones são quadrados ou símbolos simples](#the-icons-are-squares-or-plain-symbols) |
| Um plugin não tem botão | [Falta um plugin](#a-plugin-is-missing) |
| Um agente voltou sem a conversa, ou não voltou | [Um agente não voltou](#an-agent-did-not-come-back) |
| O que você seleciona arrastando não é copiado | [Copiar não funciona](#copying-does-not-work) |
| Nenhum som quando um agente termina | [Não tem som](#there-is-no-sound) |

## O comando não é encontrado {#the-command-is-not-found}

O ouija está instalado, mas a pasta dele não está no seu `PATH`, ou o terminal
foi aberto antes de ela ser adicionada. Abra um terminal novo primeiro. Se ainda
não encontrar, rode o ouija pelo caminho completo e deixe que ele se adicione:

```sh
~/.local/bin/ouija install
```

Instalou do código-fonte ou em outra pasta? Veja [Instalar](install.md#install-the-cli).

## Uma tecla não faz nada {#a-key-does-nothing}

- **Num Mac**, a tecla Option digita símbolos até o terminal ser configurado para
  enviá-la como `Alt`. [Uma configuração](workspace.md#on-a-mac) resolve, e há uma
  tabela para cada terminal.
- **No Linux e no Windows**, o seu terminal ou o seu desktop podem ficar com as
  teclas para si, e elas nunca chegam ao ouija. Procure `Alt+Shift` nos atalhos
  dos dois.
- **Em todo caso**, a mesma ação está no tabuleiro: aperte `Ctrl+Q`, depois a
  letra dela. `?` ali lista todas.

Um plugin desligado também não tem teclas: veja [abaixo](#a-plugin-is-missing).

## Um agente mostra o estado errado {#an-agent-shows-the-wrong-state}

O ouija lê a tela de um agente para saber o que ele está fazendo, então pode
errar, principalmente com um agente que trabalha sem desenhar nada. Deixe que o
próprio agente diga, com [`ouija status` nos hooks dele](workspace.md#let-the-agent-say-what-it-does):
assim a tela dele não é lida.

Um agente que não aparece na lista **AGENTS** é um que o ouija não conhece, ou um
alias sem o nome do agente, como `cc`. Adicione-o pelo nome:

```sh
ouija agents add my-agent
```

O workspace passa a listá-lo na próxima vez que abrir.

## Os ícones são quadrados ou símbolos simples {#the-icons-are-squares-or-plain-symbols}

Rode `ouija doctor` e leia a linha **icons**: ela diz por que o ouija desenha o
que desenha.

- **Quadrados** logo depois de instalar a fonte: o terminal ainda não a leu.
  Feche todas as janelas dele e abra de novo.
- **Símbolos simples**: o ouija não sabe que o seu terminal tem os ícones. Eles
  funcionam do mesmo jeito. `ouija font install` instala uma fonte para eles,
  onde isso ajuda.
- **Num Mac**, os passos dependem do terminal, e o iTerm2 e o VS Code precisam de
  alguns feitos na mão: veja [Num Mac](icons.md#on-a-mac).

Mais em [Ícones mais nítidos](install.md#sharper-icons-optional).

## Falta um plugin {#a-plugin-is-missing}

Aperte `w` no tabuleiro, ou clique em **plugins**. A janela diz quais estão
desligados, e por que um ligado não mostra botão:

- **changes** precisa de um projeto que seja um repositório git.
- **docker** precisa do comando `docker` no seu `PATH`.

## Um agente não voltou {#an-agent-did-not-come-back}

O ouija só inicia um agente de novo se ele estava rodando quando o ouija fechou,
e só na pasta em que rodava. Estes são os motivos comuns para ele não voltar, ou
voltar em outra conversa:

- Você tinha saído do agente antes de fechar o ouija.
- A pasta dele não existe mais. O terminal fica dormindo, e o agente inicia numa
  próxima vez, quando a pasta voltar.
- Outro terminal roda o mesmo agente na mesma pasta. Com exceção do `claude`, os
  dois escreveriam numa mesma conversa, então o segundo fica dormindo até você
  entrar nele.
- O ouija não tem como retomar aquele agente, então ele começa sem conversa.

Com o que cada agente é iniciado está em [Voltar depois](workspace.md#come-back-later).

## Copiar não funciona {#copying-does-not-work}

- **Via SSH**, a cópia passa pelo seu terminal (OSC 52). Alguns terminais não têm
  isso, e outros pedem que você permita nas configurações.
- **Num programa que usa o mouse**, como um editor, o arraste é dele.

Nos dois casos, segure `Shift` enquanto arrasta: o seu próprio terminal seleciona,
e a tecla de copiar de sempre funciona. Veja [Copiar texto](workspace.md#copy-text).

## Não tem som {#there-is-no-sound}

Olhe o título **AGENTS**. `off` quer dizer que está mudo: aperte `m` no tabuleiro.
A escadinha é o volume: `]` aumenta e toca uma amostra.

O ouija fica em silêncio de propósito para o terminal em que você está digitando.
Onde o sistema não tem áudio, como via SSH, só toca o sino do seu terminal.

## Ainda travado {#still-stuck}

Abra uma [issue](https://github.com/discorgento/ouija/issues) com o que
`ouija version` e `ouija doctor` mostram, o seu sistema e o seu terminal. Leia a
saída antes e tire o que você não compartilharia.
