<!-- translated from docs/how-to/workspace.md sha256:9b413d62632e -->
# Usar el workspace

> Ejecutar tus agentes de código lado a lado con `ouija`: proyectos, pestañas,
> splits y lo que vuelve después. Audience: user

```sh
ouija
```

<p align="center">
  <img src="../../assets/workspace.gif" alt="El workspace de ouija: un proyecto nuevo abre una terminal, claude arranca en ella, codex se une al lado, opencode se ejecuta en un segundo proyecto y un atajo vuelve atrás" width="800">
</p>

Ejecútalo en una terminal. Con un pipe o desde un script, `ouija` muestra la ayuda.

## Abrir un proyecto {#open-a-project}

Elige **+ New project** (haz clic, pulsa `n`, o pulsa `Enter` en la pantalla de
bienvenida). Se abre una terminal con tu shell, en la carpeta en la que arrancó
ouija. Entra con `cd` en la carpeta del proyecto y ejecuta ahí lo que quieras.

La pantalla de bienvenida también tiene un botón para cada agente que ouija
encuentra en tu `PATH` (hasta cuatro: `claude`, `codex`, `opencode`…). Al hacer
clic en uno, la planchette deletrea su nombre bajo el logo y luego abre un
proyecto en la misma carpeta y arranca el agente ahí, como si hubieras escrito su
nombre. Haz clic en el propio logo y el tablero responde.
Los que ya ejecutan tus proyectos van primero, y ouija vuelve a mirar el `PATH`
cada pocos segundos, así que aparece un agente que instales con él abierto.

