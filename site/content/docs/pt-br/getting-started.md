<!-- translated from docs/tutorial/getting-started.md sha256:af59337f0882 -->
# Primeiros passos

> Do zero aos seus agentes rodando lado a lado em poucos minutos. Audience: user

Os passos 1 a 6 já deixam você trabalhando. O resto é opcional.

## 1. Instale o ouija {#1-install-ouija}

Rode no terminal a linha do seu sistema.

**Linux e macOS:**

```sh
curl -fsSL https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.sh | sh
```

**Windows**, no PowerShell:

```powershell
irm https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.ps1 | iex
```

Confira com `ouija version`. Comando não encontrado, ou quer compilar do código-fonte?
Veja [Instalar](../how-to/install.md).

## 2. Abra o ouija {#2-open-ouija}

Daqui em diante, você trabalha **dentro do ouija**: os terminais dele rodam seus
agentes e qualquer outro comando, como `git` ou `npm`.

1. Rode `ouija`.
2. Clique em **+ New project** ou aperte `Enter`. Um terminal abre dentro do ouija.
3. Nesse terminal, vá para o seu projeto:

   ```sh
   cd /caminho/do/seu/projeto
   ```

## 3. Instale um agente {#3-install-an-agent}

O ouija não vem com nenhum agente. Já tem um? Vá para o passo 4. Se não, instale
um no terminal que você acabou de abrir e faça login nele uma vez:

| Agente | Comando | Instalação |
|---|---|---|
| Claude Code | `claude` | [code.claude.com](https://code.claude.com/docs/en/setup) |
| Codex | `codex` | [OpenAI](https://learn.chatgpt.com/docs/codex/cli) |
| OpenCode | `opencode` | [opencode.ai](https://opencode.ai/docs) |
| Antigravity | `agy` | [antigravity.google](https://antigravity.google/cli) |
| aider | `aider` | [aider.chat](https://aider.chat/docs/install.html) |

Qualquer outro agente que rode num terminal também funciona.

## 4. Inicie seu agente {#4-start-your-agent}

No mesmo terminal, digite o comando dele da tabela, como `claude`, e aperte
`Enter`. Ele aparece na barra lateral, em **AGENTS**.

`command not found`? Acabou de instalar? Abra um terminal novo (`Ctrl+Q`, depois
`s`). Se não, veja o passo 3.

## 5. Revise o que ele mudou {#5-review-what-it-changed}

1. Aperte `Ctrl+Q`, depois `g`. O painel **changes** abre.
2. `↑` e `↓` passam pelos arquivos. `Space` marca um, `c` escreve a mensagem,
   `Enter` faz o commit.
3. `Esc` fecha o painel.

## 6. Adicione um segundo agente e volte depois {#6-add-a-second-agent-and-come-back}

1. Ao fechar o painel, você voltou ao tabuleiro. Aperte `t`: uma aba nova abre com
   um terminal. Digite ali o comando de outro agente, como `codex`.
2. Saia com `Ctrl+Q`, `q`, `y`.
3. Rode `ouija` de novo. Seu projeto volta, e cada agente retoma a conversa de
   onde parou.

É tudo de que você precisa. O resto está em
[Usar o workspace](../how-to/workspace.md).

## 7. (Opcional) O agente próprio do ouija {#7-optional-ouijas-own-agent}

O ouija também traz um agente próprio, que chama um modelo por conta própria.
Configure um provedor uma vez, com uma API key, ou o Ollama, sem nenhuma:

```sh
ouija setup     # escolha provedor, key e modelo
ouija doctor    # confira se funciona
```

Depois, no seu projeto:

```sh
ouija chat                                  # converse com ele
ouija task "propose a refactor plan"        # ou rode um totem
ouija mcp install                           # ou chame-o do seu editor
```

Detalhes: [Chat](../how-to/chat.md), [Rodar um totem](../how-to/run-totems.md),
[Integração MCP](../how-to/integrate-mcp.md).

## Para onde ir agora {#where-to-go-next}

| Se você quer… | Leia |
|---|---|
| Conhecer bem o workspace | [Usar o workspace](../how-to/workspace.md) |
| Resolver algo que não funciona | [Resolver problemas comuns](../how-to/troubleshooting.md) |
| Conhecer cada comando e flag | [Referência da CLI](../reference/cli.md) |
| Escrever seu próprio agente (totem) | [Criar um totem](../how-to/add-totem.md) |
