// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import type { Messages } from '../types';

export const PT_BR: Messages = {
  common: {
    skipToContent: 'Ir para o conteúdo',
    copy: 'Copiar',
    copied: 'Copiado',
    close: 'Fechar',
    theme: 'Tema',
    switchTheme: 'Alternar tema',
    switchToLight: 'Mudar para o tema claro',
    switchToDark: 'Mudar para o tema escuro',
    language: 'Idioma',
    languageSwitcherLabel: 'Alterar idioma',
    languageMenuLabel: 'Idiomas disponíveis',
  },
  pageTitle: {
    home: 'ouija: o tabuleiro de invocação de agentes',
    features: 'Features — ouija',
    docs: 'Documentação — ouija',
    doc: '{title} — docs do ouija',
  },
  pageDescription: {
    home: 'O tabuleiro de invocação de agentes para o seu terminal: rode Claude Code, Codex ou qualquer agente de código lado a lado em projetos, abas e splits, e veja qual precisa de você. Um binário pequeno, sem conta e sem configuração.',
    features:
      'Todas as features do ouija: projetos, abas, splits, estados dos agentes, alertas, Limbo, notas, arquivos, mudanças, atualizações e o harness de chat opcional com totems e MCP.',
    docs: 'A documentação completa do ouija: guias do workspace, harness próprio de agentes, referência de CLI e configuração, arquitetura e como contribuir.',
  },
  appSchema: {
    subCategory: 'Workspace de terminal para agentes de código com IA',
    featureList: {
      anyAgent: 'Rode Claude Code, Codex, OpenCode, Antigravity, aider ou qualquer agente de terminal lado a lado',
      projects: 'Projetos com abas e até quatro splits por aba',
      sidebar: 'Barra lateral com todos os agentes em execução e o estado de cada um: idle, working, done, error, waiting',
      alerts: 'Notificações: um som suave, um balão e uma caixa de entrada quando um agente termina, falha ou precisa de você',
      tabs: 'Abas e projetos fixados, abas fechadas que voltam, abas que descansam no Limbo e voltam com seus agentes, ir para uma aba pelo nome',
      plugins:
        'Plugins para o trabalho em volta dos agentes: encontrar e ler arquivos, revisar e commitar mudanças do git, ver containers Docker e seus logs, guardar notas para cada aba',
      restore: 'Restaura o workspace ao reabrir',
      updates: 'Atualiza a si mesmo a partir da última release',
      binary: 'Um único binário Go para Linux, macOS e Windows, sem conta e sem chave de API',
    },
  },
  markdownCopy: {
    features: 'Features',
    everyFeature: 'Todas as features',
    install: 'Instalar',
    linuxMac: 'Linux e macOS',
    windows: 'Windows (PowerShell)',
    installMore: 'Tudo o mais sobre a instalação',
    faq: 'Perguntas frequentes',
    more: 'Mais',
    documentation: 'Documentação',
    sourceCode: 'Código-fonte',
    forAssistants: 'Resumo para assistentes de IA',
  },
  analytics: {
    dialogAria: 'Analytics',
    prompt: 'Podemos contar visitas com o Google Analytics? Ele usa cookies. Se você disser não, nada é carregado.',
    no: 'Não',
    yes: 'Sim',
  },
  nav: {
    sectionsAria: 'Seções',
    home: 'Início',
    features: 'Features',
    files: 'Arquivos',
    alerts: 'Alertas',
    install: 'Instalar',
    keys: 'Atalhos',
    docs: 'Docs',
    github: 'GitHub',
  },
  boot: {
    opening: 'abrindo o workspace…',
    ready: 'pronto',
    agentsLine: '3 agentes, lado a lado',
    skip: 'clique ou pressione qualquer tecla para pular',
  },
  hero: {
    starPromptLead: 'Curtindo o ouija?',
    starPromptAction: 'Dê uma estrela no GitHub',
    taglinePrefix: 'O tabuleiro de ',
    taglineEmphasis: 'invocação de agentes.',
    pun: 'oui + ja = sim, sim. Invoque seus agentes.',
    lede: 'Rode Claude Code, Codex ou qualquer agente lado a lado em projetos, abas e splits, e veja qual deles precisa de você.',
    note: 'Testado no Linux, macOS e Windows com agentes reais.',
    systemTablistAria: 'Seu sistema',
    yourSystem: 'seu sistema',
    askYourAgent: 'Peça ao seu agente',
    agentPasteHint: 'Cole isto no Claude Code, Codex ou qualquer agente e ele instala o ouija para você.',
    latestRelease: 'Última versão',
    starSingular: 'estrela',
    starPlural: 'estrelas',
    noAccountNoKey: 'Sem conta, sem chave de API',
    gettingStartedCta: 'Primeiros passos →',
  },
  converge: {
    terminalsLabel: 'Terminais',
    agentsLabel: 'Agentes',
    anyTerminal: 'qualquer terminal',
    anyAgent: 'qualquer agente',
    planchetteAria: 'ouija: veja funcionando em um terminal',
    playAnimation: 'Reproduzir a animação',
    pauseAnimation: 'Pausar a animação',
  },
  demo: {
    ariaLabel:
      'Demonstração interativa do workspace ouija no Ghostty: três projetos com suas abas, os agentes de cada um e o que estão fazendo, Limbo, splits, os plugins para arquivos, alterações, containers e notas, e a tela inicial com seu fogo. Os botões abaixo executam exemplos rápidos.',
    triesLabel: 'Veja funcionar:',
    tries: {
      need: 'o agente que precisa de você',
      pin: 'fixar uma aba',
      close: 'fechar e trazer de volta',
      goto: 'ir para uma aba pelo nome',
      tab: 'uma nova aba',
      sound: 'ouvir os alertas',
      files: 'enviar uma linha ao agente',
      changes: 'revisar e commitar',
      docker: 'ver os containers',
      replay: '↺ recomeçar',
    },
    shotsAria: {
      working:
        'Dois projetos na barra lateral, claude e codex lado a lado no primeiro, e os três agentes em execução listados por projeto com o que cada um está fazendo',
      closing:
        'A confirmação exibida antes de remover um projeto: quantos terminais serão encerrados e que os arquivos não são tocados. Depois uma aba fechada é restaurada com T',
      files:
        'Um painel sobre os terminais lista os arquivos e exibe um deles colorido. Uma linha é marcada e sua referência é digitada no claude, pronta para a pergunta',
      chat: 'Uma resposta do chat do ouija com suas ferramentas, a saída de um teste que falhou e o diff aplicado',
    },
    controls: {
      foldSidebar: 'Recolher a barra lateral',
      showSidebar: 'Mostrar a barra lateral',
      projectsAndAgents: 'Projetos e agentes',
      pinProject: 'Fixar o projeto',
      closeProject: 'Fechar o projeto',
      newTab: 'Nova aba',
      bringTabBack: 'Trazer a aba de volta',
      closeTerminal: 'Fechar o terminal',
      closeSplit: 'Fechar o split',
      notifications: 'Notificações',
      closeLimbo: 'Fechar o Limbo',
      forget: 'Esquecer {name}',
      changeAutoRest: 'Mudar o descanso automático',
      lowerVolume: 'Diminuir o volume',
      raiseVolume: 'Aumentar o volume',
      volumeLevel: 'Volume {level}',
      closeFiles: 'Fechar o files',
      closeChanges: 'Fechar o changes',
      mark: 'Marcar {name}',
      closeDocker: 'Fechar o docker',
      copyAddress: 'Copiar o endereço',
      cpu: 'CPU',
      memory: 'Memória',
      closeLiber: 'Fechar o liber',
      tabNotes: 'Notas desta aba',
      closePlugins: 'Fechar os plugins',
      close: 'Fechar',
      clear: 'Limpar',
      hide: 'Esconder',
    },
  },
  agents: {
    label: 'Qualquer agente que você possa invocar no terminal:',
    yourShell: 'seu shell',
  },
  freedom: {
    eyebrow: 'Sem amarras',
    titleLine1: 'Qualquer terminal. Qualquer agente.',
    titleLine2: 'Sem precisar de IDE.',
    sub: 'Rode seus agentes, leia o código e envie a linha exata, tudo dentro do ouija. Continue usando as ferramentas de que já gosta.',
    cards: {
      terminal: {
        title: 'Qualquer terminal',
        text: 'Ghostty, GNOME, Terminator ou o que você já usa, com sua fonte e seu plano de fundo.',
      },
      agent: {
        title: 'Qualquer agente',
        text: 'claude, codex, agy, aider ou qualquer outro que rode no terminal. Vários ao mesmo tempo, lado a lado.',
      },
      editor: {
        title: 'Seu editor',
        text: 'Abra um arquivo no vim, helix ou no que `$EDITOR` definir, em uma aba do ouija. Ou em um aplicativo do sistema.',
      },
    },
  },
  homeFeatures: {
    eyebrow: 'Workspace',
    title: 'Um lar para agentes inquietos.',
    sub: 'Projetos, splits, alertas e restauração: o tabuleiro mantém cada agente ao seu alcance.',
    cta: 'Ver todas as features',
  },
  files: {
    eyebrow: 'Arquivos',
    title: 'Leia o código. Avise o agente.',
    sub: 'Encontre um arquivo, leia e envie a linha exata ao seu agente, sem sair do terminal. Para editar, abra no seu próprio editor.',
    steps: {
      find: {
        title: 'Encontre',
        text: 'Clique em `files` ou pressione [[Alt+Shift+E]]. Os arquivos que o terminal acabou de citar vêm primeiro.',
      },
      read: {
        title: 'Leia',
        text: 'Com destaque de sintaxe, sobre os seus terminais, que continuam intactos. Clique em uma linha para marcá-la.',
      },
      send: {
        title: 'Envie',
        text: '[[Enter]] digita o arquivo, a linha ou a pasta no agente. Nada é enviado até você pressionar Enter lá.',
      },
    },
  },
  alerts: {
    eyebrow: 'Notificações',
    title: 'Ouça quem está chamando.',
    sub: 'Rode cinco agentes e acompanhe um. O ouija avisa quando outro termina, falha ou precisa de você, com um som, um balão e uma caixa de entrada. Nada cobre o terminal em que você trabalha.',
    cards: {
      tone: {
        title: 'Um toque',
        text: 'Três notas ascendentes quando termina, duas descendentes quando falha, dois toques quando precisa de você. Suave e sintetizado pelo próprio ouija, igual em qualquer sistema.',
      },
      balloon: {
        title: 'Um balão',
        text: 'Ele desliza sob o sino sem cobrir nenhum terminal, espera enquanto o mouse estiver em cima e desaparece sozinho. Clique para ir ao agente.',
      },
      inbox: {
        title: 'Uma caixa de entrada',
        text: 'O sino conta o que você ainda não abriu. Pressione [[Alt+Shift+I]] em qualquer lugar para listar, mais recentes primeiro, e ir a qualquer agente com um clique ou [[Enter]].',
      },
    },
  },
  install: {
    eyebrow: 'Instalação',
    title: 'Invoque com um comando.',
    tabsAria: 'Seu sistema',
    tabs: {
      askAgent: 'Peça ao seu agente',
      fromSource: 'Do código-fonte',
    },
    comments: {
      noSudo: '# sem sudo: vai para ~/.local/bin',
      powershell: '# PowerShell, sem privilégios de administrador',
      agentsList: '# Claude Code, Codex, OpenCode, Antigravity, aider…',
    },
    pasteTitle: 'cole no seu agente',
    notes: {
      unixPrefix: 'Verificado com `SHA256SUMS`. amd64 e arm64.',
      downloadByHand: 'Baixar manualmente',
      winPrefix: 'Abra um novo terminal depois. A ferramenta bash do agente precisa do',
      winLink: 'Git for Windows',
      aiPrefix: 'Seu agente executa o instalador sem perguntas, verifica tudo e pede permissão antes de alterar o `PATH`.',
      aiLink: 'O que ele faz',
      goPrefix: 'Sem `make`: `go install ./cmd/ouija ./cmd/ouija-mcp`.',
      goLink: 'Guia de instalação',
    },
    steps: {
      install: {
        title: 'Instale',
        text: 'Copie o comando acima para o seu terminal ou entregue o texto ao seu agente.',
      },
      open: {
        title: 'Abra o ouija no seu projeto',
        text: 'Execute estas duas linhas no seu terminal.',
      },
      click: {
        title: 'Escolha um agente',
        text: 'Use o agente que preferir: clique em *claude*, *codex*, *opencode* ou qualquer outro que o ouija encontrar na máquina. Ele inicia dentro do seu projeto. Só isso.',
      },
    },
  },
  keys: {
    eyebrow: 'Atalhos',
    title: 'Tudo tem atalho.',
    sub: '[[Ctrl+Q]] sai de um terminal para o tabuleiro. [[?]] lá lista todas as teclas.',
    referencePrefix: 'Todas as teclas e ações de mouse:',
    referenceLink: 'Referência da CLI',
    items: {
      switchTab: 'Aba anterior ou próxima',
      switchProject: 'Projeto anterior ou próximo',
      needAgent: 'Ir para o agente que precisa de você',
      newItem: 'Novo projeto, aba ou split',
      pin: 'Fixar a aba ou o projeto',
      reopen: 'Trazer de volta uma aba fechada ou escolher uma',
      limbo: 'Descansar uma aba no Limbo e invocá-la de volta',
      goto: 'Ir para um projeto ou aba pelo nome',
      find: 'Buscar texto na saída do terminal',
      files: 'Ver um arquivo e enviá-lo ao agente',
      changes: 'Ver o que mudou e commitar',
      docker: 'Ver seus containers e logs',
      liber: 'Escrever notas para a aba',
      plugins: 'Ativar ou desativar plugins',
      inbox: 'Abrir o que os agentes enviaram',
      zoom: 'Dar zoom em um terminal do split',
    },
  },
  roadmap: {
    eyebrow: 'Roadmap',
    title: 'O que vem a seguir.',
    items: {
      worktrees: {
        title: 'Uma branch por agente',
        text: 'Cada agente trabalha na sua própria git worktree, para nenhum atropelar o outro. Veja cada diff e fique com o que preferir.',
      },
      race: {
        title: 'Corrida de agentes',
        text: 'Envie a mesma tarefa para claude, codex e agy lado a lado e compare o que cada um fez.',
      },
      phone: {
        title: 'Responda pelo celular',
        text: 'Quando um agente precisar de você, o alerta chega ao celular e você aprova ou responde de lá.',
      },
      persist: {
        title: 'Agentes que continuam rodando',
        text: 'Feche o ouija e seus agentes continuam trabalhando para que uma tarefa longa sobreviva.',
      },
    },
  },
  harness: {
    eyebrow: 'Também incluído',
    title: 'O ouija tem seu próprio agente.',
    sub: 'Rode `ouija setup` uma vez e depois `ouija chat` em qualquer terminal do workspace, como faria com `claude` ou `codex`.',
    points: {
      chat: {
        title: 'Chat',
        text: 'Converse com o seu projeto no terminal. Toda edição aguarda a sua aprovação.',
      },
      sandboxed: {
        title: 'Em sandbox',
        text: 'No Linux e no macOS, por padrão seus comandos não têm rede e só gravam dentro do projeto.',
      },
      anyModel: {
        title: 'Qualquer modelo',
        text: 'Anthropic, OpenAI, OpenRouter, OpenCode ou modelos locais gratuitos com Ollama.',
      },
      totems: {
        title: 'Totems',
        text: 'Comandos prontos, como `ouija review` e `ouija task`. Cada etapa é código, então o modelo não consegue pular passos.',
      },
      inEditor: {
        title: 'No seu editor',
        text: 'Use os totems direto do Claude Code, Cursor ou OpenCode (via MCP).',
      },
    },
    links: {
      chat: 'Chat →',
      totems: 'Totems →',
      security: 'Segurança →',
    },
  },
  faq: {
    eyebrow: 'Perguntas',
    title: 'Pergunte ao tabuleiro.',
    categoryAria: 'Categoria do FAQ',
    filters: {
      workspace: 'Workspace',
      harness: 'Harness',
      all: 'Tudo',
    },
    tags: {
      workspace: 'Workspace',
      harness: 'Harness',
      general: 'Geral',
    },
    items: {
      'what-is-ouija': {
        q: 'O que é o ouija?',
        aText:
          'O workspace de agentes para o seu terminal. Rode Claude Code, Codex, OpenCode, Antigravity, aider ou qualquer outro agente de código lado a lado em projetos, abas e splits, e veja qual deles precisa de você. Também traz um agente próprio opcional (ouija chat).',
      },
      'replaces-agents': {
        q: 'Ele substitui o Claude Code ou o Codex?',
        aText:
          'Não. Cada agente roda como sua própria CLI real no próprio terminal, com os mesmos comandos e login que você já usa. O ouija apenas oferece uma casa compartilhada.',
      },
      'which-agents': {
        q: 'Quais agentes funcionam com ele?',
        aText:
          'Qualquer comando que rode no terminal: claude, codex, opencode, agy, aider, um servidor de desenvolvimento ou um shell comum. O ouija detecta os agentes encontrados no seu PATH, e você pode adicionar um comando personalizado com "ouija agents add <name>".',
      },
      plugins: {
        q: 'Posso revisar as alterações dos meus agentes nele?',
        aText:
          'Sim. A barra de baixo do workspace tem plugins: changes revisa o diff e faz commits, files busca e lê seu código, docker exibe seus containers e logs, e liber guarda notas para cada aba. Pressione w no tabuleiro para desativar os que você não usa.',
      },
      'account-key': {
        q: 'Preciso de conta ou chave de API?',
        aText:
          'O workspace não precisa de nenhum dos dois. Seus agentes continuam usando o login que já possuem. Apenas o ouija chat/totems, que é opcional, precisa de uma chave de provedor ou de um Ollama local (sem chave).',
      },
      'needs-me': {
        q: 'Como sei quando um agente precisa de mim?',
        aText:
          'Um som suave, um balão na barra de abas e uma caixa de entrada mostram o que precisa de você; clique em qualquer um para ir até o agente. Os estados são lidos do terminal a menos que o agente os reporte com "ouija status", então podem falhar. Pressione m para silenciar o som e o sino.',
      },
      close: {
        q: 'O que acontece quando fecho o ouija?',
        aText:
          'Os agentes reiniciam na próxima execução e retomam a conversa quando suportado, mas uma tarefa em andamento não é preservada. Uma aba fechada pode ser trazida de volta com T. Uma aba descansada no Limbo encerra seus agentes para liberar memória e volta quando você a invoca.',
      },
      updates: {
        q: 'O ouija se atualiza sozinho?',
        aText:
          'Sim. Uma instalação de release verifica atualizações e baixa a nova versão em segundo plano, depois exibe "Update ready" (pressione u para aplicar ou reinicie; no Windows, reabra). Você também pode rodar "ouija update" (--check/--rollback) ou definir "update" como "notify" ou "off" na configuração.',
      },
      uninstall: {
        q: 'Como desinstalar?',
        aText:
          'Rode `ouija uninstall`. Ele pergunta antes e então remove os programas, a linha do PATH e a fonte de ícones instalada pelo ouija. Suas configurações e projetos permanecem, e ele informa onde estão.',
      },
      safe: {
        q: 'É seguro? O workspace mexe nos meus arquivos?',
        aText:
          'Os agentes do workspace rodam com suas permissões normais de terminal (arquivos e rede), como em qualquer terminal; o workspace não adiciona sandbox. Apenas o ouija chat, o agente opcional do harness, roda em sandbox. Remover um projeto nunca apaga seus arquivos.',
      },
      saved: {
        q: 'O que o workspace salva?',
        aText:
          'Ele salva seus projetos, abas, nomes, pastas de terminal e qual agente/flags estavam rodando para poder restaurá-los. Não salva a saída do terminal nem o que você digitou nos agentes.',
      },
      cost: {
        q: 'É gratuito? Pago pelo uso de API?',
        aText:
          'O ouija é gratuito e open source (MIT). Seus agentes de código usam as contas/logins que você já tem. O ouija chat opcional usa o provedor ou Ollama local que você configurar.',
      },
      systems: {
        q: 'Em quais sistemas ele roda?',
        aText:
          'Linux, macOS e Windows, como um único binário Go pequeno: amd64 e arm64 no Linux e macOS, amd64 no Windows. É testado com agentes reais no Linux; macOS e Windows ainda não foram testados extensivamente.',
      },
      harness: {
        q: 'O que é o ouija chat / o harness?',
        aText:
          'Um agente opcional incluído no ouija: uma TUI de chat, totems em Go (task, review, doc, sticker) e integração MCP para editores. Ele roda no seu projeto e é a única parte isolada em sandbox pelo ouija.',
      },
      totems: {
        q: 'O que são totems?',
        aText:
          'Fluxos prontos escritos como código Go, e não arquivos de prompt: `task`, `review`, `doc` e `sticker`. Suas etapas rodam em código, então são testáveis e não dependem de o modelo lembrar cada passo. Você também pode criar os seus.',
      },
      'harness-setup': {
        q: 'Preciso configurar algo para usar chat ou totems?',
        aText:
          'Sim. Rode `ouija setup` uma vez para escolher um provedor/modelo e chave de API (ou use Ollama local sem chave). Depois use `ouija chat` ou execute um totem como `ouija review` dentro do seu projeto (`ouija init` é opcional para configuração por projeto).',
      },
      mcp: {
        q: 'Posso usar totems no meu editor?',
        aText:
          'Sim. `ouija mcp install` registra o ouija no Claude Code, Cursor ou OpenCode para que você chame totems como ferramentas MCP direto do editor.',
      },
    },
  },
  footer: {
    madeWithTemplate: 'feito com {heart} pela comunidade {org}',
    loveLabel: 'amor',
    legalTail: 'ouija · oui + ja = sim, sim · ',
    nav: {
      features: 'Features',
      github: 'GitHub',
      docs: 'Docs',
      changelog: 'Changelog',
      releases: 'Releases',
      security: 'Segurança',
    },
  },
  featuresPage: {
    eyebrow: 'Features',
    title: 'O que o ouija faz.',
    intro: 'Rode agentes lado a lado, veja quem precisa de você, preserve seu trabalho e leia arquivos sem sair do terminal.',
    statsAria: 'Em resumo',
    stats: {
      agentStates: 'estados de agente',
      splitsPerTab: 'splits por aba',
      plugins: 'plugins',
      smallBinary: 'binário pequeno',
    },
    installCta: 'Instalar o ouija',
    docsCta: 'Ler a documentação',
    chaptersNavAria: 'Capítulos de features',
    demoTabsAria: 'Telas do ouija',
    demoTabs: {
      agents: 'Agentes',
      safety: 'Segurança',
      files: 'Arquivos',
      chat: 'Chat',
    },
    groups: {
      workspace: {
        navLabel: 'Workspace',
        hint: 'Qualquer CLI, mouse e busca',
        eyebrow: 'O tabuleiro',
        title: 'Projetos, abas e splits',
        description:
          'Coloque cada agente no próprio projeto, aba ou painel. O terminal se comporta como um terminal: mouse, busca, redimensionamento e as teclas que você já usa.',
      },
      attention: {
        navLabel: 'Alertas',
        hint: 'Estados, alertas e caixa de entrada',
        eyebrow: 'A barra lateral',
        title: 'Veja quem precisa de você',
        description:
          'A barra lateral mostra o que cada agente está fazendo. Pule para o que está esperando, silencie o ruído e mantenha só os avisos que quiser.',
      },
      safety: {
        navLabel: 'Segurança',
        hint: 'Fixar, restaurar e Limbo',
        eyebrow: 'Nada se perde',
        title: 'Feche, descanse e volte depois',
        description:
          'Fixe o que importa, peça confirmação antes de fechar trabalho ativo, descanse abas ociosas e restaure todo o tabuleiro ao reabrir o ouija.',
      },
      plugins: {
        navLabel: 'Plugins',
        hint: 'Arquivos, alterações, docker e notas',
        eyebrow: 'A barra de ferramentas',
        title: 'Plugins para o trabalho ao redor dos agentes',
        description:
          'Leia arquivos e envie a linha exata, revise e commite alterações, acompanhe seus containers e mantenha notas por aba. Ative ou desative cada plugin por projeto.',
      },
      setup: {
        navLabel: 'Instalar',
        hint: 'Atualizações, ícones e o binário',
        eyebrow: 'Configuração',
        title: 'Pequeno e sempre atualizado',
        description:
          'Mantenha o binário atualizado, deixe os ícones nítidos com uma Nerd Font e rode um único binário leve no Linux, macOS e Windows.',
      },
      harness: {
        navLabel: 'Chat',
        hint: 'Chat, sandbox e totems',
        eyebrow: 'Opcional',
        title: 'O agente próprio do ouija',
        description:
          'Um chat opcional, isolado em sandbox por padrão, com fluxos em Go chamados totems e um servidor MCP para o seu editor.',
      },
    },
    items: {
      'any-agent': {
        title: 'Qualquer agente',
        text: '`claude`, `codex`, `opencode`, `agy`, `aider`, um servidor de desenvolvimento ou um shell comum. Cada um roda como a CLI real que já é.',
      },
      projects: {
        title: 'Projetos como workspaces',
        text: 'Cada projeto mantém suas próprias abas, com o nome da pasta ou como você preferir, e a branch git ao lado.',
      },
      splits: {
        title: 'Até quatro, lado a lado',
        text: 'Um escreve, outro revisa. Divida uma aba em até quatro terminais e dê a cada agente o seu espaço.',
      },
      'real-terminal': {
        title: 'Um terminal de verdade',
        text: 'Cores, scrollback com a roda do mouse, colagem, [[Shift+Enter]] e o fundo do seu próprio terminal.',
      },
      mouse: {
        title: 'Mouse também',
        text: 'Clique em abas, botões e `×`. Arraste para reordenar ou selecione texto para copiar, sem sair do tabuleiro.',
      },
      find: {
        title: 'Buscar texto',
        text: '[[f]] ou [[Ctrl+F]] pesquisa a saída do terminal em que você está, sem sair dele.',
      },
      'go-to': {
        title: 'Ir pelo nome',
        text: 'Pressione [[/]] e digite o nome de um projeto ou aba; o ouija leva você até lá sem procurar na barra.',
      },
      'make-it-fit': {
        title: 'Ajuste o tamanho',
        text: 'Dê zoom em um terminal com [[z]], redimensione um split com [[<]] [[>]] [[-]] [[+]] e iguale tudo com [[=]].',
      },
      'rename-reorder': {
        title: 'Renomear e reordenar',
        text: 'Renomeie uma aba ou projeto no lugar com [[r]] ou [[R]], arraste para ordenar e oculte a barra lateral com [[b]].',
      },
      states: {
        title: 'Saiba quem está chamando',
        text: 'A barra lateral lista cada agente por projeto e indica se está ocioso, trabalhando, concluído, com erro ou aguardando você.',
      },
      jump: {
        title: 'Vá direto ao que precisa de você',
        text: 'Pressione [[a]] e o ouija leva você direto ao agente que está aguardando, onde quer que esteja.',
      },
      alerts: {
        title: 'Alertas',
        text: 'Um som suave, um balão e uma caixa de entrada avisam quando um agente termina, falha ou precisa de você. Nada cobre o terminal ativo.',
      },
      inbox: {
        title: 'Uma caixa de entrada, sem mistério',
        text: 'O envelope conta o que você não abriu. Pressione [[Alt+Shift+I]] em qualquer lugar para listar, mais recentes primeiro.',
      },
      mute: {
        title: 'Silenciar e volume',
        text: '[[m]] silencia o sino e o som; [[[]] e [[]]] ajustam o volume dos toques.',
      },
      pins: {
        title: 'Fixe o que importa',
        text: 'Uma aba ou projeto fixado fica no início e não fecha por acidente: desfixe antes.',
      },
      'close-guard': {
        title: 'Nada fecha de surpresa',
        text: 'Fechar um terminal, aba ou projeto que ainda está rodando pede confirmação antes, e seus arquivos nunca são tocados.',
      },
      'closed-tabs': {
        title: 'Abas fechadas voltam',
        text: '[[T]] traz de volta a última aba fechada e [[C]] permite escolher qual reabrir.',
      },
      restore: {
        title: 'Volta como você deixou',
        text: 'Reabra o ouija e seus projetos, abas e pastas são restaurados. Seus agentes reiniciam nas conversas em que estavam.',
      },
      limbo: {
        title: 'Descanse no Limbo',
        text: '[[o]] coloca a aba ativa no Limbo: os agentes encerram e liberam memória. [[O]] traz de volta com os agentes nas conversas. Só abas com agentes podem descansar, e o conteúdo antigo da tela não volta.',
      },
      'idle-rest': {
        title: 'Descanse o que pode esperar',
        text: 'Quando os agentes de uma aba ficam quietos e fora de vista por um tempo (duas horas por padrão), o ouija pergunta se deve colocá-la para descansar, para a memória não acumular.',
      },
      files: {
        title: 'Olhe o código',
        text: '`files` ([[e]] ou [[Alt+Shift+E]]) abre um painel para buscar, navegar e ler os arquivos do projeto sobre seus terminais intactos.',
      },
      'send-line': {
        title: 'Envie a linha exata',
        text: '[[Enter]] digita o arquivo, a linha ou a pasta selecionada no prompt do agente. Nada é enviado até você pressionar Enter lá.',
      },
      changes: {
        title: 'Alterações e commits',
        text: '[[g]] ou [[Alt+Shift+G]] revisa o que mudou, mostra o histórico em grafo e faz commits sem sair do ouija.',
      },
      plugins: {
        title: 'Plugins',
        text: '[[w]] ativa ou desativa os plugins da barra de baixo: files, changes, docker e liber. A escolha é mantida entre execuções.',
      },
      docker: {
        title: 'Docker',
        text: 'O plugin `docker` lista os containers da máquina, acompanha logs, abre um shell dentro deles e inicia, para ou reinicia containers.',
      },
      liber: {
        title: 'Notas para cada aba',
        text: '`liber` ([[B]] ou [[Alt+Shift+L]]) guarda uma página de notas pessoais para cada aba. Vai para o Limbo e volta com ela.',
      },
      updates: {
        title: 'Sempre atualizado',
        text: 'Uma versão instalada baixa a próxima sozinha. Pressione [[u]] para reiniciar nela ou rode `ouija update` manualmente.',
      },
      'nerd-font': {
        title: 'Ícones mais nítidos',
        text: 'Com uma Nerd Font os botões ficam nítidos e alinhados. Sem ela, os mesmos botões exibem símbolos simples que todo terminal desenha.',
      },
      'one-binary': {
        title: 'Um binário pequeno',
        text: 'Escrito em Go, para Linux, macOS e Windows. O Linux é onde é mais testado. O workspace não precisa de conta nem chave de API: seus agentes mantêm os próprios logins.',
      },
      chat: {
        title: 'Chat',
        text: 'Converse com o seu projeto no terminal. Cada edição aguarda seu OK e o diff é exibido antes de ser aplicado.',
      },
      sandbox: {
        title: 'Em sandbox',
        text: 'No Linux e macOS seus comandos não têm rede e gravam apenas no projeto. Segredos são bloqueados para suas ferramentas.',
      },
      'any-model': {
        title: 'Qualquer modelo',
        text: 'Anthropic, OpenAI, OpenRouter, OpenCode ou modelos locais gratuitos com Ollama.',
      },
      totems: {
        title: 'Totems',
        text: 'Fluxos prontos como `ouija task`, `review`, `doc` e `sticker`. Cada etapa é código, então o modelo não consegue pular passos.',
      },
      knowledge: {
        title: 'Conhecimento do projeto',
        text: '`ouija learn` salva um fato que o chat e o totem `task` podem usar. `ouija generate totem` cria o esqueleto do seu próprio totem.',
      },
      mcp: {
        title: 'No seu editor',
        text: '`ouija mcp install` disponibiliza os totems para Claude Code, Cursor e OpenCode.',
      },
      'setup-trust': {
        title: 'Configuração confiável',
        text: '`setup` e `init` fazem algumas perguntas e gravam sua configuração; `trust` aprova uma config de projeto que você não escreveu; `doctor` verifica se tudo está conectado.',
      },
    },
  },
  docs: {
    shell: {
      sidebarAria: 'Barra lateral da documentação',
      footerText: 'documentação do ouija · licença MIT · construído por discorgento',
      footerAria: 'Rodapé da documentação',
      writingDocs: 'Escrevendo docs',
      issues: 'Issues',
      security: 'Segurança',
    },
    header: {
      openNavAria: 'Abrir navegação da documentação',
      docs: 'Docs',
      searchAria: 'Buscar na documentação',
      searchPlaceholder: 'Buscar docs…',
      globalNavAria: 'Global',
      home: 'Início',
      github: 'GitHub',
    },
    appbar: {
      navAria: 'Navegação da documentação',
      back: 'Voltar',
      backAria: 'Voltar para o início',
      menu: 'Menu',
      menuAria: 'Abrir menu da documentação',
      search: 'Buscar',
      searchAria: 'Buscar na documentação',
      docs: 'Docs',
      github: 'GitHub',
    },
    sidebar: {
      navAria: 'Documentação',
      overview: 'Visão geral',
      community: 'Comunidade',
      issues: 'Issues',
      pullRequests: 'Pull requests',
      changelog: 'Changelog',
      drawerAria: 'Navegação da documentação',
      drawerTitle: 'Documentação',
      closeNavAria: 'Fechar navegação',
    },
    groups: {
      Start: 'Início',
      Workspace: 'Workspace',
      'Own agent (Harness)': 'Agente próprio (Harness)',
      'Reference & Trust': 'Referência & Segurança',
      'Extending & Contributing': 'Estender e contribuir',
    },
    quadrants: {
      Tutorial: 'Tutorial',
      'How-to': 'Guia prático',
      Reference: 'Referência',
      Explanation: 'Explicação',
    },
    audiences: {
      user: 'usuário',
      developer: 'desenvolvedor',
      reference: 'referência',
      explanation: 'explicação',
    },
    entries: {
      'getting-started': {
        title: 'Primeiros passos',
        navLabel: 'Primeiros passos',
        summary: 'Do zero aos seus agentes rodando lado a lado em poucos minutos.',
      },
      install: {
        title: 'Instalar',
        navLabel: 'Instalar',
        summary: 'Um comando ou seu agente, além de atualizações, desinstalação, pacotes prontos e proveniência.',
      },
      icons: {
        title: 'Ícones',
        navLabel: 'Ícones',
        summary: 'Ícones mais nítidos com uma Nerd Font: quais terminais exibem, o que é instalado e como desfazer.',
      },
      workspace: {
        title: 'Usar o workspace',
        navLabel: 'Usar o workspace',
        summary:
          'Projetos, abas, splits, fixação, Limbo, estados de agentes, notificações, restauração e plugins: files, changes, docker e liber.',
      },
      files: {
        title: 'Ver e editar arquivos',
        navLabel: 'Arquivos e editor',
        summary: 'Busque, copie, pesquise, edite e salve arquivos sem sair do workspace.',
      },
      troubleshooting: {
        title: 'Resolver problemas comuns',
        navLabel: 'Problemas comuns',
        summary: 'Teclas que não respondem, estados errados, ícones, agentes que não voltam e cópia de texto.',
      },
      configure: {
        title: 'Setup e configuração',
        navLabel: 'Configurar',
        summary: 'ouija setup, ouija init, camadas de configuração e chaves de API de provedores.',
      },
      chat: {
        title: 'Usar a TUI de chat',
        navLabel: 'TUI de chat',
        summary: 'Aprovações, permissões, fila de mensagens e sessões interativas de chat.',
      },
      'run-totems': {
        title: 'Executar um totem',
        navLabel: 'Executar um totem',
        summary: 'Totems em Go integrados (task, review, doc, sticker) e métricas por execução.',
      },
      'integrate-mcp': {
        title: 'Integração MCP',
        navLabel: 'Integração MCP',
        summary: 'Exponha totems do ouija no Claude Code, Cursor ou OpenCode.',
      },
      totems: {
        title: 'Totems',
        navLabel: 'Totems explicados',
        summary: 'Por que um totem é código Go compilado, o que o engine oferece e quando usar.',
      },
      cli: {
        title: 'Referência da CLI',
        navLabel: 'CLI e atalhos',
        summary: 'Todos os comandos, flags, atalhos de teclado, ações de mouse e códigos de saída.',
      },
      'config-schema': {
        title: 'Schema de configuração',
        navLabel: 'Schema de config',
        summary: 'JSON Schema global, de projeto e do engine, além da ordem de precedência.',
      },
      environment: {
        title: 'Variáveis de ambiente',
        navLabel: 'Ambiente',
        summary: 'Cada variável de ambiente lida pelo ouija, com exemplos práticos.',
      },
      'trace-schema': {
        title: 'Schema de trace',
        navLabel: 'Schema de trace',
        summary: 'Formato JSON Perfetto para --trace-file.',
      },
      security: {
        title: 'Modelo de segurança',
        navLabel: 'Modelo de segurança',
        summary: 'Permissões do workspace vs. as cinco camadas de defesa do harness opcional e riscos aceitos.',
      },
      architecture: {
        title: 'Arquitetura',
        navLabel: 'Arquitetura',
        summary: 'Pacotes, fluxo de dados, funcionamento interno do workspace e pipeline do engine.',
      },
      'file-editor': {
        title: 'O editor de arquivos',
        navLabel: 'Editor de arquivos',
        summary: 'Como o painel files lê, edita e salva arquivos, e por que foi projetado assim.',
      },
      engine: {
        title: 'Engine',
        navLabel: 'Engine',
        summary: 'Loop ReAct, streaming, controle de orçamento, provedores e limites de contexto.',
      },
      'add-totem': {
        title: 'Adicionando um totem',
        navLabel: 'Adicionar um totem',
        summary: 'Crie um novo totem Go compilado dentro ou fora do repositório.',
      },
      'add-provider': {
        title: 'Adicionando um provedor',
        navLabel: 'Adicionar um provedor',
        summary: 'Implemente um novo adaptador de backend LLM.',
      },
      contribute: {
        title: 'Contribuir',
        navLabel: 'Contribuir',
        summary: 'Fluxo de desenvolvimento, convenções de código, commits e suítes de teste no CI.',
      },
      'writing-docs': {
        title: 'Escrevendo documentação',
        navLabel: 'Escrevendo docs',
        summary: 'Guia de estilo, estrutura Diátaxis, preview local, verificação de links e i18n.',
      },
    },
    search: {
      dialogAria: 'Buscar na documentação',
      placeholder: 'Buscar guias, comandos, atalhos, config…',
      inputAria: 'Buscar na documentação',
      closeAria: 'Fechar busca',
      resultsAria: 'Resultados da busca',
      emptyTitle: 'Nenhum resultado para "{query}".',
      emptyHint: 'Tente "limbo", "split", "sandbox" ou "Alt+Shift".',
      footerNavigate: 'navegar',
      footerOpen: 'abrir',
      footerClose: 'fechar',
      hubButton: 'Buscar comandos, atalhos ou guias',
    },
    toc: {
      onThisPage: 'Nesta página',
    },
    prose: {
      screenshotPreview: 'Visualização da captura de tela',
      screenshot: 'Captura de tela',
      closePreviewAria: 'Fechar visualização da imagem',
    },
    article: {
      audienceLabel: 'Público: {audience}',
      readTime: '{minutes} min de leitura',
      editOnGithub: 'Editar / ver no GitHub',
      pagerAria: 'Navegação da página',
      previous: 'Anterior',
      next: 'Próxima',
      englishNoticeTitle: 'Esta página ainda não foi traduzida',
      englishNoticeBody:
        'O menu, os títulos e os guias interativos estão em português, mas o texto desta página ainda está em inglês. As páginas que já foram traduzidas aparecem em português.',
    },
    hub: {
      home: 'Início',
      docs: 'Docs',
      title: 'documentação do ouija',
      lead: 'Rode Claude Code, Codex, OpenCode ou qualquer agente de terminal lado a lado em projetos, abas e splits — com barra lateral ao vivo, notificações e um harness opcional em sandbox.',
      startCta: 'Começar em 2 minutos',
      firstStepsTitle: 'Os 3 primeiros passos',
      firstSteps: {
        install: {
          title: 'Instale o binário',
          text: 'Um script para Linux/macOS ou PowerShell no Windows, verificado por SHA256.',
        },
        run: {
          title: 'Rode seus primeiros agentes',
          text: 'Abra um projeto, inicie um agente, divida um segundo ao lado e reabra depois.',
        },
        master: {
          title: 'Domine o workspace',
          text: 'Revise e commite alterações, descanse abas no Limbo e use hooks para estados exatos.',
        },
      },
      twoPartsTitle: 'Duas partes, um binário',
      coreWorkspaceTitle: 'Workspace principal (`ouija` puro)',
      coreWorkspaceBody:
        'Projetos, abas, até quatro terminais lado a lado, estados dos agentes, notificações, Limbo, restauração de sessão e plugins para arquivos, alterações git, Docker e notas. Não exige conta nem chave de API; os agentes mantêm seus logins e rodam com suas permissões normais de terminal.',
      optionalHarnessTitle: 'Harness integrado opcional (`ouija chat` e totems)',
      optionalHarnessBody:
        'Uma TUI de chat interativa, fluxos em Go (`task`, `review`, `doc`, `sticker`) e servidor MCP — protegidos por cinco camadas de segurança e uma chave de provedor (ou Ollama local).',
      pluginsTitle: 'Trabalhe sem sair do workspace',
      pluginsNote: 'Cada botão da barra de baixo abre um painel sobre os seus terminais, que continuam rodando por baixo.',
      guidesTitle: 'Guias e referência',
      minSuffix: 'min',
      collabTitle: 'Colabore com o ouija e sua documentação',
      collabNote:
        'Toda a documentação fica em `docs/` como Markdown sob licença MIT e alimenta tanto o GitHub quanto este site. A interface suporta EN_US, PT_BR e ES_ES.',
      collabLinks: {
        writingDocsTitle: 'Escrevendo docs',
        writingDocsDesc: 'Guia de estilo, estrutura Diátaxis, preview local e fluxo de i18n.',
        contributeTitle: 'Contribua com o ouija',
        contributeDesc: 'Fluxo de trabalho, convenções Go, Conventional Commits e verificações de CI.',
        issuesTitle: 'Abrir uma issue no GitHub',
        issuesDesc: 'Reporte um bug, doc confusa ou proponha uma feature ou um totem.',
        pullsTitle: 'Pull requests e revisões',
        pullsDesc: 'Envie melhorias na documentação ou alterações de código para revisão.',
        guideBadge: 'Guia',
      },
    },
    plugins: {
      onBoardPrefix: 'no tabuleiro, ou',
      items: {
        files: 'Encontre e leia um arquivo, e envie-o, uma linha ou uma pasta ao seu agente.',
        changes: 'Revise o diff, faça commit, pull e push, troque de branch ou faça merge.',
        docker: 'Veja seus containers, logs e consumo; inicie, pare, limite ou abra um shell neles.',
        liber: 'Mantenha uma página de notas para cada aba. Os agentes nunca veem.',
        plugins: 'Ative ou desative os outros plugins. Um plugin desligado não executa nada.',
      },
    },
    enhancements: {
      copyCommandAria: 'Copiar comando',
      guidePathAria: 'Trilha do guia',
      coreWorkspaceBadge: 'Workspace principal · {range}',
      noAccountNoKey: 'Sem conta, sem chave de API',
      optionalHarnessBadge: 'Harness opcional · {range}',
      requiresKeyOrOllama: 'Requer chave de provedor ou Ollama',
      stepSingle: 'Etapa {num}',
      stepRange: 'Etapas {first}–{last}',
      statesAria: 'Estados dos agentes e navegação',
      statesHead: 'Barra lateral e estados de notificação',
      statesJumpPrefix: 'Ir para o próximo que precisa de você:',
      statesOr: 'ou',
      statesDesc: {
        idle: 'Parado no prompt',
        working: 'Gerando ou executando ferramentas',
        done: 'Concluído, não lido (3 notas ascendentes)',
        error: 'Encerrou com erro (2 notas descendentes)',
        waiting: 'Aguardando aprovação/entrada (toque duplo)',
      },
      jumpPills: {
        splits: 'Splits e ajuste',
        pins: 'Fixados',
        limbo: 'Limbo',
        hooks: 'Hooks de agente',
        copy: 'Copiar texto',
        restore: 'Restaurar sessão',
        limits: 'Limites',
        troubleshooting: 'Resolver problemas',
      },
      pluginsWidgetAria: 'Plugins do workspace',
      pluginsWidgetHead: 'Plugins na barra de baixo',
      pluginsWidgetSub: 'Clique em um ou use sua tecla',
      shortcutsAria: 'Filtro interativo de atalhos',
      shortcutsTitle: 'Guia rápido de teclas e mouse do workspace',
      shortcutsPlaceholder: 'Filtrar teclas ou ações (limbo, split…)',
      shortcutsFilterInputAria: 'Filtrar atalhos',
      shortcutsFilterModeAria: 'Filtrar por modo',
      shortcutsTableAria: 'Atalhos filtrados',
      shortcutsCols: {
        where: 'Onde',
        key: 'Tecla',
        mouse: 'Mouse',
        action: 'Ação',
      },
      shortcutsEmpty: 'Nenhum atalho corresponde a "{query}".',
      shortcutsModes: {
        All: 'Todos',
        Board: 'Tabuleiro',
        Both: 'Ambos',
        Terminal: 'Terminal',
        'Limbo list': 'Lista do Limbo',
      },
      precedenceAria: 'Ordem de precedência da configuração',
      precedenceHead: 'Precedência (maior para menor)',
      precedenceLink: 'Ver regras ↓',
      precedenceLayers: {
        project: {
          label: 'Configuração do projeto',
          detail: '.ouija/config.json, ou o arquivo passado com --config',
        },
        global: {
          label: 'Configuração global',
          detail: '~/.config/ouija/config.json, gravado por ouija setup',
        },
        defaults: {
          label: 'Valores padrão',
          detail: 'o que vale quando nenhum dos dois define',
        },
      },
      precedenceNote:
        'Algumas chaves de um projeto só valem após `ouija trust`. Para uma execução, `OUIJA_THEME` e `OUIJA_UPDATE` substituem `theme` e `update`.',
      securityAria: 'Resumo dos limites de segurança',
      securityWorkspaceTitle: 'Workspace (`ouija`) — Sem sandbox',
      securityWorkspaceBody:
        'Agentes externos (`claude`, `codex`, `opencode`) rodam com suas permissões normais de terminal para arquivos e rede.',
      securityHarnessTitle: 'Harness opcional (`ouija chat` / totems) — {count} camadas',
      securityHarnessBody:
        'Chamadas de ferramentas passam por confinamento de arquivos, caminhos protegidos, aprovações, sandbox bash do SO e detecção de loops.',
      writingAria: 'Fluxo de contribuição da documentação',
      writingSteps: {
        edit: {
          title: 'Edite a fonte única em `docs/*.md`',
          text: 'Cada página deste site é compilada diretamente de `docs/` no build. Adicione ou atualize Markdown lá e registre novas páginas em `site/src/lib/docs-manifest.ts`.',
        },
        preview: {
          title: 'Veja o preview local',
          text: 'Rode `cd site && npm run dev` para conferir tipografia, callouts, tabelas, destaque de código e temas claro/escuro.',
        },
        verify: {
          title: 'Verifique links relativos e build estático',
          text: 'O CI roda `internal/doccheck` nos links e âncoras das docs e deste site, na cobertura de CLI/config, além de lint, typecheck e build estático do Next.js.',
        },
      },
      writingCodeLabel: 'verificar docs e site',
      writingCalloutTitle: 'Fluxo de i18n do site e das docs',
      writingCalloutBody:
        'A UI e a navegação do site suportam `EN_US`, `PT_BR` e `ES_ES` (veja `site/I18N.md`). Mantenha textos técnicos longos nos arquivos Markdown em `docs/` em vez de componentes TSX, use apenas links `.md` relativos e mantenha uma intenção de leitura por página.',
      harnessFlowAria: 'Fluxo do harness',
      harnessFlow: {
        configure: '1. Configurar provedor',
        chat: '2. TUI de chat',
        totems: '3. Rodar totems',
        mcp: '4. Conectar via MCP',
        whyGo: 'Por que totems são Go',
      },
    },
  },
} as const;
