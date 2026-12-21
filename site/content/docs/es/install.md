<!-- translated from docs/how-to/install.md sha256:82c275f6d7f4 -->
# Instalar

> Cómo instalar ouija. Audience: user

Ejecuta [un comando](#the-quick-way) o [pídeselo a tu agente](#let-your-agent-install-it).
El resto de la página es para cuando lo necesites.

## La forma rápida {#the-quick-way}

Un comando. Sin root ni permisos de administrador, sin Go, sin cuenta.

**Linux y macOS**

```sh
curl -fsSL https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.sh | sh
```

**Windows (PowerShell)**

```powershell
irm https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.ps1 | iex
```

Hace hasta tres preguntas cortas: tu `PATH`, la fuente de iconos y si también
quieres el chat propio de ouija. Puedes pulsar `Enter` en todas. Después abre una
terminal **nueva** y ejecuta:

```sh
cd ruta/a/tu-proyecto
ouija
```

ouija no trae ningún agente. Para ejecutar uno en él, instala también su CLI,
como Claude Code (`claude`), Codex (`codex`) u OpenCode (`opencode`): la lista,
con la página de instalación de cada uno, está en
[Primeros pasos](../tutorial/getting-started.md#3-install-an-agent).

## Deja que tu agente lo instale {#let-your-agent-install-it}

Con un agente de código ya en marcha (Claude Code, Codex, OpenCode, Antigravity,
aider…), pégale esto:

```text
Install ouija on this machine, following the section "Let your agent install it"
of https://raw.githubusercontent.com/discorgento/ouija/main/docs/how-to/install.md
```

El resto de esta sección está escrito para el agente, que lee la versión en
inglés del enlace de arriba.

**1. Ejecuta el instalador sin preguntas.** No necesita root, descarga la release
más reciente, la comprueba con su `SHA256SUMS` y pone `ouija` y `ouija-mcp` en una
carpeta del usuario.

```sh
# Linux, macOS: instala en ~/.local/bin
curl -fsSL https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.sh | sh -s -- --no-prompt
```

```powershell
# Windows (PowerShell): instala en %LOCALAPPDATA%\Programs\ouija
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.ps1))) -NoPrompt -AddToPath
```

**2. Ponlo en el `PATH`.** En Windows ya lo hizo `-AddToPath`. En Linux y macOS
el instalador no cambia nada sin que se lo pidan: si la carpeta no está en el
`PATH`, muestra la línea que hay que añadir y el archivo donde va. Pregunta al
usuario antes de añadirla.

**3. Compruébalo**, con la ruta completa, ya que esta shell puede no tener el
`PATH` nuevo:

```sh
~/.local/bin/ouija version
```

**4. Dile al usuario** que abra una terminal nueva, vaya a la carpeta de un
proyecto y ejecute `ouija`.

Reglas para el agente:

- No ejecutes `ouija` sin argumentos: es un programa a pantalla completa para el
  usuario y bloquearía tu shell.
- No ejecutes `ouija setup` ni pidas una API key. El workspace no necesita
  ninguna; el chat opcional sí, y la introduce el propio usuario.
- No uses `sudo` y no instales Go: una release no necesita ninguno de los dos.
- La fuente de iconos es opcional. Instálala solo si el usuario lo pide, con
  `ouija font install`, y dile que reinicie su terminal.

## Comprobar {#verify}

```sh
ouija version
# ouija 1.2.3 — una release; un build desde el código fuente antes de la primera release dice 0.0.0
```

## Actualizaciones {#updates}

Una release instalada se actualiza sola. Cuando la barra lateral diga
**Update ready**, pulsa `u` en el tablero o haz clic en el aviso. Para hacerlo a
mano:

```sh
ouija update              # instala la release más reciente
ouija update --check      # solo dice si hay una
ouija update --rollback   # devuelve la versión que reemplazó la última actualización
```

[Cómo funcionan las actualizaciones](#how-updates-work) explica cuándo busca, qué
comprueba y cómo desactivarlo.

### Volver a una versión anterior {#go-back-to-an-earlier-version}

Una actualización guarda los binarios que reemplaza junto a los nuevos, como
`.previous-ouija` y `.previous-ouija-mcp`. `ouija update --rollback` los vuelve a
poner. La versión que dejas no se reinstala ni se anuncia sola; la siguiente
release después de ella sí. `ouija update` instala la más reciente de todos
modos. Si el `ouija` nuevo ni siquiera arranca, vuelve a poner el guardado a mano:

```sh
cd ~/.local/bin && cp .previous-ouija ouija && cp .previous-ouija-mcp ouija-mcp
```

Solo se guarda una versión anterior. Para una más antigua, pídesela al script de
instalación (`--version 1.2.0`, `-Version` en Windows). Una versión elegida así
se queda: ouija solo avisa de releases nuevas hasta que `ouija update`, o una
instalación de la más reciente, la libere.

## Desinstalar {#uninstall}

`ouija uninstall` elimina los programas `ouija` y `ouija-mcp`, la línea que puso
su carpeta en tu `PATH` (la entrada del `PATH` del usuario, en Windows) y la
fuente de iconos. Pregunta antes (`--yes` se salta la pregunta). Tu configuración
y tus proyectos se quedan, y te dice dónde están, por si quieres borrarlos también.

## Iconos más nítidos (opcional) {#sharper-icons-optional}

ouija funciona sin ellos. Con una [Nerd Font](https://www.nerdfonts.com/) los
iconos se ven más nítidos, y un comando la instala:

```sh
ouija font install
```

Después cierra todas las ventanas de la terminal y vuelve a abrirla.
[Iconos](icons.md) dice qué terminales los muestran, qué cambia el comando, cómo
deshacerlo y qué hacer en un Mac.

## Requisitos {#requirements}

- Nada, para instalar una release con [la forma rápida](#the-quick-way): el
  script y el archivo lo llevan todo.
- **Go 1.27+**, solo para compilar desde el código fuente. ouija usa `iter.Seq2`,
  `log/slog`, `slices`, `errors.Join`, `clear` y `range-over-int`.
- Para el workspace, solo los agentes que quieras ejecutar en él, instalados y
  con la sesión iniciada ([cuáles, y dónde conseguirlos](../tutorial/getting-started.md#3-install-an-agent)).
- Para el chat opcional y los totems, al menos un proveedor configurado (el
  servicio que ejecuta el modelo): una API key introducida con `ouija setup`, o un
  Ollama local, que no necesita key. El instalador ofrece este paso; saltarlo no
  le quita nada al workspace.
- `make` (opcional). Cada target tiene un equivalente en `go` puro.
- **Windows:** la herramienta `bash` necesita una shell POSIX en el `PATH`, como
  el `sh.exe` que instala [Git for Windows](https://gitforwindows.org). Sin ella,
  ouija rechaza cada llamada a bash y dice por qué; las demás herramientas siguen
  funcionando. "Edit in $EDITOR" abre el Bloc de notas, salvo que `EDITOR` esté
  definido.

`go.mod` declara las dependencias de runtime, y Go las descarga solo, así que no
instalas nada a mano. Son el stack de Charm para la TUI, `alecthomas/chroma` para
el resaltado de sintaxis, `atotto/clipboard` para copiar, `mvdan.cc/sh/v3` para
interpretar bash, `landlock-lsm/go-landlock` para el sandbox de bash en Linux,
`golang.org/x/sync` y `x/sys`, `charmbracelet/x/xpty` y `x/vt` para las terminales
del workspace, `ebitengine/oto` para sus sonidos y `jezek/xgb` para copiar a
través de X11; todo lo demás es la biblioteca estándar.
[Convenciones](contribute.md#dependencies) da la lista completa y el motivo de
cada una.

## Archivos precompilados (sin Go) {#pre-built-archives-no-go-needed}

El CI compila cada [GitHub Release](https://github.com/discorgento/ouija/releases).
Cada release trae un archivo `SHA256SUMS` y un archivo por plataforma, con el
nombre de la versión:

- `ouija_<version>_<os>_<arch>.tar.gz` para Linux y macOS (amd64, arm64)
- `ouija_<version>_windows_amd64.zip` para Windows

(La `v0.1.0` usaba `ouija-<os>-<arch>.tar.gz`.)

Cada archivo contiene `ouija` y `ouija-mcp` (`.exe` en Windows), más los archivos
`LICENSE`, `THIRD_PARTY_NOTICES.md` y `THIRD_PARTY_LICENSES.txt`. El último
reproduce el texto completo de la licencia de cada módulo Go enlazado en los
binarios, como piden esas licencias cuando los binarios se redistribuyen.

ouija es un programa de terminal, sin ventana de instalación ni icono de app.
Con `ouija` en tu `PATH`, está instalado, y lo ejecutas desde una terminal.

### Linux y macOS {#linux-and-macos}

Ejecuta un comando; no necesita root:

```sh
curl -fsSL https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.sh | sh
```

El script elige el archivo de tu sistema y CPU en la release estable más reciente
(pre-releases solo con `--prerelease`), lo comprueba con `SHA256SUMS` y pone
`ouija` y `ouija-mcp` en `~/.local/bin`, en los pasos 1 a 3 de 6 (descargar, con
barra de progreso, comprobar, instalar).

En una terminal, después pasa a `ouija install`, que sigue con el mismo aspecto
(pasos 4 a 6), dibujado como `ouija setup`:

4. **PATH.** Si añadir esa carpeta a tu `PATH`, cuando aún no está (en
   `~/.zshrc`, `~/.bashrc` (`~/.bash_profile` en macOS) o
   `~/.config/fish/conf.d/ouija.fish`), para que `ouija` funcione en cualquier
   terminal nueva.
5. **Iconos.** Si instalar la [fuente de iconos](#sharper-icons-optional), cuando
   ouija está seguro de que tu terminal los mostrará (Windows Terminal, Terminal
   en macOS, y GNOME Terminal, Konsole, Alacritty, Terminator y las demás que se
   listan ahí, en Linux). Por defecto es sí, y se salta cuando tu terminal ya
   dibuja los iconos o la fuente ya está instalada. Las demás terminales se quedan
   con los símbolos simples, que todas muestran.
6. **Chat.** Si configurar el asistente de IA integrado de ouija, que ejecuta
   `ouija setup`. Por defecto es ahora no. Solo el asistente y los totems
   necesitan un proveedor; `ouija-mcp` se instala de todos modos, y el asistente
   se puede añadir más tarde con `ouija setup`.

En CI, o con `--no-prompt`, no pregunta nada y muestra qué hacer. Para pasar
opciones (`--version 0.2.0`, `--prerelease`, `--dir <dir>`, `--no-prompt`,
`--with-chat`, `--no-chat`, `--with-font`, `--no-font`,
`--require-provenance`), ponlas después de `sh -s --`. `--dir` tiene que ser una
ruta absoluta (`$HOME/...`, no `~`) sin `"`, `$`, comilla invertida ni `\`.

### Procedencia del build {#build-provenance}

El checksum prueba que el archivo coincide con `SHA256SUMS`, pero los dos vienen
de la misma release. Cada archivo también trae una **atestación de procedencia
del build**, firmada (a través de Sigstore) por el workflow de release de este
repositorio en GitHub Actions: prueba que el archivo se compiló del código de
este repositorio con `.github/workflows/release.yml` ejecutándose en `main` (las
releases solo salen de pushes a `main` o, cuando una quedó como borrador,
ejecutando ese workflow a mano en `main`, para un commit de release de `main`).
Así, un archivo cambiado en la página
de la release, uno compilado por cualquier otro workflow o uno compilado por el
workflow de release desde otra branch no pasa la verificación. Cuando la
[GitHub CLI](https://cli.github.com) está instalada y con la sesión iniciada, los
dos instaladores la verifican y se niegan a instalar si falla. Sin `gh`, instalan
solo con el checksum, avisan de que la procedencia **no** se verificó y lo
repiten en la línea final `installed in …`; `--require-provenance`
(`-RequireProvenance` en Windows) hace que se nieguen. Para comprobar un archivo
a mano:

```sh
gh attestation verify ouija_0.5.1_linux_amd64.tar.gz --repo discorgento/ouija \
  --signer-workflow discorgento/ouija/.github/workflows/release.yml \
  --source-ref refs/heads/main
```

GitHub solo firma atestaciones de repositorios públicos. Una release hecha
mientras el repositorio era privado no trae ninguna: el run de su workflow
muestra un aviso, y un instalador que puede comprobar la procedencia la rechaza.

Para instalar a mano, comprueba y extrae el archivo:

```sh
sha256sum -c SHA256SUMS --ignore-missing      # macOS: shasum -a 256 -c --ignore-missing
tar -xzf ouija_0.2.0_linux_amd64.tar.gz       # ouija + ouija-mcp + archivos de licencia
```

Pon los dos binarios en tu `PATH` (mira el último paso más abajo).

### Windows {#windows}

Ejecuta esto en PowerShell; no necesita permisos de administrador:

```powershell
irm https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.ps1 | iex
```

El script descarga el zip de la release estable más reciente, lo comprueba con
`SHA256SUMS` (y la procedencia del build, como arriba) y pone `ouija.exe` y
`ouija-mcp.exe` en `%LOCALAPPDATA%\Programs\ouija`. En una consola, después pasa
a `ouija install`, que pregunta si añadir esa carpeta al `PATH` de tu usuario (en
el registro, sin necesidad de administrador) y si configurar el asistente de IA
integrado de ouija, que ejecuta `ouija setup`. También ofrece los iconos, que
todas las terminales reciben como símbolos simples: mira
[iconos más nítidos](#sharper-icons-optional). Después abre una terminal **nueva**
(Windows Terminal o PowerShell) y ejecuta `ouija` en la carpeta de un proyecto.
Si guardas el script como archivo, acepta `-Version 0.2.0`, `-Prerelease`
(aceptar una pre-release como la más reciente), `-InstallDir <dir>` (una ruta
absoluta, como `C:\tools\ouija`), `-AddToPath` (añadir la carpeta sin preguntar),
`-NoPath` (no tocar nunca el `PATH`), `-WithChat` y `-NoChat` (responder la
pregunta del asistente), `-WithFont` y `-NoFont` (la de la fuente de iconos),
`-NoPrompt` (no preguntar nada: el `PATH` solo cambia con `-AddToPath`) y
`-RequireProvenance`.

Para instalar a mano, descarga el zip y extráelo (el Explorador lo abre). Después
añade la carpeta que contiene `ouija.exe` a tu `PATH` en *Configuración →
Sistema → Información → Configuración avanzada del sistema → Variables de
entorno*. La herramienta `bash` también necesita
[Git for Windows](https://gitforwindows.org), como explican los requisitos de
arriba.

## Instalar la CLI {#install-the-cli}

```sh
go install ./cmd/ouija
```

Ejecútalo desde un clon del repositorio. Dentro de un clon, `make install`
instala los dos binarios por ti: este y el
[servidor MCP](#install-the-mcp-server-optional).

Sin un clon, Go descarga y compila la release más reciente por su cuenta:

```sh
go install github.com/discorgento/ouija/cmd/ouija@latest
```

Go pone el binario en `$(go env GOBIN)`, o en `$(go env GOPATH)/bin` cuando
`GOBIN` no está definido. Esto muestra la carpeta exacta:

```sh
d="$(go env GOBIN)"; [ -n "$d" ] || d="$(go env GOPATH)/bin"; echo "$d"
```

El comando es el mismo en Linux y macOS. Si la carpeta no está en tu `PATH`,
añádela en el archivo de configuración de tu shell. El archivo depende de la
shell, no del sistema: `~/.zshrc` para zsh, `~/.bashrc` para bash,
`~/.config/fish/config.fish` para fish.

## Instalar el servidor MCP (opcional) {#install-the-mcp-server-optional}

```sh
go install ./cmd/ouija-mcp
```

## Detalles de las actualizaciones {#update-details}

### Cómo funcionan las actualizaciones {#how-updates-work}

Un ouija instalado desde una release (con cualquiera de los dos scripts, o a mano
desde un archivo) se actualiza solo. El workspace busca una release nueva al
abrirse y cada 15 minutos después. Si encuentra una, la descarga, la comprueba y
pone `ouija` y `ouija-mcp` encima de los instalados, y un aviso al pie de la
barra lateral dice **Update ready**, con la versión que usas y la nueva (en una
terminal baja aparece una línea bajo el logo). Instalar no toca nada que esté en
marcha. En el tablero, `u` o un clic en el aviso reinicia ouija en la versión
nueva. Con terminales en marcha pregunta antes, listando las novedades y avisando
cuando un agente está ocupado; si no, se aplica la próxima vez que abras ouija.
En los dos casos [tus proyectos y agentes vuelven](workspace.md#come-back-later),
pero no el trabajo en curso. En Windows no hay reinicio desde dentro: sal y
vuelve a abrir ouija.

Cuando se encuentra una versión nueva pero no se puede instalar (una descarga que
no cuadra, una carpeta sin permiso de escritura), el aviso dice
**Update failed**: `u` o un clic muestra el motivo y ofrece volver a intentarlo.

Una búsqueda que falla (sin conexión, por ejemplo) se repite a los 90 segundos,
esperando el doble cada vez que vuelve a fallar, hasta 15 minutos. Una
instalación que falla (una descarga que no cuadra, por ejemplo) vuelve a
descargar la release, así que se intenta a los 15 minutos, con hasta cuatro horas
de separación. Una release cuyos archivos aún no están adjuntos se salta en favor
de la anterior.

`ouija update` es también la forma de actualizar una máquina donde solo se usan
el chat o los totems. `ouija chat` y los totems no instalan nada solos:
ejecutados en una terminal, terminan diciendo que hay una release más nueva,
buscando como mucho una vez al día.

Para cambiar lo que pasa solo, define `"update"` en la
[configuración global](../reference/config-schema.md#global-config-configouijaconfigjson),
u `OUIJA_UPDATE` para una ejecución:

| Valor | Cuando hay una release nueva |
|---|---|
| `auto` (por defecto) | La instala |
| `notify` | El aviso dice **New version** y que ejecutes `ouija update` |
| `off` | Nada: ouija no busca |

También solo avisa, sin instalar, cuando no se puede escribir en la carpeta de
los binarios. No busca en absoluto cuando `CI` está definido, ni en un build
desde el código fuente (`make install`, `go install`), que actualizas como lo
compilaste: `git pull && make install`. Solo se instalan releases estables.

Una descarga se comprueba con el `SHA256SUMS` de la release y por su
[procedencia del build](#build-provenance), que ouija verifica por sí mismo: no
hace falta la GitHub CLI ni una cuenta. Pide a GitHub la atestación del archivo
que descargó y a Sigstore (`tuf-repo-cdn.sigstore.dev`) las claves actuales,
guardadas en la carpeta de caché; cuando Sigstore no responde, usa las claves con
las que se compiló. Un archivo que no pasa, o que no se puede comprobar, no se
instala, y el aviso dice **Update failed** con el motivo. Si un ouija instalado no
puede comprobar nada, vuelve a ejecutar el script de instalación.

Las releases hasta la `v0.9.1` no tienen actualizador: ejecuta el script de
instalación una vez para tener uno que sí. En Windows, el programa antiguo se
renombra mientras se ejecuta y lo elimina una actualización posterior.
