<!-- translated from docs/tutorial/getting-started.md sha256:af59337f0882 -->
# Primeros pasos

> De cero a tus agentes trabajando lado a lado en pocos minutos. Audience: user

Con los pasos 1 a 6 ya estás trabajando. El resto es opcional.

## 1. Instala ouija {#1-install-ouija}

Ejecuta en una terminal la línea de tu sistema.

**Linux y macOS:**

```sh
curl -fsSL https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.sh | sh
```

**Windows**, en PowerShell:

```powershell
irm https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.ps1 | iex
```

Compruébalo con `ouija version`. ¿No lo encuentra, o quieres compilarlo desde el
código fuente? Mira [Instalar](../how-to/install.md).

## 2. Abre ouija {#2-open-ouija}

A partir de aquí trabajas **dentro de ouija**: sus terminales ejecutan tus
agentes y cualquier otro comando, como `git` o `npm`.

1. Ejecuta `ouija`.
2. Haz clic en **+ New project** o pulsa `Enter`. Se abre una terminal dentro de ouija.
3. En esa terminal, ve a tu proyecto:

   ```sh
   cd /ruta/a/tu/proyecto
   ```

## 3. Instala un agente {#3-install-an-agent}

ouija no trae ningún agente. ¿Ya tienes uno? Ve al paso 4. Si no, instala uno en
la terminal que acabas de abrir e inicia sesión en él una vez:

| Agente | Comando | Instalación |
|---|---|---|
| Claude Code | `claude` | [code.claude.com](https://code.claude.com/docs/en/setup) |
| Codex | `codex` | [OpenAI](https://learn.chatgpt.com/docs/codex/cli) |
| OpenCode | `opencode` | [opencode.ai](https://opencode.ai/docs) |
| Antigravity | `agy` | [antigravity.google](https://antigravity.google/cli) |
| aider | `aider` | [aider.chat](https://aider.chat/docs/install.html) |

Cualquier otro agente que funcione en una terminal también sirve.

## 4. Inicia tu agente {#4-start-your-agent}

En la misma terminal, escribe su comando de la tabla, como `claude`, y pulsa
`Enter`. Aparece en la barra lateral, en **AGENTS**.

¿`command not found`? ¿Lo acabas de instalar? Abre una terminal nueva (`Ctrl+Q`,
luego `s`). Si no, mira el paso 3.

## 5. Revisa lo que cambió {#5-review-what-it-changed}

1. Pulsa `Ctrl+Q`, luego `g`. Se abre el panel **changes**.
2. `↑` y `↓` recorren los archivos. `Space` marca uno, `c` escribe el mensaje,
   `Enter` hace el commit.
3. `Esc` cierra el panel.

## 6. Añade un segundo agente y vuelve más tarde {#6-add-a-second-agent-and-come-back}

1. Al cerrar el panel volviste al tablero. Pulsa `t`: se abre una pestaña nueva
   con una terminal. Escribe ahí el comando de otro agente, como `codex`.
2. Sal con `Ctrl+Q`, `q`, `y`.
3. Ejecuta `ouija` otra vez. Tu proyecto vuelve, y cada agente retoma su
   conversación donde la dejó.

Es todo lo que necesitas. Lo demás está en
[Usar el workspace](../how-to/workspace.md).

## 7. (Opcional) El agente propio de ouija {#7-optional-ouijas-own-agent}

ouija también trae un agente propio, que llama a un modelo por su cuenta.
Configura un proveedor una vez, con una API key, u Ollama, sin ninguna:

```sh
ouija setup     # elige proveedor, key y modelo
ouija doctor    # comprueba que funciona
```

Después, en tu proyecto:

```sh
ouija chat                                  # habla con él
ouija task "propose a refactor plan"        # o ejecuta un totem
ouija mcp install                           # o llámalo desde tu editor
```

Detalles: [Chat](../how-to/chat.md), [Ejecutar un totem](../how-to/run-totems.md),
[Integración MCP](../how-to/integrate-mcp.md).

## Adónde ir ahora {#where-to-go-next}

| Si quieres… | Lee |
|---|---|
| Conocer bien el workspace | [Usar el workspace](../how-to/workspace.md) |
| Arreglar algo que no funciona | [Resolver problemas comunes](../how-to/troubleshooting.md) |
| Conocer cada comando y flag | [Referencia de la CLI](../reference/cli.md) |
| Escribir tu propio agente (totem) | [Crear un totem](../how-to/add-totem.md) |
