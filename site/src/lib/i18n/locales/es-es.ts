// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import type { Messages } from '../types';

export const ES_ES: Messages = {
  common: {
    skipToContent: 'Saltar al contenido',
    copy: 'Copiar',
    copied: 'Copiado',
    close: 'Cerrar',
    theme: 'Tema',
    switchTheme: 'Cambiar tema',
    switchToLight: 'Cambiar al tema claro',
    switchToDark: 'Cambiar al tema oscuro',
    language: 'Idioma',
    languageSwitcherLabel: 'Cambiar idioma',
    languageMenuLabel: 'Idiomas disponibles',
  },
  pageTitle: {
    home: 'ouija: el tablero de invocación de agentes',
    features: 'Features — ouija',
    docs: 'Documentación — ouija',
    doc: '{title} — docs de ouija',
  },
  pageDescription: {
    home: 'El tablero de invocación de agentes para tu terminal: ejecuta Claude Code, Codex o cualquier agente de código lado a lado en proyectos, pestañas y splits, y mira cuál te necesita. Un binario pequeño, sin cuenta y sin configuración.',
    features:
      'Todas las features de ouija: proyectos, pestañas, splits, estados de los agentes, alertas, Limbo, notas, archivos, cambios, actualizaciones y el harness de chat opcional con totems y MCP.',
    docs: 'La documentación completa de ouija: guías del workspace, harness propio de agentes, referencia de CLI y configuración, arquitectura y cómo contribuir.',
  },
  appSchema: {
    subCategory: 'Workspace de terminal para agentes de código con IA',
    featureList: {
      anyAgent: 'Ejecuta Claude Code, Codex, OpenCode, Antigravity, aider o cualquier agente de terminal lado a lado',
      projects: 'Proyectos con pestañas y hasta cuatro splits por pestaña',
      sidebar: 'Barra lateral con todos los agentes en ejecución y el estado de cada uno: idle, working, done, error, waiting',
      alerts: 'Notificaciones: un sonido suave, un globo y una bandeja de entrada cuando un agente termina, falla o te necesita',
      tabs: 'Pestañas y proyectos fijados, pestañas cerradas que vuelven, pestañas que descansan en el Limbo y vuelven con sus agentes, ir a una pestaña por su nombre',
      plugins:
        'Plugins para el trabajo alrededor de los agentes: buscar y leer archivos, revisar y hacer commit de cambios de git, ver contenedores Docker y sus logs, guardar notas para cada pestaña',
      restore: 'Restaura el workspace al reabrirlo',
      updates: 'Se actualiza solo desde la última release',
      binary: 'Un único binario Go para Linux, macOS y Windows, sin cuenta y sin clave de API',
    },
  },
  markdownCopy: {
    features: 'Features',
    everyFeature: 'Todas las features',
    install: 'Instalar',
    linuxMac: 'Linux y macOS',
    windows: 'Windows (PowerShell)',
    installMore: 'Todo lo demás sobre la instalación',
    faq: 'Preguntas frecuentes',
    more: 'Más',
    documentation: 'Documentación',
    sourceCode: 'Código fuente',
    forAssistants: 'Resumen para asistentes de IA',
  },
  analytics: {
    dialogAria: 'Analítica',
    prompt: '¿Podemos contar visitas con Google Analytics? Usa cookies. Si dices que no, no se carga nada.',
    no: 'No',
    yes: 'Sí',
  },
  nav: {
    sectionsAria: 'Secciones',
    home: 'Inicio',
    features: 'Features',
    files: 'Archivos',
    alerts: 'Alertas',
    install: 'Instalar',
    keys: 'Atajos',
    docs: 'Docs',
    github: 'GitHub',
  },
  boot: {
    opening: 'abriendo el workspace…',
    ready: 'listo',
    agentsLine: '3 agentes, lado a lado',
    skip: 'haz clic o pulsa cualquier tecla para omitir',
  },
  hero: {
    starPromptLead: '¿Te gusta ouija?',
    starPromptAction: 'Dale una estrella en GitHub',
    taglinePrefix: 'El tablero de ',
    taglineEmphasis: 'invocación de agentes.',
    pun: 'oui + ja = sí, sí. Invoca a tus agentes.',
    lede: 'Ejecuta Claude Code, Codex o cualquier agente lado a lado en proyectos, pestañas y splits, y ve cuál te necesita.',
    note: 'Probado en Linux, macOS y Windows con agentes reales.',
    systemTablistAria: 'Tu sistema',
    yourSystem: 'tu sistema',
    askYourAgent: 'Pídeselo a tu agente',
    agentPasteHint: 'Pega esto en Claude Code, Codex o cualquier agente y él instalará ouija por ti.',
    latestRelease: 'Última versión',
    starSingular: 'estrella',
    starPlural: 'estrellas',
    noAccountNoKey: 'Sin cuenta, sin clave de API',
    gettingStartedCta: 'Primeros pasos →',
  },
  converge: {
    terminalsLabel: 'Terminales',
    agentsLabel: 'Agentes',
    anyTerminal: 'cualquier terminal',
    anyAgent: 'cualquier agente',
    planchetteAria: 'ouija: míralo en una terminal',
    playAnimation: 'Reproducir la animación',
    pauseAnimation: 'Pausar la animación',
  },
  demo: {
    ariaLabel:
      'Demostración interactiva del workspace ouija en Ghostty: tres proyectos con sus pestañas, los agentes de cada uno y lo que están haciendo, Limbo, splits, los plugins para archivos, cambios, contenedores y notas, y la pantalla de bienvenida con su fuego. Los botones de abajo ejecutan ejemplos breves.',
    triesLabel: 'Míralo en acción:',
    tries: {
      need: 'el agente que te necesita',
      pin: 'fijar una pestaña',
      close: 'cerrarla y recuperarla',
      goto: 'ir a una pestaña por nombre',
      tab: 'una nueva pestaña',
      sound: 'escuchar las alertas',
      files: 'enviar una línea al agente',
      changes: 'revisar y hacer commit',
      docker: 'ver los contenedores',
      replay: '↺ volver a empezar',
    },
    shotsAria: {
      working:
        'Dos proyectos en la barra lateral, claude y codex lado a lado en el primero, y los tres agentes activos listados por proyecto con lo que hace cada uno',
      closing:
        'La pregunta que se hace antes de quitar un proyecto: cuántas terminales terminan y que los archivos no se tocan. Después se recupera una pestaña cerrada con T',
      files:
        'Un panel sobre las terminales lista los archivos y muestra uno en color. Se marca una línea y su ubicación se escribe en claude, lista para la pregunta',
      chat: 'Una respuesta del chat de ouija con sus herramientas, la salida de una prueba fallida y el diff aplicado',
    },
    controls: {
      foldSidebar: 'Plegar la barra lateral',
      showSidebar: 'Mostrar la barra lateral',
      projectsAndAgents: 'Proyectos y agentes',
      pinProject: 'Fijar el proyecto',
      closeProject: 'Cerrar el proyecto',
      newTab: 'Nueva pestaña',
      bringTabBack: 'Recuperar la pestaña',
      closeTerminal: 'Cerrar la terminal',
      closeSplit: 'Cerrar el split',
      notifications: 'Notificaciones',
      closeLimbo: 'Cerrar Limbo',
      forget: 'Olvidar {name}',
      changeAutoRest: 'Cambiar el descanso automático',
      lowerVolume: 'Bajar el volumen',
      raiseVolume: 'Subir el volumen',
      volumeLevel: 'Volumen {level}',
      closeFiles: 'Cerrar files',
      closeChanges: 'Cerrar changes',
      mark: 'Marcar {name}',
      closeDocker: 'Cerrar docker',
      copyAddress: 'Copiar la dirección',
      cpu: 'CPU',
      memory: 'Memoria',
      closeLiber: 'Cerrar liber',
      tabNotes: 'Notas de esta pestaña',
      closePlugins: 'Cerrar plugins',
      close: 'Cerrar',
      clear: 'Limpiar',
      hide: 'Ocultar',
    },
  },
  agents: {
    label: 'Cualquier agente que puedas invocar en una terminal:',
    yourShell: 'tu shell',
  },
  freedom: {
    eyebrow: 'Sin ataduras',
    titleLine1: 'Cualquier terminal. Cualquier agente.',
    titleLine2: 'Sin necesidad de IDE.',
    sub: 'Ejecuta tus agentes, lee el código y envíales la línea exacta, todo desde ouija. Conserva las herramientas que ya te gustan.',
    cards: {
      terminal: {
        title: 'Cualquier terminal',
        text: 'Ghostty, GNOME, Terminator o la que ya usas, con tu tipografía y tu fondo.',
      },
      agent: {
        title: 'Cualquier agente',
        text: 'claude, codex, agy, aider o cualquier otro que funcione en terminal. Varios a la vez, lado a lado.',
      },
      editor: {
        title: 'Tu editor',
        text: 'Abre un archivo en vim, helix o lo que indique `$EDITOR`, en una pestaña de ouija. O en una aplicación de tu sistema.',
      },
    },
  },
  homeFeatures: {
    eyebrow: 'Workspace',
    title: 'Un hogar para agentes inquietos.',
    sub: 'Proyectos, splits, alertas y restauración: el tablero mantiene cada agente a tu alcance.',
    cta: 'Ver todas las features',
  },
  files: {
    eyebrow: 'Archivos',
    title: 'Lee el código. Avisa al agente.',
    sub: 'Encuentra un archivo, léelo y envía la línea exacta a tu agente, sin salir de la terminal. Para editarlo, ábrelo en tu propio editor.',
    steps: {
      find: {
        title: 'Encuéntralo',
        text: 'Haz clic en `files` o pulsa [[Alt+Shift+E]]. Los archivos que tu terminal acaba de mencionar aparecen primero.',
      },
      read: {
        title: 'Léelo',
        text: 'Con colores, sobre tus terminales, que permanecen intactas. Haz clic en una línea para marcarla.',
      },
      send: {
        title: 'Envíalo',
        text: '[[Enter]] escribe el archivo, la línea o la carpeta en el agente. No se envía nada hasta que pulses Enter allí.',
      },
    },
  },
  alerts: {
    eyebrow: 'Notificaciones',
    title: 'Escucha quién llama.',
    sub: 'Ejecuta cinco agentes y observa uno. ouija te avisa cuando otro termina, falla o te necesita, con un tono, un globo y una bandeja de entrada. Nada tapa la terminal en la que trabajas.',
    cards: {
      tone: {
        title: 'Un tono',
        text: 'Tres notas ascendentes al terminar, dos descendentes si falla y un doble toque cuando te necesita. Suave y generado por el propio ouija, igual en cada sistema.',
      },
      balloon: {
        title: 'Un globo',
        text: 'Se desliza bajo la campana sin cubrir ninguna terminal, espera mientras el ratón está encima y desaparece solo. Haz clic para ir al agente.',
      },
      inbox: {
        title: 'Una bandeja de entrada',
        text: 'La campana cuenta lo que aún no has abierto. Pulsa [[Alt+Shift+I]] en cualquier parte para listarlo, lo más reciente primero, e ir a cualquier agente con un clic o [[Enter]].',
      },
    },
  },
  install: {
    eyebrow: 'Instalar',
    title: 'Invócalo con un comando.',
    tabsAria: 'Tu sistema',
    tabs: {
      askAgent: 'Pídeselo a tu agente',
      fromSource: 'Desde el código fuente',
    },
    comments: {
      noSudo: '# sin sudo: se instala en ~/.local/bin',
      powershell: '# PowerShell, sin permisos de administrador',
      agentsList: '# Claude Code, Codex, OpenCode, Antigravity, aider…',
    },
    pasteTitle: 'pega esto en tu agente',
    notes: {
      unixPrefix: 'Verificado con `SHA256SUMS`. amd64 y arm64.',
      downloadByHand: 'Descargar manualmente',
      winPrefix: 'Abre una nueva terminal después. La herramienta bash del agente necesita',
      winLink: 'Git for Windows',
      aiPrefix: 'Tu agente ejecuta el instalador sin preguntas, lo comprueba y pide permiso antes de cambiar tu `PATH`.',
      aiLink: 'Qué hace',
      goPrefix: 'Sin `make`: `go install ./cmd/ouija ./cmd/ouija-mcp`.',
      goLink: 'Guía de instalación',
    },
    steps: {
      install: {
        title: 'Instala',
        text: 'Copia el comando anterior en tu terminal o entrega el texto a tu agente.',
      },
      open: {
        title: 'Abre ouija en tu proyecto',
        text: 'Ejecuta estas dos líneas en tu terminal.',
      },
      click: {
        title: 'Elige un agente',
        text: 'Usa el agente que quieras: haz clic en *claude*, *codex*, *opencode* o cualquier otro que ouija encuentre en tu equipo. Se inicia dentro de tu proyecto. Eso es todo.',
      },
    },
  },
  keys: {
    eyebrow: 'Atajos',
    title: 'Todo tiene atajo.',
    sub: '[[Ctrl+Q]] sale de una terminal hacia el tablero. [[?]] allí muestra todas las teclas.',
    referencePrefix: 'Cada tecla y acción de ratón:',
    referenceLink: 'Referencia de la CLI',
    items: {
      switchTab: 'Pestaña anterior o siguiente',
      switchProject: 'Proyecto anterior o siguiente',
      needAgent: 'Ir al agente que te necesita',
      newItem: 'Nuevo proyecto, pestaña o split',
      pin: 'Fijar la pestaña o el proyecto',
      reopen: 'Recuperar una pestaña cerrada o elegir una',
      limbo: 'Enviar una pestaña a Limbo e invocarla de vuelta',
      goto: 'Ir a un proyecto o pestaña por su nombre',
      find: 'Buscar texto en la salida de la terminal',
      files: 'Mirar un archivo y enviarlo al agente',
      changes: 'Ver qué cambió y hacer commit',
      docker: 'Ver tus contenedores y sus logs',
      liber: 'Escribir notas para la pestaña',
      plugins: 'Activar o desactivar plugins',
      inbox: 'Abrir lo que te comunicaron los agentes',
      zoom: 'Ampliar una terminal de un split',
    },
  },
  roadmap: {
    eyebrow: 'Hoja de ruta',
    title: 'Lo que viene después.',
    items: {
      worktrees: {
        title: 'Una rama por agente',
        text: 'Cada agente trabaja en su propio git worktree para que ninguno pise a otro. Mira cada diff y quédate con el que prefieras.',
      },
      race: {
        title: 'Carrera de agentes',
        text: 'Envía la misma tarea a claude, codex y agy lado a lado y compara qué hizo cada uno.',
      },
      phone: {
        title: 'Responde desde el móvil',
        text: 'Cuando un agente te necesite, la alerta llega a tu teléfono y apruebas o respondes desde allí.',
      },
      persist: {
        title: 'Agentes que siguen adelante',
        text: 'Cierra ouija y tus agentes siguen trabajando para que una tarea larga sobreviva.',
      },
    },
  },
  harness: {
    eyebrow: 'También incluido',
    title: 'ouija tiene su propio agente.',
    sub: 'Ejecuta `ouija setup` una vez y luego `ouija chat` en cualquier terminal del workspace, como harías con `claude` o `codex`.',
    points: {
      chat: {
        title: 'Chat',
        text: 'Habla con tu proyecto en la terminal. Cada cambio espera tu confirmación.',
      },
      sandboxed: {
        title: 'En sandbox',
        text: 'En Linux y macOS, por defecto sus comandos no tienen red y solo escriben dentro del proyecto.',
      },
      anyModel: {
        title: 'Cualquier modelo',
        text: 'Anthropic, OpenAI, OpenRouter, OpenCode o modelos locales gratuitos con Ollama.',
      },
      totems: {
        title: 'Totems',
        text: 'Comandos listos para usar, como `ouija review` y `ouija task`. Cada paso es código, así que el modelo no puede saltárselo.',
      },
      inEditor: {
        title: 'En tu editor',
        text: 'Usa los totems desde Claude Code, Cursor u OpenCode (mediante MCP).',
      },
    },
    links: {
      chat: 'Chat →',
      totems: 'Totems →',
      security: 'Seguridad →',
    },
  },
  faq: {
    eyebrow: 'Preguntas',
    title: 'Pregunta al tablero.',
    categoryAria: 'Categoría de preguntas frecuentes',
    filters: {
      workspace: 'Workspace',
      harness: 'Harness',
      all: 'Todo',
    },
    tags: {
      workspace: 'Workspace',
      harness: 'Harness',
      general: 'General',
    },
    items: {
      'what-is-ouija': {
        q: '¿Qué es ouija?',
        aText:
          'El workspace de agentes para tu terminal. Ejecuta Claude Code, Codex, OpenCode, Antigravity, aider o cualquier otro agente de código lado a lado en proyectos, pestañas y splits, y ve cuál te necesita. También incluye un agente opcional propio (ouija chat).',
      },
      'replaces-agents': {
        q: '¿Sustituye a Claude Code o Codex?',
        aText:
          'No. Cada agente se ejecuta como su propia CLI real en su propia terminal, con los mismos comandos y sesión que ya usas. ouija solo les da un hogar compartido.',
      },
      'which-agents': {
        q: '¿Qué agentes funcionan con él?',
        aText:
          'Cualquier comando que se ejecute en una terminal: claude, codex, opencode, agy, aider, un servidor de desarrollo o una shell normal. ouija detecta los agentes en tu PATH y puedes añadir un comando personalizado con "ouija agents add <name>".',
      },
      plugins: {
        q: '¿Puedo revisar los cambios de mis agentes desde aquí?',
        aText:
          'Sí. La barra de abajo del workspace tiene plugins: changes revisa el diff y hace commits, files busca y lee tu código, docker muestra tus contenedores y sus logs, y liber guarda notas para cada pestaña. Pulsa w en el tablero para desactivar los que no uses.',
      },
      'account-key': {
        q: '¿Necesito una cuenta o una clave de API?',
        aText:
          'El workspace no necesita ninguna de las dos cosas. Tus agentes siguen usando el inicio de sesión que ya tengan. Solo el ouija chat/totems opcional necesita clave de proveedor o un Ollama local (sin clave).',
      },
      'needs-me': {
        q: '¿Cómo sé cuándo un agente me necesita?',
        aText:
          'Un tono suave, un globo en la barra de pestañas y una bandeja de entrada muestran qué requiere tu atención; haz clic en cualquiera para saltar al agente. Los estados se leen de la terminal salvo que el agente los informe con "ouija status", así que pueden fallar. Pulsa m para silenciar el sonido y la campana.',
      },
      close: {
        q: '¿Qué pasa cuando cierro ouija?',
        aText:
          'Los agentes se reinician en la siguiente ejecución y reanudan su conversación cuando es compatible, pero una tarea en curso no se conserva. Una pestaña cerrada puede recuperarse con T. Una pestaña en Limbo detiene sus agentes para liberar memoria y regresa al invocarla.',
      },
      updates: {
        q: '¿Se actualiza ouija solo?',
        aText:
          'Sí. Una instalación desde un release busca actualizaciones y descarga la nueva versión en segundo plano, luego muestra "Update ready" (pulsa u para aplicar o reinicia; en Windows, vuelve a abrir). También puedes ejecutar "ouija update" (--check/--rollback) o configurar "update" como "notify" u "off".',
      },
      uninstall: {
        q: '¿Cómo lo desinstalo?',
        aText:
          'Ejecuta `ouija uninstall`. Primero pregunta y luego elimina los programas, la línea del PATH y la fuente de iconos que instaló ouija. Tus ajustes y proyectos se conservan, y te indica dónde están.',
      },
      safe: {
        q: '¿Es seguro? ¿El workspace toca mis archivos?',
        aText:
          'Los agentes del workspace corren con tus permisos normales de terminal (archivos y red), igual que en cualquier terminal; el workspace no añade sandbox. Solo ouija chat, el agente opcional del harness, se ejecuta en sandbox. Quitar un proyecto nunca toca tus archivos.',
      },
      saved: {
        q: '¿Qué guarda el workspace?',
        aText:
          'Guarda tus proyectos, pestañas, nombres, carpetas de terminal y qué agente/argumentos se ejecutaron para poder restaurarlos. No guarda la salida de la terminal ni lo que escribiste en los agentes.',
      },
      cost: {
        q: '¿Es gratis? ¿Pago por uso de API?',
        aText:
          'ouija es gratuito y de código abierto (MIT). Tus agentes de código usan las cuentas/sesiones que ya tienes. El ouija chat opcional usa el proveedor o Ollama local que configures.',
      },
      systems: {
        q: '¿En qué sistemas funciona?',
        aText:
          'Linux, macOS y Windows, como un único binario Go pequeño: amd64 y arm64 en Linux y macOS, amd64 en Windows. Está probado con agentes reales en Linux; macOS y Windows aún están poco probados.',
      },
      harness: {
        q: '¿Qué es ouija chat / el harness?',
        aText:
          'Un agente opcional incluido con ouija: una TUI de chat, totems en Go (task, review, doc, sticker) e integración MCP para editores. Corre en tu proyecto y es la única parte aislada en sandbox por ouija.',
      },
      totems: {
        q: '¿Qué son los totems?',
        aText:
          'Flujos integrados escritos en código Go, no archivos de prompt: `task`, `review`, `doc` y `sticker`. Sus pasos corren en código, así que son comprobables y no dependen de que el modelo recuerde cada paso. También puedes crear los tuyos.',
      },
      'harness-setup': {
        q: '¿Necesito configuración previa para usar chat o totems?',
        aText:
          'Sí. Ejecuta `ouija setup` una vez para elegir proveedor/modelo y clave de API (o usa Ollama local sin clave). Luego usa `ouija chat` o ejecuta un totem como `ouija review` dentro de tu proyecto (`ouija init` es opcional para configuración por proyecto).',
      },
      mcp: {
        q: '¿Puedo usar totems en mi editor?',
        aText:
          'Sí. `ouija mcp install` registra ouija en Claude Code, Cursor u OpenCode para que puedas llamar a los totems como herramientas MCP desde tu editor.',
      },
    },
  },
  footer: {
    madeWithTemplate: 'hecho con {heart} por la comunidad {org}',
    loveLabel: 'amor',
    legalTail: 'ouija · oui + ja = sí, sí · ',
    nav: {
      features: 'Features',
      github: 'GitHub',
      docs: 'Docs',
      changelog: 'Changelog',
      releases: 'Versiones',
      security: 'Seguridad',
    },
  },
  featuresPage: {
    eyebrow: 'Features',
    title: 'Qué hace ouija.',
    intro: 'Ejecuta agentes lado a lado, ve quién te necesita, conserva tu trabajo y lee archivos sin salir de la terminal.',
    statsAria: 'De un vistazo',
    stats: {
      agentStates: 'estados de agente',
      splitsPerTab: 'splits por pestaña',
      plugins: 'plugins',
      smallBinary: 'binario compacto',
    },
    installCta: 'Instalar ouija',
    docsCta: 'Leer la documentación',
    chaptersNavAria: 'Capítulos de features',
    demoTabsAria: 'Pantallas de ouija',
    demoTabs: {
      agents: 'Agentes',
      safety: 'Seguridad',
      files: 'Archivos',
      chat: 'Chat',
    },
    groups: {
      workspace: {
        navLabel: 'Workspace',
        hint: 'Cualquier CLI, ratón y búsqueda',
        eyebrow: 'El tablero',
        title: 'Proyectos, pestañas y splits',
        description:
          'Pon cada agente en su propio proyecto, pestaña o panel. La terminal se comporta como una terminal: ratón, búsqueda, redimensionado y los atajos que ya usas.',
      },
      attention: {
        navLabel: 'Alertas',
        hint: 'Estados, alertas y bandeja',
        eyebrow: 'La barra lateral',
        title: 'Ve quién te necesita',
        description:
          'La barra lateral muestra qué hace cada agente. Salta al que está esperando, silencia el ruido y conserva solo los avisos que quieres.',
      },
      safety: {
        navLabel: 'Seguridad',
        hint: 'Fijar, restaurar y Limbo',
        eyebrow: 'Nada se pierde',
        title: 'Cierra, descansa y vuelve luego',
        description:
          'Fija lo importante, pide confirmación antes de cerrar trabajo en marcha, descansa pestañas inactivas y restaura todo el tablero al reabrir ouija.',
      },
      plugins: {
        navLabel: 'Plugins',
        hint: 'Archivos, cambios, docker y notas',
        eyebrow: 'La barra de herramientas',
        title: 'Plugins para el trabajo alrededor de los agentes',
        description:
          'Lee archivos y envía la línea exacta, revisa y haz commit de cambios, vigila tus contenedores y guarda notas por pestaña. Activa o desactiva cada plugin por proyecto.',
      },
      setup: {
        navLabel: 'Instalar',
        hint: 'Actualizaciones, iconos y el binario',
        eyebrow: 'Configuración',
        title: 'Pequeño y siempre al día',
        description:
          'Mantén el binario actualizado, mejora la nitidez de los iconos con una Nerd Font y ejecuta un único binario ligero en Linux, macOS y Windows.',
      },
      harness: {
        navLabel: 'Chat',
        hint: 'Chat, sandbox y totems',
        eyebrow: 'Opcional',
        title: 'El agente propio de ouija',
        description:
          'Un chat opcional, aislado en sandbox por defecto, con flujos en Go llamados totems y un servidor MCP para tu editor.',
      },
    },
    items: {
      'any-agent': {
        title: 'Cualquier agente',
        text: '`claude`, `codex`, `opencode`, `agy`, `aider`, un servidor de desarrollo o una shell normal. Cada uno corre como la CLI real que ya es.',
      },
      projects: {
        title: 'Proyectos como workspaces',
        text: 'Cada proyecto conserva sus propias pestañas, con el nombre de su carpeta o como prefieras, y la rama git al lado.',
      },
      splits: {
        title: 'Hasta cuatro, lado a lado',
        text: 'Uno escribe, otro revisa. Divide una pestaña en hasta cuatro terminales y dale a cada agente la suya.',
      },
      'real-terminal': {
        title: 'Una terminal real',
        text: 'Colores, desplazamiento con la rueda del ratón, pegado, [[Shift+Enter]] y el fondo de tu propia terminal.',
      },
      mouse: {
        title: 'También con ratón',
        text: 'Haz clic en pestañas, botones y `×`. Arrastra para reordenar o selecciona texto para copiar, sin salir del tablero.',
      },
      find: {
        title: 'Buscar texto',
        text: '[[f]] o [[Ctrl+F]] busca en la salida de la terminal en la que estás, sin salir de ella.',
      },
      'go-to': {
        title: 'Ir por nombre',
        text: 'Pulsa [[/]] y escribe el nombre de un proyecto o pestaña; ouija te lleva allí sin buscar por la barra.',
      },
      'make-it-fit': {
        title: 'Ajusta el tamaño',
        text: 'Haz zoom en una terminal con [[z]], redimensiona un split con [[<]] [[>]] [[-]] [[+]] e iguala los paneles con [[=]].',
      },
      'rename-reorder': {
        title: 'Renombrar y reordenar',
        text: 'Renombra una pestaña o proyecto al vuelo con [[r]] o [[R]], arrástralos para ordenarlos y oculta la barra lateral con [[b]].',
      },
      states: {
        title: 'Mira quién te llama',
        text: 'La barra lateral lista cada agente por proyecto e indica si está inactivo, trabajando, terminado, con error o esperando por ti.',
      },
      jump: {
        title: 'Salta al que te necesita',
        text: 'Pulsa [[a]] y ouija te lleva directamente al agente que está esperando, esté donde esté.',
      },
      alerts: {
        title: 'Alertas',
        text: 'Un tono suave, un globo y una bandeja de entrada te avisan cuando un agente termina, falla o te necesita. Nada cubre la terminal activa.',
      },
      inbox: {
        title: 'Una bandeja, sin misterios',
        text: 'El sobre cuenta lo que no has abierto. Pulsa [[Alt+Shift+I]] en cualquier parte para listarlo, lo más reciente primero.',
      },
      mute: {
        title: 'Silencio y volumen',
        text: '[[m]] silencia la campana y el sonido; [[[]] y [[]]] cambian el volumen de los tonos.',
      },
      pins: {
        title: 'Fija lo importante',
        text: 'Una pestaña o proyecto fijado queda primero y no se cierra por accidente: desfíjalo antes.',
      },
      'close-guard': {
        title: 'Nada se cierra por sorpresa',
        text: 'Cerrar una terminal, pestaña o proyecto que sigue corriendo pide confirmación antes, y tus archivos nunca se tocan.',
      },
      'closed-tabs': {
        title: 'Las pestañas cerradas vuelven',
        text: '[[T]] recupera la última pestaña cerrada y [[C]] te deja elegir cuál abrir.',
      },
      restore: {
        title: 'Vuelve como lo dejaste',
        text: 'Reabre ouija y tus proyectos, pestañas y carpetas se restauran. Tus agentes arrancan de nuevo en las conversaciones en que estaban.',
      },
      limbo: {
        title: 'Descansa en Limbo',
        text: '[[o]] deja la pestaña activa en Limbo: sus agentes terminan y liberan memoria. [[O]] la trae de vuelta con los agentes en sus conversaciones. Solo pueden descansar pestañas con agentes, y la pantalla anterior no vuelve.',
      },
      'idle-rest': {
        title: 'Descansa lo que puede esperar',
        text: 'Cuando los agentes de una pestaña quedan quietos y fuera de vista un tiempo (dos horas por defecto), ouija pregunta si enviarla a descansar para no acumular memoria.',
      },
      files: {
        title: 'Mira el código',
        text: '`files` ([[e]] o [[Alt+Shift+E]]) abre un panel para buscar, explorar y leer los archivos del proyecto sobre tus terminales intactas.',
      },
      'send-line': {
        title: 'Envía la línea exacta',
        text: '[[Enter]] escribe el archivo, la línea o la carpeta elegida en el prompt del agente. No se envía nada hasta que pulses Enter allí.',
      },
      changes: {
        title: 'Cambios y commits',
        text: '[[g]] o [[Alt+Shift+G]] revisa qué cambió, muestra el historial en grafo y hace commits sin salir de ouija.',
      },
      plugins: {
        title: 'Plugins',
        text: '[[w]] activa o desactiva los plugins de la barra de abajo: files, changes, docker y liber. La elección se guarda entre sesiones.',
      },
      docker: {
        title: 'Docker',
        text: 'El plugin `docker` lista los contenedores del equipo, sigue sus logs, abre una shell dentro de ellos y los inicia, detiene o reinicia.',
      },
      liber: {
        title: 'Notas para cada pestaña',
        text: '`liber` ([[B]] o [[Alt+Shift+L]]) guarda una página de notas propias para cada pestaña. Descansa en Limbo y vuelve con ella.',
      },
      updates: {
        title: 'Se mantiene al día',
        text: 'Una versión instalada descarga la siguiente por sí sola. Pulsa [[u]] para reiniciar en ella o ejecuta `ouija update` manualmente.',
      },
      'nerd-font': {
        title: 'Iconos más nítidos',
        text: 'Con una Nerd Font los botones se ven más nítidos y uniformes. Sin ella, los mismos botones muestran símbolos simples compatibles con cualquier terminal.',
      },
      'one-binary': {
        title: 'Un binario pequeño',
        text: 'Escrito en Go, para Linux, macOS y Windows. Linux es donde más se prueba. El workspace no necesita cuenta ni clave de API: tus agentes conservan sus sesiones.',
      },
      chat: {
        title: 'Chat',
        text: 'Habla con tu proyecto en la terminal. Cada edición espera tu aprobación y muestra el diff antes de aplicarse.',
      },
      sandbox: {
        title: 'En sandbox',
        text: 'En Linux y macOS sus comandos no tienen red y solo escriben dentro del proyecto. Los secretos quedan bloqueados para sus herramientas.',
      },
      'any-model': {
        title: 'Cualquier modelo',
        text: 'Anthropic, OpenAI, OpenRouter, OpenCode o modelos locales gratuitos con Ollama.',
      },
      totems: {
        title: 'Totems',
        text: 'Flujos listos como `ouija task`, `review`, `doc` y `sticker`. Cada paso es código, así que el modelo no puede saltárselo.',
      },
      knowledge: {
        title: 'Conocimiento del proyecto',
        text: '`ouija learn` guarda un dato que el chat y el totem `task` pueden usar. `ouija generate totem` crea la estructura de tu propio totem.',
      },
      mcp: {
        title: 'En tu editor',
        text: '`ouija mcp install` ofrece los totems a Claude Code, Cursor y OpenCode.',
      },
      'setup-trust': {
        title: 'Configuración fiable',
        text: '`setup` e `init` hacen unas pocas preguntas y guardan tu configuración; `trust` aprueba una configuración de proyecto que no escribiste; `doctor` comprueba que todo esté conectado.',
      },
    },
  },
  docs: {
    shell: {
      sidebarAria: 'Barra lateral de la documentación',
      footerText: 'documentación de ouija · licencia MIT · creado por discorgento',
      footerAria: 'Pie de página de la documentación',
      writingDocs: 'Escribir docs',
      issues: 'Issues',
      security: 'Seguridad',
    },
    header: {
      openNavAria: 'Abrir navegación de la documentación',
      docs: 'Docs',
      searchAria: 'Buscar en la documentación',
      searchPlaceholder: 'Buscar docs…',
      globalNavAria: 'Global',
      home: 'Inicio',
      github: 'GitHub',
    },
    appbar: {
      navAria: 'Navegación de la documentación',
      back: 'Volver',
      backAria: 'Volver al inicio',
      menu: 'Menú',
      menuAria: 'Abrir menú de documentación',
      search: 'Buscar',
      searchAria: 'Buscar en la documentación',
      docs: 'Docs',
      github: 'GitHub',
    },
    sidebar: {
      navAria: 'Documentación',
      overview: 'Resumen',
      community: 'Comunidad',
      issues: 'Issues',
      pullRequests: 'Pull requests',
      changelog: 'Changelog',
      drawerAria: 'Navegación de la documentación',
      drawerTitle: 'Documentación',
      closeNavAria: 'Cerrar navegación',
    },
    groups: {
      Start: 'Inicio',
      Workspace: 'Workspace',
      'Own agent (Harness)': 'Agente propio (Harness)',
      'Reference & Trust': 'Referencia y Confianza',
      'Extending & Contributing': 'Ampliar y contribuir',
    },
    quadrants: {
      Tutorial: 'Tutorial',
      'How-to': 'Guía práctica',
      Reference: 'Referencia',
      Explanation: 'Explicación',
    },
    audiences: {
      user: 'usuario',
      developer: 'desarrollador',
      reference: 'referencia',
      explanation: 'explicación',
    },
    entries: {
      'getting-started': {
        title: 'Primeros pasos',
        navLabel: 'Primeros pasos',
        summary: 'De cero a tener tus agentes funcionando lado a lado en pocos minutos.',
      },
      install: {
        title: 'Instalar',
        navLabel: 'Instalar',
        summary: 'Un comando o tu agente, además de actualizaciones, desinstalación, archivos precompilados y procedencia.',
      },
      icons: {
        title: 'Iconos',
        navLabel: 'Iconos',
        summary: 'Iconos más nítidos con una Nerd Font: qué terminales los muestran, qué se instala y cómo revertirlo.',
      },
      workspace: {
        title: 'Usar el workspace',
        navLabel: 'Usar el workspace',
        summary:
          'Proyectos, pestañas, splits, fijados, Limbo, estados de agentes, notificaciones, restauración y plugins: files, changes, docker y liber.',
      },
      files: {
        title: 'Ver y editar archivos',
        navLabel: 'Archivos y editor',
        summary: 'Busca, copia, explora, edita y guarda archivos sin salir del workspace.',
      },
      troubleshooting: {
        title: 'Resolver problemas comunes',
        navLabel: 'Problemas comunes',
        summary: 'Teclas que no hacen nada, estados incorrectos, iconos, agentes que no vuelven y copiado.',
      },
      configure: {
        title: 'Configuración inicial',
        navLabel: 'Configurar',
        summary: 'ouija setup, ouija init, capas de configuración y claves API de proveedores.',
      },
      chat: {
        title: 'Usar la TUI de chat',
        navLabel: 'TUI de chat',
        summary: 'Aprobaciones, permisos, cola de mensajes y sesiones interactivas de chat.',
      },
      'run-totems': {
        title: 'Ejecutar un totem',
        navLabel: 'Ejecutar un totem',
        summary: 'Totems en Go integrados (task, review, doc, sticker) y estadísticas por ejecución.',
      },
      'integrate-mcp': {
        title: 'Integración MCP',
        navLabel: 'Integración MCP',
        summary: 'Expón los totems de ouija en Claude Code, Cursor u OpenCode.',
      },
      totems: {
        title: 'Totems',
        navLabel: 'Totems explicados',
        summary: 'Por qué un totem es Go compilado, qué ofrece el engine y cuándo usarlo.',
      },
      cli: {
        title: 'Referencia de la CLI',
        navLabel: 'CLI y atajos',
        summary: 'Todos los comandos, opciones, atajos de teclado, acciones de ratón y códigos de salida.',
      },
      'config-schema': {
        title: 'Schema de configuración',
        navLabel: 'Schema de config',
        summary: 'JSON Schema global, de proyecto y del engine, junto con el orden de precedencia.',
      },
      environment: {
        title: 'Variables de entorno',
        navLabel: 'Entorno',
        summary: 'Todas las variables de entorno que lee ouija, con ejemplos prácticos.',
      },
      'trace-schema': {
        title: 'Schema de trace',
        navLabel: 'Schema de trace',
        summary: 'Formato JSON Perfetto para --trace-file.',
      },
      security: {
        title: 'Modelo de seguridad',
        navLabel: 'Modelo de seguridad',
        summary: 'Permisos del workspace frente a las cinco capas de defensa del harness opcional y riesgos aceptados.',
      },
      architecture: {
        title: 'Arquitectura',
        navLabel: 'Arquitectura',
        summary: 'Paquetes, flujo de datos, funcionamiento interno del workspace y pipeline del engine.',
      },
      'file-editor': {
        title: 'El editor de archivos',
        navLabel: 'Editor de archivos',
        summary: 'Cómo el panel files lee, edita y guarda, y por qué está diseñada así.',
      },
      engine: {
        title: 'Engine',
        navLabel: 'Engine',
        summary: 'Bucle ReAct, streaming, control de presupuesto, proveedores y límites de contexto.',
      },
      'add-totem': {
        title: 'Añadir un totem',
        navLabel: 'Añadir un totem',
        summary: 'Crea un nuevo totem Go compilado dentro o fuera del repositorio.',
      },
      'add-provider': {
        title: 'Añadir un proveedor',
        navLabel: 'Añadir un proveedor',
        summary: 'Implementa un nuevo adaptador de backend LLM.',
      },
      contribute: {
        title: 'Contribuir',
        navLabel: 'Contribuir',
        summary: 'Flujo de desarrollo, convenciones de código, commits y pruebas de CI.',
      },
      'writing-docs': {
        title: 'Escribir documentación',
        navLabel: 'Escribir docs',
        summary: 'Guía de estilo, estructura Diátaxis, vista previa local, comprobación de enlaces e i18n.',
      },
    },
    search: {
      dialogAria: 'Buscar en la documentación',
      placeholder: 'Buscar guías, comandos, teclas, config…',
      inputAria: 'Buscar en la documentación',
      closeAria: 'Cerrar búsqueda',
      resultsAria: 'Resultados de búsqueda',
      emptyTitle: 'Sin coincidencias para "{query}".',
      emptyHint: 'Prueba con "limbo", "split", "sandbox" o "Alt+Shift".',
      footerNavigate: 'navegar',
      footerOpen: 'abrir',
      footerClose: 'cerrar',
      hubButton: 'Buscar comandos, atajos o guías',
    },
    toc: {
      onThisPage: 'En esta página',
    },
    prose: {
      screenshotPreview: 'Vista previa de captura',
      screenshot: 'Captura de pantalla',
      closePreviewAria: 'Cerrar vista previa de la imagen',
    },
    article: {
      audienceLabel: 'Público: {audience}',
      readTime: '{minutes} min de lectura',
      editOnGithub: 'Editar / ver en GitHub',
      pagerAria: 'Navegación de página',
      previous: 'Anterior',
      next: 'Siguiente',
      englishNoticeTitle: 'Esta página aún no está traducida',
      englishNoticeBody:
        'El menú, los títulos y las guías interactivas están en español, pero el texto de esta página sigue en inglés. Las páginas que ya están traducidas aparecen en español.',
    },
    hub: {
      home: 'Inicio',
      docs: 'Docs',
      title: 'documentación de ouija',
      lead: 'Ejecuta Claude Code, Codex, OpenCode o cualquier agente de terminal lado a lado en proyectos, pestañas y splits — con barra lateral en vivo, notificaciones y un harness opcional en sandbox.',
      startCta: 'Empezar en 2 minutos',
      firstStepsTitle: 'Los 3 primeros pasos',
      firstSteps: {
        install: {
          title: 'Instala el binario',
          text: 'Un script para Linux/macOS o PowerShell en Windows, verificado con SHA256.',
        },
        run: {
          title: 'Ejecuta tus primeros agentes',
          text: 'Abre un proyecto, inicia un agente, divide otro al lado y vuelve a abrir más tarde.',
        },
        master: {
          title: 'Domina el workspace',
          text: 'Revisa y haz commit de cambios, descansa pestañas en Limbo y usa hooks para estados exactos.',
        },
      },
      twoPartsTitle: 'Dos partes, un binario',
      coreWorkspaceTitle: 'Workspace principal (`ouija` a secas)',
      coreWorkspaceBody:
        'Proyectos, pestañas, hasta cuatro terminales lado a lado, estados de agentes, notificaciones, Limbo, restauración de sesión y plugins para archivos, cambios git, Docker y notas. No requiere cuenta ni clave de API; los agentes mantienen sus sesiones y corren con tus permisos normales de terminal.',
      optionalHarnessTitle: 'Harness integrado opcional (`ouija chat` y totems)',
      optionalHarnessBody:
        'Una TUI de chat interactiva, flujos en Go (`task`, `review`, `doc`, `sticker`) y servidor MCP — protegidos por cinco capas de seguridad y una clave de proveedor (u Ollama local).',
      pluginsTitle: 'Trabaja sin salir del workspace',
      pluginsNote: 'Cada botón de la barra de abajo abre un panel sobre tus terminales, que siguen funcionando debajo.',
      guidesTitle: 'Guías y referencia',
      minSuffix: 'min',
      collabTitle: 'Colabora en ouija y su documentación',
      collabNote:
        'Toda la documentación vive en `docs/` como Markdown bajo licencia MIT y alimenta tanto a GitHub como a este sitio. La interfaz soporta EN_US, PT_BR y ES_ES.',
      collabLinks: {
        writingDocsTitle: 'Escribir docs',
        writingDocsDesc: 'Guía de estilo, estructura Diátaxis, vista previa local y flujo de i18n.',
        contributeTitle: 'Contribuir a ouija',
        contributeDesc: 'Flujo de trabajo, convenciones Go, Conventional Commits y comprobaciones de CI.',
        issuesTitle: 'Abrir un issue en GitHub',
        issuesDesc: 'Reporta un error, documentación confusa o propón una feature o un totem.',
        pullsTitle: 'Pull requests y revisiones',
        pullsDesc: 'Envía mejoras de documentación o cambios de código para revisión.',
        guideBadge: 'Guía',
      },
    },
    plugins: {
      onBoardPrefix: 'en el tablero, o',
      items: {
        files: 'Busca y lee un archivo, y envíalo, o una línea o carpeta, a tu agente.',
        changes: 'Revisa el diff, haz commit, pull y push, cambia o fusiona ramas.',
        docker: 'Mira tus contenedores, sus logs y consumo; inícialos, deténlos, limítalos o abre una shell dentro.',
        liber: 'Guarda una página de notas por cada pestaña. Los agentes nunca la ven.',
        plugins: 'Activa o desactiva los demás plugins. Uno desactivado no ejecuta nada.',
      },
    },
    enhancements: {
      copyCommandAria: 'Copiar comando',
      guidePathAria: 'Ruta de la guía',
      coreWorkspaceBadge: 'Workspace principal · {range}',
      noAccountNoKey: 'Sin cuenta, sin clave de API',
      optionalHarnessBadge: 'Harness opcional · {range}',
      requiresKeyOrOllama: 'Requiere clave de proveedor u Ollama',
      stepSingle: 'Paso {num}',
      stepRange: 'Pasos {first}–{last}',
      statesAria: 'Estados de agentes y navegación',
      statesHead: 'Barra lateral y estados de notificación',
      statesJumpPrefix: 'Saltar al siguiente que te necesita:',
      statesOr: 'o',
      statesDesc: {
        idle: 'En reposo en el prompt',
        working: 'Generando o ejecutando herramientas',
        done: 'Terminado, sin leer (3 notas ascendentes)',
        error: 'Terminó con error (2 notas descendentes)',
        waiting: 'Necesita aprobación/entrada (doble toque)',
      },
      jumpPills: {
        splits: 'Splits y tamaño',
        pins: 'Fijados',
        limbo: 'Limbo',
        hooks: 'Hooks de agente',
        copy: 'Copiar texto',
        restore: 'Restaurar sesión',
        limits: 'Límites',
        troubleshooting: 'Solucionar problemas',
      },
      pluginsWidgetAria: 'Plugins del workspace',
      pluginsWidgetHead: 'Plugins en la barra de abajo',
      pluginsWidgetSub: 'Haz clic en uno o usa su tecla',
      shortcutsAria: 'Filtro interactivo de atajos',
      shortcutsTitle: 'Guía rápida de teclas y ratón del workspace',
      shortcutsPlaceholder: 'Filtrar teclas o acciones (limbo, split…)',
      shortcutsFilterInputAria: 'Filtrar atajos',
      shortcutsFilterModeAria: 'Filtrar por modo',
      shortcutsTableAria: 'Atajos filtrados',
      shortcutsCols: {
        where: 'Dónde',
        key: 'Tecla',
        mouse: 'Ratón',
        action: 'Acción',
      },
      shortcutsEmpty: 'Ningún atajo coincide con "{query}".',
      shortcutsModes: {
        All: 'Todos',
        Board: 'Tablero',
        Both: 'Ambos',
        Terminal: 'Terminal',
        'Limbo list': 'Lista de Limbo',
      },
      precedenceAria: 'Orden de precedencia de la configuración',
      precedenceHead: 'Precedencia (de mayor a menor)',
      precedenceLink: 'Ver reglas ↓',
      precedenceLayers: {
        project: {
          label: 'Configuración del proyecto',
          detail: '.ouija/config.json, o el archivo indicado con --config',
        },
        global: {
          label: 'Configuración global',
          detail: '~/.config/ouija/config.json, escrito por ouija setup',
        },
        defaults: {
          label: 'Valores por defecto',
          detail: 'lo que se aplica cuando ninguno lo define',
        },
      },
      precedenceNote:
        'Algunas claves de un proyecto solo se aplican tras `ouija trust`. Para una sola ejecución, `OUIJA_THEME` y `OUIJA_UPDATE` sustituyen a `theme` y `update`.',
      securityAria: 'Resumen de límites de seguridad',
      securityWorkspaceTitle: 'Workspace (`ouija`) — Sin sandbox',
      securityWorkspaceBody:
        'Los agentes externos (`claude`, `codex`, `opencode`) se ejecutan con tus permisos normales de terminal para archivos y red.',
      securityHarnessTitle: 'Harness opcional (`ouija chat` / totems) — {count} capas',
      securityHarnessBody:
        'Las llamadas a herramientas pasan por confinamiento de archivos, rutas protegidas, aprobaciones, sandbox bash del SO y detección de bucles.',
      writingAria: 'Flujo de contribución de documentación',
      writingSteps: {
        edit: {
          title: 'Edita la fuente única en `docs/*.md`',
          text: 'Cada página de este sitio se compila directamente desde `docs/` al construir. Añade o actualiza Markdown allí y registra las nuevas páginas en `site/src/lib/docs-manifest.ts`.',
        },
        preview: {
          title: 'Previsualiza en local',
          text: 'Ejecuta `cd site && npm run dev` para comprobar tipografía, avisos, tablas, resaltado de código y temas claro/oscuro.',
        },
        verify: {
          title: 'Verifica enlaces relativos y compilación estática',
          text: 'CI ejecuta `internal/doccheck` sobre los enlaces y anclas de los docs y de este sitio, cobertura de CLI/config, además de lint, typecheck y compilación estática de Next.js.',
        },
      },
      writingCodeLabel: 'verificar docs y sitio',
      writingCalloutTitle: 'Flujo de i18n del sitio y los docs',
      writingCalloutBody:
        'La interfaz y navegación del sitio soportan `EN_US`, `PT_BR` y `ES_ES` (consulta `site/I18N.md`). Mantén los textos técnicos extensos en archivos Markdown de `docs/` en lugar de componentes TSX, usa solo enlaces `.md` relativos y conserva una sola intención por página.',
      harnessFlowAria: 'Flujo del harness',
      harnessFlow: {
        configure: '1. Configurar proveedor',
        chat: '2. TUI de chat',
        totems: '3. Ejecutar totems',
        mcp: '4. Conectar por MCP',
        whyGo: 'Por qué los totems son Go',
      },
    },
  },
} as const;