Salvo que [le des un nombre](#rename-tabs-and-projects), la barra lateral nombra
el proyecto según la carpeta de su primera terminal. También muestra la branch de
git activa ahí. No se adivina ni se escanea nada: un proyecto es lo que abres.

## Añadir pestañas y splits {#add-tabs-and-splits}

| Quieres | Haz |
|---|---|
| Otra terminal en una pantalla propia | **+** en la barra de pestañas, o `t` en el tablero |
| Otra terminal junto a la actual | **split**, o `s` en el tablero |

Para dar todo el espacio a una terminal de una pestaña con split, pulsa `z` en el
tablero o `Alt+Shift+Z` en cualquier sitio, y otra vez para verlas todas. Hacer
otro split termina el zoom.

Para dar a una terminal más espacio que a las demás, arrastra el divisor entre
ellas: el hueco entre dos columnas, o los bordes entre dos filas. Con cuatro
terminales, cada fila tiene su propio divisor entre sus columnas, así que las dos
de arriba y las dos de abajo tienen tamaños separados. Donde se cruzan dos
divisores, mueves los dos a la vez. Los bordes de un divisor se iluminan bajo el
ratón. Desde el tablero, `<` y `>` mueven el divisor entre las columnas de la fila
en la que estás, `-` y `+` el que hay entre las filas, y `=` vuelve a repartir la
pestaña por igual, igual que un doble clic en un divisor. Una terminal se queda con
al menos unas pocas columnas y filas. Cada pestaña guarda sus propios tamaños,
también después de reiniciar, y siguen a la ventana cuando cambia de tamaño.

Una pestaña admite hasta cuatro terminales. Una nueva empieza en la carpeta de la
terminal desde la que se abrió. Salvo que le des un nombre, la pestaña se llama
como lo que ejecuta su terminal activa.

Para saber qué hace un botón de la barra de pestañas, deja el ratón encima: una
línea debajo dice lo que hace y su tecla, como `Split · s` en el tablero, o
`Split · ctrl+q s` mientras escribes en una terminal.

Cuando las pestañas no caben todas en la barra, un marcador en cada extremo cuenta
las que quedan fuera de la vista por ese lado: `‹2` antes de las pestañas y `3›`
después. Haz clic en un marcador, o gira la rueda sobre la barra, para desplazarte
a la siguiente pestaña de ese lado. Te quedas en la pestaña en la que estás,
aunque salga de la vista; ir a otra pestaña devuelve la barra a ella.

<p align="center">
  <img src="../../assets/screens/workspace-split.png" alt="Dos proyectos en la barra lateral, claude y codex lado a lado en el primero, y los tres agentes en marcha listados por proyecto, con lo que hace cada uno" width="800">
</p>

## Renombrar pestañas y proyectos {#rename-tabs-and-projects}

| Quieres renombrar | Haz |
|---|---|
| Una pestaña | Haz clic derecho en ella y elige **Rename**, o pulsa `r` en el tablero para la activa |
| Un proyecto | Haz clic derecho en su panel, o pulsa `R` (`Shift+R`) en el tablero para el seleccionado |
| Una terminal de una pestaña con split | Haz clic derecho en su cabecera, o pulsa `N` (`Shift+N`) en el tablero para la activa |

Escribe el nombre y pulsa `Enter` o haz clic en **Save**. `Esc` o **Cancel**
mantiene el anterior. El clic derecho no cambia a lo que renombras. Con la barra
lateral oculta, renombra un proyecto con `R`.

En el board, `Espacio` abre el menú de la pestaña actual; con el ratón, haz clic
derecho en cualquier pestaña. El menú se abre debajo: **Rename** `r`, **Pin** `p`
(**Unpin** en una pestaña fijada), **Rest in Limbo** `o`, **Remind me…** `m` y
**Close** `x`. Haz clic
en una opción o pulsa su letra, o elige una con `↑` `↓` y pulsa `Enter`. `Esc` o
un clic fuera cierra el menú.

Un nombre que das se queda, sea cual sea después la carpeta o el comando, y vuelve
la próxima vez. Una pestaña con split sigue mostrando ` +N` detrás, y una pestaña
conserva el color de lo que ejecuta. Para volver al nombre automático, guarda el
campo vacío. Un nombre tiene como mucho 40 caracteres.

El nombre de una terminal reemplaza el comando en su cabecera; la carpeta sigue al
lado. Una pestaña sin nombre propio toma el de su terminal activa.

## Ordenar proyectos y pestañas {#order-your-projects-and-tabs}

Arrastra el panel de un proyecto arriba o abajo en la lista (o su línea en el
riel, con la barra lateral oculta),
un proyecto por su nombre en la lista de agentes,
un agente arriba o abajo entre los de su proyecto (su pestaña va con él), o una
pestaña a lo largo de la barra de pestañas. Lo que arrastras se ilumina hasta que
lo sueltas. Para llevar una pestaña a un sitio fuera de la vista, mantenla sobre el
marcador de ese extremo de la barra, `‹2` o `3›`: se mueve de un sitio en un sitio
y la barra se desplaza con ella. Una pestaña que solo cruza el extremo de la barra,
camino de **☾ limbo**, se queda entre las pestañas visibles.

Con el teclado, en el tablero:

| Para mover | Pulsa |
|---|---|
| El proyecto seleccionado arriba o abajo | `Shift+↑` / `Shift+↓`, o `K` / `J` |
| La pestaña activa a la izquierda o la derecha | `Shift+←` / `Shift+→`, o `H` / `L` |

Solo cambia el orden, y vuelve la próxima vez. Un proyecto mantiene nombre,
carpeta y branch, aunque otra pestaña vaya delante.

## Fijar proyectos y pestañas {#pin-projects-and-tabs}

Pulsa `p` en el tablero para fijar la pestaña activa y `P` (`Shift+P`) para fijar
el proyecto seleccionado, o haz clic en la bandera (`⚑`) junto a su `×`. Uno
fijado se vuelve rosa y pasa al principio de su lista, y se queda entre los
fijados cuando lo arrastras o lo mueves con las teclas.

Un proyecto o una pestaña fijados no se cierran por accidente: `×`, `x` o `d` te
piden que le quites el pin con **Unpin** antes. Vuelve a fijar para soltarlo. Los
fijados vuelven la próxima vez.

## Recuperar una pestaña cerrada {#bring-back-a-closed-tab}

ouija recuerda las últimas 10 pestañas que cerraste, hasta que sales. Pulsa `T`
en el tablero, o `Alt+Shift+T` en cualquier sitio, para recuperar la última, en su
sitio y con sus agentes arrancados otra vez en sus conversaciones. Pulsa `C` en el
tablero para elegir cuál de las pestañas cerradas recuperar, o haz clic en el
botón para ello en la barra de pestañas.

## Mandar pestañas a descansar al Limbo {#rest-tabs-in-limbo}

Una pestaña que vas a necesitar más tarde mantiene sus agentes en marcha hasta
entonces, y ocupan memoria. En su lugar, mándala a descansar al **Limbo**: sus
terminales terminan y liberan lo que ocupaban. Cuando la invocas, vuelve a su
sitio, con sus agentes en sus conversaciones. Su pantalla y su historial de
desplazamiento no vuelven.

| Para mandar a descansar | Haz |
|---|---|
| La pestaña activa | Pulsa `o` en el tablero |
| Cualquier pestaña | Haz clic derecho en ella y elige **Rest in Limbo** |
| Cualquier pestaña | Arrástrala sobre **☾ limbo**, que está después de **split** en la barra de pestañas |
| Una pestaña por la que ouija pregunta | Haz clic en **Rest** en su notificación ([más abajo](#rest-the-tabs-ouija-asks-about)) |

Mientras arrastras una pestaña que puede descansar, **☾ limbo** destaca. Sobre él,
la pestaña vuelve a donde la tomaste y muestra `☾` en lugar de sus flechas:
suéltala ahí, descansa desde ese sitio y vuelve a él al invocarla. Si la apartas,
la pestaña vuelve a seguir al ratón.

La pestaña sale de la barra, **☾ limbo** parpadea y las demás se numeran otra
vez, como cuando se cierra una pestaña. Con su última pestaña, el proyecto sale de
la barra lateral, y vuelve con ella. Lo que te dijeron sus agentes sale de la
bandeja de entrada. La línea de estado dice `☾ auth-fix rests in Limbo.`

Si uno de sus agentes está trabajando o esperándote, ouija pregunta antes, ya que
descansar lo detiene. Su conversación se conserva. Pulsa `y` o haz clic en
**Rest** para seguir.

Solo descansan agentes, y solo los que ouija puede volver a arrancar en sus
conversaciones, para que descansar nunca pierda una. Una pestaña con una shell,
otro programa o un agente que ouija no puede retomar se queda en la barra, y la
línea de estado nombra la terminal como lo hace la barra lateral:
`Only agents rest in Limbo: #2[2] runs a shell.` Una pestaña fijada tampoco
descansa: quítale el pin antes. En el menú de una pestaña que no puede descansar,
**Rest in Limbo** aparece atenuado, con el motivo debajo. Sobre **☾ limbo**, una
pestaña que no puede descansar muestra una `✗` roja: soltarla ahí la deja en su
sitio, y la línea de estado dice por qué.

<p align="center">
  <img src="../../assets/screens/workspace-limbo.png" alt="La lista del Limbo: una pestaña descansando, con su agente, su proyecto y cuánto hace que se mandó a descansar" width="800">
</p>

### Invocar una pestaña de vuelta {#invoke-a-tab-back}

Mientras haya pestañas descansando, **☾ limbo** en la barra de pestañas las cuenta
(`☾ limbo 3`). Haz clic en él, pulsa `O` (`Shift+O`) en el tablero, o pulsa
`Alt+Shift+O` en cualquier sitio para abrir la lista del Limbo debajo. Muestra las
pestañas que descansan bajo sus proyectos, las más recientes primero, con sus
agentes y cuánto tiempo llevan descansando. Vacía, dice para qué sirve el Limbo y
cómo mandar una pestaña ahí.

| Quieres | Haz |
|---|---|
| Invocar una pestaña | Haz clic en ella, o elígela con `↑` `↓` (o `j` `k`) y pulsa `Enter` |
| Olvidar una pestaña | Haz clic en su `×`, haz clic derecho en ella, o elígela y pulsa `x` |
| Cerrar la lista | `Esc`, `O`, **☾ limbo**, o un clic fuera |

La pestaña bajo el ratón, o elegida, muestra `invoke` en lugar de su antigüedad.
Una pestaña invocada vuelve a su proyecto, a su sitio, y entras en ella. Sus
agentes arrancan otra vez en sus conversaciones, como cuando se abre ouija
([Volver más tarde](#come-back-later)). La línea de estado dice
`auth-fix invoked from Limbo.`

Olvidar pregunta antes. El agente conserva la conversación, pero ouija no
recuperará la pestaña.

El Limbo se conserva entre ejecuciones. Una pestaña se queda en él hasta que la
invocas o la olvidas, y nada en ella arranca hasta entonces. En una pantalla
demasiado pequeña para la lista, no se abre.

### Mandar a descansar las pestañas por las que ouija pregunta {#rest-the-tabs-ouija-asks-about}

Cuando una pestaña lleva dos horas fuera de la vista (por defecto), ouija pregunta
si mandarla a descansar, con un globo bajo el sobre: `☾ auth-fix · api` e
`idle for 2h, rest it?`, con **Rest** y **Keep**. No hace ningún sonido ni toca la
campana. Cuenta en `✉` y se queda en la lista de la bandeja de entrada con los
mismos botones. Ahí, `o` manda la pestaña a descansar, `x` la mantiene, y un clic
en la entrada va a la pestaña.

ouija solo pregunta por una pestaña que puede descansar y no está fijada, cuyos
agentes no estén trabajando ni esperando, sin nada suyo sin leer en la bandeja de
entrada. Solo cuenta el tiempo con ouija abierto. Descartar los avisos de una
pestaña sin ir a ella vuelve a empezar la cuenta.

**Keep** deja la pestaña en paz hasta tu próxima visita: una vez que has estado en
ella y has salido, la cuenta vuelve a empezar. La pregunta también desaparece
cuando entras en la pestaña, cuando uno de sus agentes empieza a trabajar, espera
o manda un aviso, y cuando la pestaña se cierra o descansa.

La lista del Limbo fija cuánto espera ouija: bajo las pestañas que descansan, dice
`auto-rest: ask after 2h ‹›`. Haz clic en `‹` o `›`, o pulsa `←` o `→` con la
lista abierta, para elegir `off`, `1h`, `2h` (por defecto), `4h` u `8h`. La
elección se conserva para la próxima ejecución.

## Ir a un proyecto o pestaña por su nombre {#go-to-a-project-or-tab-by-name}

Pulsa `/` en el tablero, o `Alt+Shift+F` en cualquier sitio. Escribe para
filtrar, muévete con `↑` y `↓`, y pulsa `Enter` para ir ahí.

## Buscar texto en la salida {#find-text-in-the-output}

Pulsa `f` o `Ctrl+F` en el tablero, o `Alt+Shift+S` en cualquier sitio. Escribe, y
la ventana lista las líneas de la salida de la terminal que lo contienen, las más
nuevas primero. Muévete con `↑` y `↓`, y pulsa `Enter` para desplazar la terminal
hasta esa línea, que aparece en el centro de su pantalla. Una terminal recuerda
sus últimas 10000 líneas; un programa que usa toda la pantalla, como Claude Code a
pantalla completa, guarda su propio historial, así que busca en él.

## Activar o desactivar plugins {#turn-plugins-on-or-off}

La última línea empieza con **plugins**, y los plugins que usas están a su lado.
Haz clic en él, pulsa `w` en el tablero, o pulsa `Alt+Shift+W` en cualquier
sitio. Una ventana lista los demás, cada uno con un interruptor: muévete con `↑`
`↓`, activa o desactiva uno con `Space` (o haciendo clic), y pulsa `a` para
activarlos todos, o desactivarlos todos cuando todos están activos. Se aplica al
momento.

Un plugin desactivado no tiene botón ni tecla, y no hace nada en segundo plano. Lo
que elegiste se conserva entre ejecuciones. **plugins** en sí siempre está, para
que puedas recuperar uno. Un plugin activo puede seguir sin mostrar botón en un
proyecto que no tiene nada para él, como **changes** fuera de un repositorio git,
o sin su programa, como **docker** donde Docker no está instalado. La ventana
muestra entonces **unavailable** y dice qué falta. Reinicia ouija después de
instalar el programa.

<p align="center">
  <img src="../../assets/screens/workspace-plugins.png" alt="La ventana de plugins: files, changes, docker y liber, cada uno con su tecla y un interruptor" width="800">
</p>

Un clic fuera de una ventana la cierra. Sobre un proyecto, un agente, una
pestaña, un botón de la barra de pestañas o de la barra lateral, **✉** o
**☾ limbo**, el mismo clic también va ahí o hace la acción. Sobre una `×`, un pin,
una terminal o un sitio vacío, solo cierra la ventana. Un editor abierto en la
ventana de archivos sigue en marcha. El globo de avisos aparece sobre una ventana.
Las listas de **✉** y **☾ limbo** se cierran igual, y un botón de la última línea
recibe su clic a través de ellas.

## Revisar y hacer commit de los cambios {#review-and-commit-changes}

Haz clic en **changes** (muestra cuántos archivos cambiaron), pulsa `g` en el
tablero, o pulsa `Alt+Shift+G` en cualquier sitio, en un proyecto que sea un
repositorio git. Se abre un panel con dos bloques a la izquierda, **CHANGES** e
**HISTORY**, y el diff del marcado a la derecha.

- **Marca lo que vas a commitear.** `Space` marca un archivo, o un hunk cuando
  estás en el diff (`→`); `a` los marca todos. Escribe un mensaje con `c`, y
  `Enter` hace el commit. `p` hace pull (solo cuando no requiere merge), `P` hace
  push, `d` descarta el archivo o el hunk después de preguntar, y `s` escribe
  dónde está en el agente de la pestaña.
- **El historial es un grafo.** Cada commit tiene su sitio en las líneas que los
  unen, cada línea con un color propio, para poder seguir branches y merges. La
  branch en la que estás, las otras branches, los remotes y los tags aparecen como
  etiquetas: azul, verde, gris y amarillo. Un commit aún no enviado es `○`.
- **Cada bloque se desplaza por su cuenta.** La rueda mueve el bloque sobre el que
  está, y la cabecera dice qué filas están a la vista (`13–22 of 40`).
- **Arrastra el divisor.** Sujeta la cabecera de **HISTORY** y arrástrala arriba o
  abajo para dar más espacio a un bloque o al otro. `=` devuelve los tamaños al
  panel.
- **Branches.** `b`, o un clic en el nombre de la branch en la cabecera, muestra
  las branches en lugar de los cambios: las de este repositorio, luego las de los
  remotes, con lo lejos que está cada una de la que sigue. `enter` va a la marcada
  (una de un remote se convierte en una branch local que la sigue), `n` crea una
  nueva desde donde estás, `d` borra una local después de que digas `y`, y `f` hace
  fetch. El botón derecho en una branch abre su menú: ir a ella, crear una branch
  nueva desde ella, hacer merge de ella en la que estás, o borrarla. Un merge
  pregunta antes. Si las branches entran en conflicto, el panel lista los archivos
  en conflicto y muestra **abort merge** en la cabecera: resuelve los archivos en
  tu editor, márcalos con `space` (un archivo que aún tiene sus marcas `<<<<<<<` se
  rechaza) y haz el commit, o aborta para tener la branch como estaba. Cuando git
  rechaza algo, el motivo aparece entero en una caja en el centro del panel, y la
  primera tecla la cierra. Git decide qué es seguro: un cambio de branch que
  perdería tus cambios se rechaza, y una branch con commits que no están en ningún
  otro sitio se conserva, ya que ouija nunca fuerza un borrado.
- **Arrastra la línea entre las listas y el diff** a la izquierda o la derecha; se
  vuelve gruesa y rosa cuando el ratón está encima, y un clic a una celda de
  cualquier lado también la toma. La lista de **files** y la de **docker** tienen
  la misma línea, y ninguna se puede arrastrar tanto como para perder la lista o lo
  que está a su lado. Cada panel conserva su anchura cuando lo cierras y lo vuelves
  a abrir, hasta que ouija sale.

<p align="center">
  <img src="../../assets/screens/workspace-changes.png" alt="El panel changes: tres archivos con uno marcado para el commit, el historial como grafo debajo y el diff del archivo marcado al lado" width="800">
</p>

## Ver tus contenedores {#look-at-your-containers}

Haz clic en **docker** (muestra cuántos contenedores están en marcha), pulsa `D`
(`Shift+D`) en el tablero, o pulsa `Alt+Shift+D` en cualquier sitio. El botón
aparece cuando el comando `docker` está en tu `PATH`. Se abre un panel con todos
los contenedores de la máquina a la izquierda, no solo los del proyecto, y el
estado, los puertos, la imagen y las últimas 200 líneas del log del marcado a la
derecha. Los dos se vuelven a leer cada dos segundos.

Los contenedores se agrupan por proyecto de Compose, primero los que tienen algo
en marcha, y los que no son de ningún proyecto van en **others**. Un grupo sin nada
en marcha empieza plegado.

| Para | Haz |
|---|---|
| Elegir un contenedor o un grupo | `↑` `↓`, o haz clic en él |
| Plegar o abrir un grupo | `←` `→` o `Enter` en su cabecera, o haz clic en él |
| Desplazar el log | `PgUp` y `PgDn`, o la rueda encima |
| Seguir el log mientras se escribe | `Enter`, o haz clic en **logs** |
| Abrir una shell dentro del contenedor | `s`, o haz clic en **shell** (`bash` donde lo haya, si no `sh`) |
| Arrancarlo o pararlo | `Space`, o haz clic en **start** / **stop**. Parar pregunta antes: pulsa `y` |
| Reiniciarlo | `r`, o haz clic en **restart**. No pregunta |
| Limitar su CPU y memoria | `m`, o haz clic en **limit**: arrastra los controles, o muévelos con `←` `→` (`Tab` pasa al otro), luego `Enter` o **apply**. En su extremo no hay límite |
| Copiar su dirección | Haz clic en la IP junto a sus puertos |
| Cerrar el panel | `Esc`, o haz clic fuera |

En la cabecera de un grupo, `Space` y `r` actúan sobre todos sus contenedores.

Junto a cada contenedor en marcha están la CPU y la memoria que ocupa, y el
marcado muestra su dirección en sus redes. Un límite se aplica con
`docker update`, con tanto swap como memoria: un proceso que lo supera se mata, y
un contenedor que Compose recrea lo pierde, así que pon lo que deba quedarse en el
archivo de compose. No existe para contenedores Windows.

Una shell o un log seguido se ejecuta dentro del panel y recibe todas las teclas
menos `Ctrl+Q`, que vuelve a la lista. **to tab** lo mueve a una pestaña del
proyecto, donde sigue. Una shell sigue en marcha cuando vuelves o cierras el
panel: pulsa `s` en el mismo contenedor para volver a ella.

<p align="center">
  <img src="../../assets/screens/workspace-docker.png" alt="El panel docker: los contenedores de un proyecto con sus puertos y los logs del seleccionado, con sus botones" width="800">
</p>

## Cuando ouija te pide que confíes en algo {#when-ouija-asks-you-to-trust-something}

Los plugins **changes** y **docker** ejecutan `git` y `docker` por ti. A los dos se
les puede apuntar, con un ajuste que no está en ouija, a algo que no es tuyo, así
que ouija pregunta antes de usarlos ahí. Pregunta una vez por cada uno, y solo
cuando hay algo que preguntar: un repositorio normal y un Docker en tu propia
máquina nunca preguntan.

**Un repositorio cuya configuración ejecuta programas.** El propio `.git/config`
de un repositorio puede nombrar programas que git ejecuta: para filtrar un
archivo, para enviar, para firmar. Una carpeta copiada de otro sitio (un zip,
`cp`, `rsync`; no `git clone`, que no lleva la configuración) puede traer uno que
no es tuyo. Si la configuración nombra uno que ouija no puede saber que es tuyo, el
panel de **changes** dice qué ajuste es, y no usa git ahí hasta que pulsas `t` y
luego `y`. Los que ouija reconoce como tuyos no preguntan: `git-lfs`, un `ssh`
simple con opciones, un credential helper por su nombre. Un hook en `.git/hooks`
(un archivo que no es `.sample`) solo bloquea lo que lo ejecuta, que es hacer
commit o push; ver los cambios sigue funcionando. Si los programas o un hook
cambian después, ouija vuelve a preguntar.

**Un Docker en otra máquina.** Docker va a la máquina que nombra `DOCKER_HOST`, o
si no a la del context en uso (`docker context ls`). ouija lee eso y nada más. Si
no está en tu máquina, el panel **docker** lo dice y no manda nada ahí hasta que
pulsas `t` y luego `y`. Un Docker al que se llega con `ssh://`, o con TLS
(`DOCKER_TLS_VERIFY=1`), pregunta. Uno al que se llega con `tcp://` y sin cifrado
nunca se usa: cualquiera en el camino podría responder en su lugar. Usa `ssh://` o
TLS.

Tu respuesta dura hasta que ouija se cierra, y cubre solo ese repositorio, con la
configuración que tiene ahora, o esa dirección. No se guarda: la próxima ejecución
vuelve a preguntar.

## Ver archivos {#look-at-files}

Para leer un archivo o señalárselo a tu agente, haz clic en **files** en la barra
de pestañas, pulsa `e` en el tablero, o pulsa `Alt+Shift+E` en cualquier sitio. Se
abre un panel sobre la pantalla, con los archivos a la izquierda y el seleccionado
a la derecha. Tu terminal sigue en marcha debajo, del mismo tamaño.

El panel encuentra y muestra archivos, copia de ellos, busca en ellos, los edita y
los guarda, y le dice a tu agente dónde están. Mira
[Ver y editar archivos](files.md) para todo eso.

<p align="center">
  <img src="../../assets/screens/workspace-files.png" alt="El panel de archivos: dos archivos encontrados por nombre y el código del primero al lado, con el botón que lo manda al agente" width="800">
</p>

## Guardar notas en liber {#keep-notes-in-liber}

Cada pestaña tiene una página de **liber** para lo que quieras recordar de ella:
lo que queda por hacer, un token que caduca, por qué está ahí la pestaña. Es solo
tuya: nada de ella llega a un agente salvo que se lo mandes, como se explica más
abajo.

Haz clic en **liber** en la última línea, pulsa `B` en el tablero, o pulsa
`Alt+Shift+L` en cualquier sitio. Se abre una ventana a la derecha con la página
de la pestaña visible; escribe en ella. `Esc`, la misma tecla o su `×` la cierra.
Lo que escribes se guarda mientras escribes. Ve a otra pestaña con la ventana
abierta y muestra la página de esa pestaña.

Arrastra sobre la página y suelta para copiar, como en una terminal; una línea que
solo se parte por el ancho de la ventana se copia entera, y mantener el ratón por
encima o por debajo del texto lo desplaza, igual que la rueda y la barra a su
derecha en una página larga. Lo copiado queda marcado hasta que escribes, pegas o
haces clic. Un clic pone el cursor ahí, y tu tecla de pegar añade lo que copiaste
en otro sitio.

Haz clic derecho en la página para mandar texto al agente de la pestaña, o a una
shell en su prompt: **Send to agent** (**Send to terminal** para una shell), o
`S`. Escribe el texto en el prompt y cierra la ventana, para que lo leas y pulses
`Enter` tú mismo. Manda lo marcado, cuando el clic es sobre la marca, y si no la
línea bajo el clic, entera aunque la ventana la parta. El texto va en una sola
línea, ya que un salto de línea lo enviaría.

El texto va a la terminal activa, si es un agente o una shell en su prompt, y si
no a un agente que esté al lado. Nunca va a un programa en marcha, como un editor,
que lo tomaría como teclas. Distinguir una shell en su prompt de una que ejecuta
un programa funciona en Linux, macOS y Windows. No puede ver dentro de una
terminal cuyo propio programa es WSL o SSH, ni, en Windows, un comando de
PowerShell que espera una entrada: ahí el texto se escribe como en un prompt. Sin
dónde mandarlo, o sin nada en la línea, el menú lo dice y no manda nada. `Esc`
cierra el menú y deja la ventana abierta.

Al revés, haz clic derecho en un texto que acabas de copiar de una terminal para
[mandarlo a liber](#copy-text).

Una pestaña con página muestra `✎` junto a su nombre, y en **☾ limbo** la primera
línea de la página sigue al nombre de la pestaña, para recordarte por qué
descansa.

La página es de la pestaña, y va adonde va la pestaña:

| La pestaña | Su página |
|---|---|
| ouija sale y se vuelve a abrir | Se queda |
| Descansa en el Limbo y luego se invoca | Descansa y vuelve con ella |
| Se cierra | Va a las pestañas cerradas: `T` la recupera, hasta que sales de ouija o se cierran 10 pestañas más |
| Se olvida en el Limbo | Desaparece. La pregunta lo dice |
| Se elimina su proyecto | Desaparece. La pregunta lo dice, aunque no se ejecute nada ahí |

Cuando se cierra una pestaña con página, ouija lo dice: en la pregunta que hace, o
en la línea de estado cuando no pregunta nada, como cuando termina su último
programa. Desactivar **liber** oculta el botón y el `✎`, y conserva todas las
páginas.

<p align="center">
  <img src="../../assets/screens/workspace-liber.png" alt="Las notas de una pestaña, en una ventana sobre la mitad derecha del workspace" width="800">
</p>

## Recordar volver a una pestaña {#remind-yourself-to-come-back}

¿Vas a dejar una pestaña y temes olvidarla? Haz clic derecho en ella, elige
**Remind me…** (o pulsa `m`) y escribe cuánto esperar: minutos (`90`), o `45m`, `1h30`. Lo que
escribes es lo que vale, y la ventana muestra **In 1h30m** antes del `Enter`. Sin
nada escrito, sugiere 15 minutos, 30 minutos, 1 hora, 2 horas y 4 horas: `↑` `↓`
eligen. Siempre es una espera a partir de ahora, nunca una hora del día.

Una segunda ventana pide una nota, si quieres una: qué vas a hacer al volver.
`Enter` con el campo vacío la salta, y `Esc` no crea ningún recordatorio.

Mientras un recordatorio espera, la pestaña muestra `◷` junto al nombre. Su menú
pasa a decir **Cancel reminder** (`m`), con el tiempo que falta y la nota en la
última línea: pasa a la opción para verlo cuando otra opción aparece atenuada ahí
con su motivo.

Cuando llega la hora, ouija avisa como avisa de que un agente te necesita, y nunca
te mueve: la campana y el sonido (salvo que el sonido esté apagado), y un aviso con
la pestaña y tu nota, guardado en el inbox hasta que lo abras. Haz clic en él para
ir a la pestaña.

Un recordatorio va adonde va la pestaña:

| La pestaña | Su recordatorio |
|---|---|
| ouija se cierra y se abre de nuevo | Se queda. El que venció entre tanto aparece cuando ouija abre |
| Descansa en Limbo | Sigue esperando allí, y `◷` lo marca en la lista. El aviso invoca la pestaña de vuelta |
| Se olvida en Limbo | Desaparece, con su aviso |
| Se cierra | Espera con la pestaña cerrada: `T` la trae de vuelta, y el recordatorio con ella |

Un recordatorio que aún no has leído sigue en el inbox aunque invoques la pestaña
desde la lista de Limbo, y cuando el inbox se llena los demás avisos salen antes.

Un recordatorio que aún no has leído también vuelve a avisar cuando ouija se
abre de nuevo. Si la pestaña se cierra mientras lo creas, la ventana se cierra y
no se crea nada.

## Encontrar tus agentes {#find-your-agents}

La mitad de abajo de la barra lateral lista cada terminal que ejecuta un agente
conocido, bajo el nombre de su proyecto. Un clic en un agente va a él, y uno en el
proyecto abre el proyecto. Cada agente se identifica por su pestaña, numerada
como la numera la barra de pestañas, y por el nombre que le diste a la pestaña, o
si no por el del propio agente: `#2 auth-fix`, o `#1 claude` para una pestaña sin
nombre. Los agentes que comparten pestaña también dicen su sitio en ella,
`#3[1] api` y `#3[2] api`. Los nombres que conoce están en la
[referencia de la CLI](../reference/cli.md#ouija).

Cada agente tiene su propio color, elegido a partir de su nombre y usado en su
pestaña, en el borde de su terminal y en el panel de su proyecto.

Bajo cada agente, la lista muestra lo último que le pediste, tomado de lo que
escribes o pegas, y de su caja de mensaje en la pantalla cuando pulsas `Enter`,
así que funciona con cualquiera. Respuestas como `y`, `yes` o `2` y los comandos
`/` no lo reemplazan, y editar en medio de una línea puede dejarlo inexacto. Solo
se muestra: ouija no lo guarda. No le escribas secretos a un agente con otras
personas mirando.

Arrastra la línea sobre **AGENTS** para dar más o menos filas a la lista. ouija
guarda la altura entre ejecuciones, y un doble clic en la línea se la devuelve a
ouija.

## Plegar la barra lateral {#fold-the-sidebar}

`b`, o un clic en `«`, pliega la barra lateral en un riel estrecho: cada proyecto
con sus agentes debajo, una barra junto al actual y las mismas marcas que usa la
lista. Los proyectos con el mismo nombre se numeran. Un clic va a un proyecto o a
un agente, el ratón encima de uno muestra su nombre completo, y `»` muestra la
barra lateral entera. Junto a `+ new`, `!2` cuenta los agentes que esperan,
también los que están fuera de la vista.

Una ventana demasiado pequeña para el riel (menos de 70 columnas o 12 filas)
oculta la barra lateral del todo, y el botón que la recupera dice cuántos agentes
esperan (`» ! 2`).

### Ver qué hace cada uno {#see-what-each-one-is-doing}

| Marcador | En la lista | El agente |
|---|---|---|
| `●` | `idle` | Está quieto |
| spinner | `working` | Está generando o ejecutando herramientas |
| `✓` | `done` | Dejó de trabajar, y aún no has vuelto a él |
| `✗` rojo | `error` | Terminó con un error |
| `!` ámbar | `waiting` | Necesita una aprobación o una respuesta |

Un agente nuevo muestra `●` y ninguna palabra durante unos segundos. Los
marcadores también aparecen en la pestaña, que muestra el más urgente de dentro,
en la cabecera de la terminal y en el panel del proyecto, uno por cada agente. Un
panel muestra cuatro como mucho, los más urgentes primero, y cuántos más hay. Con
las animaciones desactivadas, un agente que trabaja muestra un `⠿` quieto.

La cabecera de una terminal con `claude` también muestra el modelo y el esfuerzo
de su última respuesta, como `claude (opus 5.5 · high)`. Después de un `/model` o
un `/effort`, cambia con la siguiente respuesta.

Mientras un agente te espera, o terminó y no has vuelto a él, los nombres de su
pestaña y su proyecto cambian de color despacio, como si respiraran, hasta que vas
a él. Una pestaña o proyecto que acabas de abrir se ilumina un momento, para que
tu vista lo encuentre.

Cuando un agente termina, falla o empieza a esperar, ouija toca la campana de la
terminal y un sonido suave que genera él mismo, a través del audio del sistema, así
que es igual en Linux, macOS y Windows y no necesita reproductor ni archivo de
sonido. Cada aviso tiene el suyo: tres notas que suben cuando un agente termina,
dos que bajan cuando falla, y un doble golpe cuando te espera. Donde no hay audio,
solo avisa la campana. La terminal en la que escribes también suena, pero no tiene
globo ni nada en el sobre, ya que está a la vista.

Lo que te dice un agente se guarda hasta que vas a él, y aparece en dos sitios.

- **Un sobre ✉** al final de la barra de pestañas, siempre ahí. Cuenta lo que no
  has abierto y se vuelve ámbar cuando llega un aviso.
- **Un globo bajo el sobre**, apuntando a él, para no tapar nada de la terminal en
  la que trabajas: `✓ #2 auth-fix is done` y `api — fix the login`, nombrando al
  agente como lo hace la barra lateral y siguiendo a su pestaña si la mueves o la
  renombras. Entra deslizándose, espera mientras el ratón está encima y se va solo
  a los ocho segundos. Haz clic para ir al agente, en `+2 more` para abrir la lista,
  y en `×` o con el botón derecho para ocultarlo. El aviso se queda en la lista.
- **La lista, bajo el sobre, a la derecha.** Haz clic en el sobre, o pulsa `i` en
  el tablero o `Alt+Shift+I` en cualquier sitio. Muestra cada agente que no se ha
  abierto, el más nuevo primero, con su proyecto, su tarea y cuánto hace. Haz clic
  en una entrada para ir a su agente, lo que cierra la lista y borra la entrada; su
  `×` o el botón derecho la borra sin ir. `clear all` (o `c`) la vacía. Con el
  teclado, `↑` `↓` (o `j` `k`) eligen una entrada, `Enter` va a ella y `x` la
  borra; la rueda la desplaza. `Esc`, `i`, el sobre o un clic fuera la cierra, y
  también una tecla del propio ouija, `Ctrl+Q` o un atajo `Alt+Shift`, que luego
  hace lo suyo.

Una entrada sale sola de la lista cuando el agente sigue o vas a él, y un aviso
nuevo de un agente reemplaza lo que dijo antes. Dos proyectos con el mismo nombre
aparecen como `api #1` y `api #2`. Las dos cosas son del propio ouija, así que
funcionan en cualquier terminal; en una pantalla demasiado pequeña para la lista,
no se abre.

Un aviso nunca te lleva a ningún sitio por su cuenta, así que lo que escribes se
queda con el agente al que escribes. Para ir al que lo mandó, haz clic en el globo
o en su línea de la lista.

Pulsa `m` en el tablero, o haz clic en `♪ on` en el título AGENTS, para silenciar
la campana y el sonido; entonces muestra `♪ off`, en rojo, y la elección se
conserva para la próxima ejecución.

Si el sonido está demasiado alto, bájalo sin silenciarlo. En el título AGENTS,
junto a `on` / `off`, `-` y `+` (o `[` y `]` en el tablero) bajan y suben el
volumen de los sonidos, y la escalera de al lado se ilumina al subir; haz clic en
un escalón para ir directo a él. Los niveles van de 0 (sin sonidos) a 4, el nivel
que tenían los sonidos antes de que hubiera volumen; un workspace que nunca lo
ajustó empieza en 3. Cada cambio a un nivel por encima de 0 reproduce una muestra.
La campana de la terminal no tiene volumen, porque la toca la terminal, así que se
queda con `m`. Los controles desaparecen cuando el título no tiene sitio para
ellos, como con "waiting" en una barra lateral estrecha, y las teclas siguen
funcionando. El volumen se conserva para la próxima ejecución.

El título cuenta los agentes que esperan (`AGENTS · 1 waiting`). Pulsa `a` en el
tablero, o `Alt+Shift+A` en cualquier sitio, para ir al que más te necesita:
primero los que esperan, luego los que tienen un error, luego los que terminaron.
Púlsalo otra vez para otro. `done` desaparece cuando escribes en esa terminal,
haces clic en ella o entras en ella.

> **ouija lee la pantalla, así que puede equivocarse.** Después de que mandas algo a
> un agente, una pantalla que sigue cambiando significa que trabaja, y `done` llega
> cuando se para; unas cuantas frases comunes indican aprobaciones, preguntas y
> errores. Las tres líneas de abajo se dejan fuera, ya que una línea de estado con
> reloj o coste sigue cambiando cuando el trabajo ha terminado. Un agente que anima
> el título de su terminal con un spinner en braille, o fija su progreso
> (OSC 9;4), aparece como trabajando mientras lo hace, y uno que toca la campana o
> manda una notificación (OSC 9, 777 o 99) aparece como terminado hasta que
> escribes en él: igual para todos los agentes, en todos los sistemas y en todas
> las terminales. Una pregunta por encima de la línea que dice que el agente
> trabaja, como una citada en un comando que ejecuta, no se toma como pregunta. Un
> agente que trabaja sin dibujar nada parece terminado, y una aprobación o un error
> escritos de otra forma parecen terminados o inactivos. Para estar seguro,
> [deja que el agente diga lo que hace](#let-the-agent-say-what-it-does).

## Dejar que el agente diga lo que hace {#let-the-agent-say-what-it-does}

Un agente con hooks puede decírselo a ouija él mismo, con `ouija status working`,
`waiting`, `done` o `idle`: entonces su pantalla no se lee, y nada es más seguro,
en todos los sistemas y en todas las terminales. Cada terminal del workspace se
identifica en `OUIJA_PANE`; fuera del workspace el comando no hace nada, así que
los hooks pueden quedarse configurados para todas las ejecuciones. `waiting`,
`done` e `idle` duran hasta que escribes en la terminal, y entonces su pantalla
vuelve a indicar el estado hasta que el agente diga algo más: un agente que solo
avisa cuando termina sigue apareciendo como trabajando. `working` dura hasta que
el agente dice algo más, hasta que pulsas `Esc` o `Ctrl+C` en su terminal, ya que
un agente que detienes no siempre lo avisa, o hasta que pasa un minuto sin señal
de trabajo: ningún movimiento en su pantalla, ningún spinner en su título, ningún
progreso. Para comprobar que una terminal lo oye, ejecuta `ouija doctor` en ella.

Claude Code, en `~/.claude/settings.json`:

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

Codex, en `~/.codex/config.toml`, avisa cuando termina su turno:

```toml
notify = ["ouija", "status", "done"]
```

Cualquier otro agente: ejecuta los mismos comandos desde los hooks que tenga, al
empezar su trabajo, cuando pide una aprobación y al terminar.

## Moverse entre el tablero y la terminal {#move-between-board-and-terminal}

La línea de estado dice adónde van tus teclas:

- **TERMINAL**: al programa. ouija se queda solo con `Ctrl+Q`, que vuelve al
  tablero, y estos atajos `Alt+Shift`:

  | Atajo | Hace |
  |---|---|
  | `Alt+Shift+←` `→` / `↑` `↓` | Cambiar de pestaña / proyecto |
  | `Alt+Shift+A` | Ir al agente que te necesita |
  | `Alt+Shift+Z` | Hacer zoom en una terminal de una pestaña con split |
  | `Alt+Shift+T` | Recuperar la última pestaña cerrada |
  | `Alt+Shift+F` | Ir a un proyecto o pestaña por su nombre |
  | `Alt+Shift+S` | Buscar texto en la salida |
  | `Alt+Shift+I` | Abrir lo que te dijeron los agentes |
  | `Alt+Shift+O` | Abrir el Limbo |
  | `Alt+Shift+E` | Ver los archivos del proyecto |
  | `Alt+Shift+G` | Revisar y hacer commit de los cambios |
  | `Alt+Shift+D` | Ver tus contenedores |
  | `Alt+Shift+L` | Escribir notas para la pestaña |
  | `Alt+Shift+W` | Activar o desactivar plugins |

  En un Mac, `Alt` es la tecla Option, y ouija escribe así los atajos en sus
  pantallas: `Option+Shift+A`, `Option+Shift+Z`, etc. Mira [En un Mac](#on-a-mac)
  si no hacen nada.

- **BOARD**: a ouija. Muévete con las flechas, y pulsa `?` para ver todas las
  teclas.

El ratón funciona en los dos. En una ventana pequeña, la barra lateral no puede
mostrar todos los proyectos o agentes: `↑2 ↓3` junto a un título cuenta los que
hay arriba y abajo, y la rueda sobre la lista se desplaza hasta ellos, igual que
arrastrar la barra de su borde derecho. La rueda recorre hacia atrás la salida de
una terminal; los programas que piden el ratón lo reciben en su lugar. Una
terminal con historial muestra una barra a la derecha de su texto: haz clic en
ella para ir ahí, o arrástrala. Funciona con cualquier programa, igual que
`Shift+PgUp` / `Shift+PgDn` y `Shift+rueda`.

### En un Mac {#on-a-mac}

Linux y Windows mandan `Alt` al programa tal cual. En un Mac la tecla Option
escribe símbolos (`Option+Shift+W` escribe `„`), y una terminal solo la manda como
`Alt` si se lo pides. Hasta entonces, los atajos `Alt+Shift` no hacen nada; la
primera vez que ouija ve a Option escribiendo un símbolo, lo dice en la línea de
estado, con el ajuste de tu terminal. Las mismas acciones nunca lo necesitan:
pulsa `Ctrl+Q` y luego la letra del tablero.

| Terminal | Ajuste |
|---|---|
| Ghostty | `macos-option-as-alt = true` (o `left`, para dejar la Option derecha para los símbolos) |
| iTerm2 | Profiles › Keys › **Left Option key: Esc+** |
| Terminal | Ajustes › Perfiles › Teclado › **Usar Opción como tecla Meta** |
| kitty | `macos_option_as_alt yes` |

## Copiar texto {#copy-text}

Arrastra sobre el texto de una terminal y suelta: lo marcado se copia. La
selección se queda dentro de esa terminal, y su pantalla se queda quieta mientras
arrastras. Una vez copiado, sigue marcado, sobre lo que muestre la pantalla para
entonces, hasta que pulsas una tecla, haces clic o giras la rueda.

- Mantén el ratón en el borde de arriba o de abajo de la terminal, o más allá, y
  la pantalla se desplaza y sigue seleccionando por la salida anterior. Suelta para
  copiarlo todo.
- Las líneas se parten donde se parten en la pantalla.
- Los agentes reciben tus clics como antes, pero arrastrar sobre ellos selecciona.
  Claude Code a pantalla completa (`"tui": "fullscreen"`) es la excepción: guarda
  su propio historial, que ouija no ve, así que el arrastre es de Claude. Arrastra
  hasta arriba o abajo de su pantalla y se desplaza y sigue seleccionando, y luego
  lo copia todo. Otros programas que piden el ratón, como los editores, también se
  quedan con el arrastre: usa el suyo, o mantén `Shift`.
- Haz clic derecho en lo que acabas de copiar para **Send to liber** (o pulsa
  `S`): el texto va al final de la página de [liber](#keep-notes-in-liber) de la
  pestaña, en líneas propias, y la página se abre ahí para que lo leas (`Esc` la
  cierra). La terminal no ve el clic. Una tecla, otro clic o la rueda, y la
  selección se olvida, así que el clic derecho vuelve a ser del programa. Una
  página llena, o liber desactivado, lo dice y no recibe nada.
  Donde un programa se queda con el arrastre, como Claude Code a pantalla
  completa, ouija no ve lo que copió. Ve por dónde pasó el arrastre, así que un clic
  derecho ahí lee el portapapeles del sistema, solo en ese momento, y muestra su
  primera línea en el menú antes de escribir nada. Necesita `wl-paste`, `xclip`,
  `xsel` o `pbpaste`; sin ninguno, el menú dice que no puede leer el portapapeles.
- `Shift`+arrastrar selecciona con tu propia terminal (en la mayoría), sobre todo
  lo que hay en la pantalla.

ouija copia a través del portapapeles del sistema y de la terminal (OSC 52), lo
que también funciona por SSH donde la terminal lo permite. No hay que instalar
nada: en Linux ouija usa `wl-clipboard`, `xclip` o `xsel` si hay alguno, y si no
guarda el texto él mismo, a través de X11 o XWayland. Donde no puede, como por SSH
en una terminal sin OSC 52, lo dice: entonces `Shift`+arrastrar selecciona con tu
terminal.

La lista completa está en la [referencia de la CLI](../reference/cli.md#ouija).

## Cerrar cosas {#close-things}

Cada proyecto, pestaña y terminal tiene una `×`. Cuando algo dentro sigue en
marcha, ouija pregunta antes, con **Cancel** seleccionado. Pulsa `y` para seguir.
Eliminar un proyecto lo quita de la lista y termina sus terminales; tus archivos
se quedan.

<p align="center">
  <img src="../../assets/screens/workspace-delete.png" alt="La pregunta que se hace antes de eliminar un proyecto: cuántas terminales terminan, y que los archivos no se tocan" width="800">
</p>

Cuando termina el programa de una terminal, como cuando escribes `exit` en su
shell, la terminal se cierra igual, sin preguntar: la última terminal de una
pestaña cierra la pestaña, y la última pestaña cierra el proyecto. Una pestaña
cerrada así se puede [recuperar](#bring-back-a-closed-tab). Tres cosas se quedan
abiertas, mostrando `(exited)`, para que puedas leer lo que hay en ellas:

- la última terminal de una pestaña fijada, y la de la única pestaña de un
  proyecto fijado;
- un comando que no arrancó, que muestra por qué;
- un programa que terminó en los tres segundos siguientes a arrancar, lo que
  significa que no pudo arrancar, por ejemplo una shell con un error en su archivo
  rc.

## Volver más tarde {#come-back-later}

ouija guarda los proyectos, sus pestañas, los nombres que les diste, la carpeta de
cada terminal, el agente que se ejecutaba en ella y los flags que le pasaste. La
siguiente ejecución se abre en el proyecto en el que estabas y **vuelve a arrancar
todos los agentes**, visibles o no, retomando su conversación:

| Agente | Se vuelve a arrancar con |
|---|---|
| `claude` | `claude --resume <id>`, su propia conversación; `claude --continue` donde ouija no puede saber cuál |
| `opencode` | `opencode --continue` |
| `codex` | `codex resume --last` |
| `ouija` | `ouija chat --continue` |
| `aider` | `aider --restore-chat-history` |
| `copilot` | `copilot --continue` |
| `cursor-agent` | `cursor-agent resume` |
| `gemini` | `gemini --resume latest` |
| `crush` | `crush --continue` |
| `amp` | `amp`, sin conversación |
| `agy` | `agy --continue` (Antigravity) |
| `goose` | `goose session --resume` |
| `qwen` | `qwen --continue` |
| `kimi` | `kimi --continue` |

Cualquier otro agente: `ouija agents add my-agent` (mira [`ouija agents`](../reference/cli.md#ouija-agents-list--add-name--remove-name)),
o `"agents": ["my-agent"]` en la configuración (mira el
[schema de configuración](../reference/config-schema.md)). El workspace lo lista
como a los demás a partir de la próxima vez que se abra, y lo vuelve a arrancar
con ese nombre, sin conversación que retomar.

Si arrancas un agente con otro nombre, como un alias `claude2` o `codex2` para una
segunda cuenta, ouija lo vuelve a arrancar con ese nombre. Lee el nombre de la
línea que escribes en la shell, y solo guarda uno que contenga el del propio
agente, como `claude-work` o `mycodex`; un alias como `cc` no se reconoce. El
programa que se ejecuta tiene que seguir llevando el nombre del agente: un script o
un enlace que mantiene otro no se ve como agente.

Los flags que escribes después del nombre de un agente vuelven con él, para todos
los agentes: `claude --model opus` vuelve como `claude --model opus --continue`, y
un agente que arrancaste con un flag que desactiva sus peticiones de permiso, como
el `--dangerously-skip-permissions` de Claude Code, vuelve sin pedir permiso, sin
confirmación de ouija. Un agente que arrancaste sin ellos vuelve sin ellos.

Solo se guardan flags simples, y el único valor que recibe un flag: letras,
dígitos y `_ . / : @ , + - =`. La lectura se detiene en la primera palabra que sea
otra cosa, como una comilla, un `;` o `$(…)`, o en un prompt. Donde una palabra
después de un flag podría ser su valor o el principio de un prompt, el flag se deja
fuera, para que una tarea nunca se vuelva a enviar. Los flags que desactivan las
preguntas o el sandbox de un agente no reciben valor, así que se conservan antes de
un prompt: los que llevan en el nombre `dangerously`, `yolo`, `bypass`,
`skip-permissions`, `auto-approve`, `always-approve` o `no-sandbox`.

Los flags que eligen la conversación o no abren el agente (`--resume`,
`--continue`, `-p`, `--help`…) nunca se guardan, ni las variables. Los flags van
justo después del nombre del agente, antes de lo que ouija añade para retomar, como
en `codex --yolo resume --last`. Un archivo guardado con cualquier otra cosa tiene
todos sus flags ignorados.

Para `claude`, ouija busca la conversación en `~/.claude` y en las otras carpetas
de tu home llamadas `.claude…`. Una segunda cuenta guardada en otro sitio retoma su
conversación más reciente.

Un agente del que saliste antes de cerrar ouija no se vuelve a arrancar. Salvo
`claude`, dos terminales de un mismo agente en la misma carpeta retomarían la
misma conversación, la más reciente, y escribirían en ella a la vez: solo arranca
una, y la otra se queda dormida, con una nota, hasta que entras en ella. Un agente
que ya está en marcha cuenta como la primera. Los comandos para los agentes que no
son `claude`, `opencode` y `ouija` vienen de su documentación y no se han probado.

El comando se escribe en la shell cuando está quieta y muestra su prompt, para que
un archivo de inicio que pregunta algo antes, como un aviso de actualización, no
tome el comando como respuesta. Una shell con un prompt que ouija no reconoce lo
recibe tras tres segundos de silencio, y cualquier shell tras ocho. Si escribes en
la terminal antes, ya no se escribe nada más por ti.

Un agente solo se vuelve a arrancar en la carpeta en la que se ejecutaba. Uno cuya
carpeta ouija no pudo leer, como un programa que se ejecuta como administrador en
Windows, no se vuelve a arrancar. Si una carpeta ya no existe, su terminal vuelve
dormida, y el agente arranca en una próxima ejecución, cuando vuelva la carpeta.
Entrar en esa terminal antes abre una shell en la carpeta en la que arrancó ouija,
y olvida el agente.

Las demás terminales vuelven **dormidas**: cada una se abre solo cuando entras en
su pestaña, en la carpeta en la que estaba. Los demás programas no se reinician.

Solo hay un workspace abierto a la vez. Un segundo `ouija` lo dice y sale; otros
comandos, como `ouija chat`, siguen funcionando.

Cerrar ouija, o una terminal, termina todos los procesos que hay en ella: primero
se les pide que terminen, como haría una terminal cerrada, y un tercio de segundo
después se mata lo que queda, en el grupo de la shell y en el que se ejecuta en
primer plano. Un programa que inicia una sesión propia, como un daemon, no se
alcanza. En Windows, ouija termina el programa que arrancó, y no cada proceso que
cuelga de él. El archivo que guarda, y dónde está, están en la
[referencia de la CLI](../reference/cli.md#ouija).

## Informar de un problema o enviar feedback {#report-a-problem-or-send-feedback}

Pulsa `F`, o haz clic en **feedback** al pie de la barra lateral. ouija muestra lo
que lleva el informe, y **Open** te lleva a una issue nueva en GitHub, que lees y
envías tú mismo; para eso hace falta una cuenta de GitHub. Lleva la versión de
ouija, el sistema, el nombre de la terminal y los nombres de los agentes abiertos
que ouija conoce, nunca los que añadiste, y nada de tus sesiones. Sin navegador,
ouija copia el enlace y lo muestra.

## Conocer los límites {#know-the-limits}

¿Algo no funciona como se describe aquí? Mira
[Resolver problemas comunes](troubleshooting.md).

- **Sin sandbox.** Los programas se ejecutan con tus propios permisos. Mira
  [Seguridad](../explanation/security.md#the-workspace-is-not-confined).
- **Los agentes en macOS y Windows no se han probado.** ouija también los busca
  ahí, pero solo Linux se ha usado con agentes reales. Windows no dice qué programa
  está en primer plano, así que uno que se deja en segundo plano también aparece en
  la lista.
- **Los estados de los agentes son una lectura de la pantalla**, salvo que el
  agente [diga lo que hace](#let-the-agent-say-what-it-does).
- **Las teclas que se queda tu terminal** nunca llegan a ouija. Revisa los atajos
  de tu terminal si una no hace nada.
- Algunos emoji formados por varios caracteres pueden desplazar el borde de una
  terminal.
