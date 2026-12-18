<!-- translated from docs/how-to/troubleshooting.md sha256:95e3ff3ecae6 -->
# Resolver problemas comunes

> Qué revisar cuando el workspace no hace lo que esperas. Audience: user

Empieza con `ouija doctor`, ejecutado en una terminal del workspace. Revisa tu
instalación, los iconos y si ouija oye lo que dice un agente, y te da el comando
que arregla lo que encuentre.

| Lo que ves | Ve a |
|---|---|
| `ouija: command not found` | [No encuentra el comando](#the-command-is-not-found) |
| `Alt+Shift` y una letra no hace nada, o escribe un símbolo | [Una tecla no hace nada](#a-key-does-nothing) |
| Un agente aparece como terminado mientras trabaja, o al revés | [Un agente muestra el estado equivocado](#an-agent-shows-the-wrong-state) |
| Cuadrados en lugar de los iconos | [Los iconos son cuadrados o símbolos simples](#the-icons-are-squares-or-plain-symbols) |
| Un plugin no tiene botón | [Falta un plugin](#a-plugin-is-missing) |
| Un agente volvió sin su conversación, o no volvió | [Un agente no volvió](#an-agent-did-not-come-back) |
| Lo que seleccionas arrastrando no se copia | [Copiar no funciona](#copying-does-not-work) |
| Ningún sonido cuando un agente termina | [No hay sonido](#there-is-no-sound) |

## No encuentra el comando {#the-command-is-not-found}

ouija está instalado, pero su carpeta no está en tu `PATH`, o la terminal se
abrió antes de añadirla. Abre primero una terminal nueva. Si sigue sin
encontrarlo, ejecuta ouija con su ruta completa y deja que se añada solo:

```sh
~/.local/bin/ouija install
```

¿Lo instalaste desde el código fuente o en otra carpeta? Mira [Instalar](install.md#install-the-cli).

## Una tecla no hace nada {#a-key-does-nothing}

- **En un Mac**, la tecla Option escribe símbolos hasta que la terminal se
  configura para enviarla como `Alt`. [Un ajuste](workspace.md#on-a-mac) lo
  arregla, y hay una tabla para cada terminal.
- **En Linux y Windows**, tu terminal o tu escritorio pueden quedarse con las
  teclas, y nunca llegan a ouija. Busca `Alt+Shift` en los atajos de los dos.
- **En cualquier caso**, la misma acción está en el tablero: pulsa `Ctrl+Q` y
  luego su letra. `?` ahí las lista todas.

Un plugin desactivado tampoco tiene teclas: mira [más abajo](#a-plugin-is-missing).

## Un agente muestra el estado equivocado {#an-agent-shows-the-wrong-state}

ouija lee la pantalla de un agente para saber qué hace, así que puede
equivocarse, sobre todo con un agente que trabaja sin dibujar nada. Deja que lo
diga el propio agente, con [`ouija status` en sus hooks](workspace.md#let-the-agent-say-what-it-does):
así su pantalla no se lee.

Un agente que falta en la lista **AGENTS** es uno que ouija no conoce, o un alias
sin el nombre del agente, como `cc`. Añádelo por su nombre:

```sh
ouija agents add my-agent
```

El workspace lo lista a partir de la próxima vez que se abra.

## Los iconos son cuadrados o símbolos simples {#the-icons-are-squares-or-plain-symbols}

Ejecuta `ouija doctor` y lee la línea **icons**: dice por qué ouija dibuja lo que
dibuja.

- **Cuadrados** justo después de instalar la fuente: la terminal aún no la ha
  leído. Cierra todas sus ventanas y vuelve a abrirla.
- **Símbolos simples**: ouija no sabe que tu terminal tiene los iconos. Funcionan
  igual. `ouija font install` instala una fuente para ellos, donde eso ayuda.
- **En un Mac**, los pasos dependen de la terminal, e iTerm2 y VS Code necesitan
  algunos a mano: mira [En un Mac](icons.md#on-a-mac).

Más en [Iconos más nítidos](install.md#sharper-icons-optional).

## Falta un plugin {#a-plugin-is-missing}

Pulsa `w` en el tablero, o haz clic en **plugins**. La ventana dice cuáles están
desactivados, y por qué uno activado no muestra botón:

- **changes** necesita un proyecto que sea un repositorio git.
- **docker** necesita el comando `docker` en tu `PATH`.

## Un agente no volvió {#an-agent-did-not-come-back}

ouija solo vuelve a iniciar un agente si estaba en marcha cuando ouija se cerró, y
solo en la carpeta en la que se ejecutaba. Estos son los motivos habituales por
los que no vuelve, o vuelve en otra conversación:

- Habías salido del agente antes de cerrar ouija.
- Su carpeta ya no existe. La terminal se queda dormida, y el agente arranca en
  una próxima vez, cuando la carpeta vuelva.
- Otra terminal ejecuta el mismo agente en la misma carpeta. Salvo `claude`, los
  dos escribirían en una misma conversación, así que el segundo se queda dormido
  hasta que entres en él.
- ouija no tiene forma de retomar ese agente, así que empieza sin conversación.

Con qué se inicia cada agente está en [Volver más tarde](workspace.md#come-back-later).

## Copiar no funciona {#copying-does-not-work}

- **Por SSH**, la copia pasa por tu terminal (OSC 52). Algunas terminales no lo
  tienen, y otras te piden que lo permitas en sus ajustes.
- **En un programa que usa el ratón**, como un editor, el arrastre es suyo.

En los dos casos, mantén `Shift` mientras arrastras: selecciona tu propia
terminal, y su tecla de copiar de siempre funciona. Mira [Copiar texto](workspace.md#copy-text).

## No hay sonido {#there-is-no-sound}

Mira el título **AGENTS**. `off` significa que está silenciado: pulsa `m` en el
tablero. La escalera es el volumen: `]` lo sube y reproduce una muestra.

ouija se queda en silencio a propósito para la terminal en la que escribes. Donde
el sistema no tiene audio, como por SSH, solo suena la campana de tu terminal.

## Sigues atascado {#still-stuck}

Abre una [issue](https://github.com/discorgento/ouija/issues) con lo que muestran
`ouija version` y `ouija doctor`, tu sistema y tu terminal. Lee la salida antes y
quita lo que no compartirías.
