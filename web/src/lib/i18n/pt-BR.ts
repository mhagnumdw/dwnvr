// The Portuguese texts of the screen. This catalog gives the shape that every
// other language has to follow (see `language.ts`).
//
// The text is the one the screen already had: moving it here does not rewrite
// a sentence. A key says what the text is for, in English; a text with a
// number or a name is a function. The plural is written out (`n === 1`):
// Portuguese and English share the rule, and a language with another one
// writes its own, with `Intl.PluralRules` if it needs to.

const ptBR = {
  common: {
    loading: 'carregando…',
    reload: 'Recarregar',
    camerasLoadFailed: (error: string) => `Não deu para carregar as câmeras: ${error}`,
    previousCamera: 'câmera anterior',
    nextCamera: 'próxima câmera',
    cameraOptions: (name: string) => `opções da câmera ${name}`,
    noRecordingThisDay: 'sem gravação neste dia',
    // An area an alert or a filter points to, deleted since.
    deletedArea: 'área apagada',
  },

  // The object families, as the server names them in `family`.
  families: {
    person: 'pessoa',
    vehicle: 'veículo',
    animal: 'animal',
  },

  // The model's classes (COCO names, as the object detector returns them). It
  // mirrors `ClassFamilies` in internal/detect/params.go; a class missing here
  // shows up with its raw name.
  classes: {
    person: 'pessoa',
    bicycle: 'bicicleta',
    car: 'carro',
    motorcycle: 'moto',
    bus: 'ônibus',
    truck: 'caminhão',
    train: 'trem',
    cat: 'gato',
    dog: 'cachorro',
    horse: 'cavalo',
    sheep: 'ovelha',
    cow: 'vaca',
  },

  // What the video player, the frame capture and the canvas say when they fail.
  media: {
    noFrameYet: 'ainda não há quadro para capturar',
    imageFailed: 'o navegador não conseguiu gerar a imagem',
    noCanvas2d: 'o navegador não deu o contexto 2D do canvas',
    segmentWithoutInit: 'segmento sem init na timeline',
    cannotPlay: (mime: string) => `este navegador não reproduz ${mime}`,
    appendFailed: 'falha ao anexar segmento',
  },

  cameraPicker: {
    clear: 'limpar',
    all: 'todas',
    none: 'nenhuma câmera cadastrada',
  },

  camerasButton: {
    label: 'câmeras',
    all: (total: number) => `câmeras: todas as ${total}`,
    some: (checked: number, total: number) => `câmeras: ${checked} de ${total}`,
  },

  noCameras: {
    none: 'Nenhuma câmera cadastrada ainda.',
    register: 'Cadastrar câmera',
  },

  fullscreen: {
    enter: 'tela cheia',
    enterHint: 'tela cheia (ou duplo clique no vídeo)',
    leave: 'sair da tela cheia',
    leaveHint: 'sair da tela cheia (Esc)',
  },

  clock: {
    label: 'horário; digite outro para ir até ele',
    hint: 'Clique para ir a um horário',
  },

  dayNav: {
    previous: 'dia anterior',
    next: 'próximo dia',
  },

  // The time range of Detections: the button, the chip and its popover.
  timeRange: {
    button: 'intervalo',
    open: 'intervalo de horário',
    openHint: 'mostrar só um intervalo de horário',
    change: 'mudar o intervalo',
    chip: (from: string, to: string) => `intervalo de ${from} até ${to}; mudar`,
    nextDay: '(dia seguinte)',
    clear: 'limpar o intervalo',
    from: 'De',
    to: 'Até',
    hint: 'Se o "até" for menor que o "de", o intervalo vai até o dia seguinte: 22:00 até 06:00 é a noite.',
    clearShort: 'limpar',
    apply: 'aplicar',
  },

  live: {
    share: (names: string) => `Ao vivo: ${names}`,
    shareCount: (n: number) => `Ao vivo: ${n} câmeras`,
    notStarted: 'o vídeo ainda não começou',
    layout: 'layout',
    fitAll: 'encaixar todas na tela',
    columns: (n: number) => `${n} ${n === 1 ? 'coluna' : 'colunas'}`,
    fit: 'Encaixar',
    pauseOffScreen: 'pausar câmeras fora da tela',
    offScreenOn: 'câmeras fora da tela seguem ligadas (gasta mais bateria)',
    offScreenPauses: (seconds: number) => `câmeras fora da tela pausam após ${seconds} s`,
    pauseOffScreenButton: 'Pausar fora da tela',
    accessConfirmed: 'Acesso ao dwnvr confirmado.',
    accessChecking: 'Conferindo o acesso ao dwnvr.',
    accessRetry: (seconds: number) =>
      `Não deu para confirmar o acesso ao dwnvr. Nova tentativa em ${seconds} segundos.`,
    accessStopped:
      'Não deu para confirmar o seu acesso com o dwnvr, e o vídeo fica parado até confirmar.',
    checking: 'Conferindo…',
    retryIn: (seconds: number) => `Nova tentativa em ${seconds} s`,
    tryNow: 'Tentar agora',
    tileHint: 'duplo clique: tela cheia',
    pip: (open: boolean, name: string) =>
      `${open ? 'fechar' : 'abrir'} ${name} em janela flutuante`,
    pipClose: 'fechar a janela flutuante',
    pipOpen: 'abrir em janela flutuante',
    fullscreenOf: (name: string) => `${name} em tela cheia`,
    seeRecordings: 'Ver gravações',
    seeDetections: 'Ver detecções',
    downloadImage: 'Baixar imagem agora',
    removeFromView: 'Remover da visualização',
    previousHint: 'câmera anterior (←)',
    nextHint: 'próxima câmera (→)',
    selectCameras: 'Selecione as câmeras para visualizar.',
  },

  recordings: {
    thumbnailsShown: 'Miniaturas exibidas',
    thumbnailsHidden: 'Miniaturas ocultas',
    noBoxes: 'sem caixas',
    boxes: 'caixas',
    boxesLabels: 'caixas + rótulos',
    boxesHidden: 'Caixas de detecção ocultas',
    boxesNoLabels: 'Caixas de detecção exibidas, sem rótulos',
    boxesWithLabels: 'Caixas de detecção exibidas, com rótulos',
    noRecordingInSpan: 'sem gravação nesse trecho',
    codecChange: 'o trecho atravessa uma troca de codec',
    share: (name: string, day: string, time: string) => `${name}, ${day} às ${time}`,
    shareDay: (name: string, day: string) => `${name}, ${day}`,
    downloadingVideo: (min: number, time: string) =>
      `Baixando ${min} min de vídeo a partir de ${time}`,
    downloadingImage: (time: string) => `Baixando a imagem das ${time}`,
    camera: 'câmera',
    seconds: (n: number) => `${n} segundos`,
    play: 'tocar',
    pause: 'pausar',
    speed: 'velocidade',
    pin: 'fixar os controles',
    unpinHint: 'soltar os controles: somem sozinhos com o vídeo tocando',
    pinHint: 'fixar os controles embaixo do vídeo',
    hideThumbnails: 'ocultar miniaturas',
    showThumbnails: 'exibir miniaturas',
    thumbnails: 'miniaturas',
    boxesState: (state: string) => `caixas de detecção: ${state}. Toque para trocar`,
    downloadMenu: 'baixar imagem ou vídeo',
    download: 'baixar',
    downloadTitle: 'Baixar',
    imageNow: 'Imagem deste instante',
    videoFrom: 'Vídeo a partir deste instante',
    minutes: (n: number) => `${n} min`,
    fromMinutes: (n: number) => `de ${n} min em diante: `,
    withRecording: 'com gravação',
    withoutRecording: 'sem gravação',
    motion: 'movimento',
    gestures: 'gestos da timeline',
    gesturesText:
      'toque para pular · arraste para navegar · duplo toque aproxima, dois dedos afastam · pince ou role para dar zoom',
  },

  detections: {
    // What the day picker's dots mark.
    material: 'detecção',
    // Sunday first, for the day beside each hour.
    weekdays: ['dom', 'seg', 'ter', 'qua', 'qui', 'sex', 'sáb'],
    hour: (hh: string) => `${hh}h`,
    noRecordingToDraw: 'esta câmera ainda não tem gravação para desenhar em cima',
    frameFailed: (error: string) => `não deu para buscar um quadro: ${error}`,
    cameraGone: 'a câmera saiu do cadastro',
    saveFailed: (error: string) => `não deu para salvar: ${error}`,
    areaCount: (n: number) => `${n} ${n === 1 ? 'área' : 'áreas'}`,
    areaWhere: 'área',
    hidden: 'oculta',
    undo: 'desfazer',
    filterByArea: 'filtrar por área',
    areaHint: 'mostrar só as detecções dentro de uma área da imagem',
    area: 'área',
    changeArea: (rule: string) => `mudar a área (${rule})`,
    changeAreas: 'mudar as áreas',
    chip: (name: string, where: string) => `${name}${where ? `, ${where}` : ''}; mudar`,
    clearAreas: 'limpar as áreas',
    families: 'famílias',
    hideFamily: (family: string) => `ocultar ${family}`,
    showFamily: (family: string) => `mostrar ${family}`,
    onlyAlerts: 'só alertas',
    showAll: 'mostrar todas as detecções',
    showAlerted: 'mostrar só as detecções que alertaram',
    thumbnails: 'miniaturas',
    boxes: 'caixas',
    hideBoxes: 'esconder as caixas dos objetos',
    showBoxes: 'mostrar as caixas dos objetos',
    refresh: 'atualizar',
    stopRefresh: 'parar de buscar sozinho as detecções novas',
    startRefresh: (seconds: number) => `buscar sozinho as detecções novas, a cada ${seconds} s`,
    smaller: 'miniaturas menores',
    larger: 'miniaturas maiores',
    rangeEnd: 'fim do intervalo',
    rangeStart: 'início do intervalo',
    clearRange: 'limpar intervalo',
    open: (time: string, camera: string, families: string) =>
      `abrir ${time}, ${camera}, ${families}`,
    loadFailed: (error: string) => `Não deu para buscar as detecções: ${error}`,
    noCameraChecked: 'Nenhuma câmera marcada.',
    noFamilyChecked: 'Nenhuma família marcada.',
    noneBetween: (from: string, to: string) => `Nenhuma detecção entre ${from} e ${to}.`,
    noneWithFilters: 'Nenhuma detecção com esses filtros.',
    noOlder: 'Não há detecções mais antigas.',
    areas: 'áreas',
    drawOnWhich: 'Desenhar a área sobre a imagem de qual câmera?',
    onlyInside: 'Só as detecções dentro das áreas marcadas. Várias somam.',
    removeDrawn: 'tirar a área desenhada',
    drawn: 'desenhada',
    redraw: 'redesenhar',
    draw: 'desenhar',
    // The menu of a thumbnail. The camera name comes right after, in bold.
    filterByAreaOf: 'Filtrar por área ·',
    drawOnFrame: (redraw: boolean) => `${redraw ? 'Redesenhar' : 'Desenhar'} sobre este quadro`,
    goToLive: 'Ir para o ao vivo de',
    openInRecordings: 'Abrir em Gravações',
    filterByAreaItem: 'Filtrar por área',
    hideCamera: 'Ocultar a câmera',
  },

  // The sheet that opens on a Detections thumbnail.
  detection: {
    noRecordingInClip: 'sem gravação neste trecho',
    close: 'fechar',
    frameAlt: (time: string) => `quadro da detecção das ${time}`,
    pauseOrResume: 'pausar ou continuar',
    playClip: (time: string) => `tocar o trecho das ${time}`,
    alerted: 'alertou',
    showAllAreas: (area: string) => `${area}: mostrar todas as áreas`,
    highlight: (area: string) => `${area}: realçar no quadro`,
    wholeImage: 'imagem inteira',
    notInAlert: 'não entrou no alerta',
    filterByAreaLabel: (camera: string) =>
      `filtrar as detecções da câmera ${camera} por uma área desenhada sobre este quadro`,
    filterByArea: 'filtrar por área',
    hideCameraLabel: (camera: string) => `ocultar a câmera ${camera} desta tela`,
    hideCamera: 'ocultar câmera',
    previous: '‹ anterior',
    next: 'próxima ›',
    openInRecordings: 'abrir em Gravações ›',
  },

  // The screens, as the tabs and the browser tab name them.
  screens: {
    live: 'Ao vivo',
    recordings: 'Gravações',
    detections: 'Detecções',
    cameras: 'Câmeras',
    users: 'Usuários',
    diagnostics: 'Diagnóstico',
    account: 'Minha conta',
  },

  roles: {
    admin: 'administrador',
    viewer: 'usuário',
  },

  app: {
    noticesInDiagnostics: (n: number) => `${n} ${n === 1 ? 'aviso' : 'avisos'} no Diagnóstico`,
    shareScreen: 'Compartilhar esta tela',
    linkCopied: 'link copiado',
    copyFailed: 'não deu para copiar',
    newVersion: (next: string, current: string) =>
      `Versão nova do dwnvr: ${next} (você está na ${current}). Veja o que mudou e como atualizar.`,
    accountOf: (name: string) => `conta de ${name}`,
    signOut: 'Sair',
    signingOut: 'saindo…',
    updated: 'O dwnvr foi atualizado.',
    reloadForNewVersion: 'Recarregue para usar a versão nova.',
    screenFailed: 'Não deu para abrir esta tela',
    screenFailedUpdated:
      'O dwnvr foi atualizado desde que esta página foi aberta. Recarregue para continuar; você volta para esta mesma tela.',
    screenFailedConnection: 'A conexão com o dwnvr falhou. Recarregue para tentar de novo.',
  },

  login: {
    prompt: 'Entre para ver as câmeras',
    username: 'usuário ou e-mail',
    signIn: 'Entrar',
    signingIn: 'entrando…',
    tooManyAttempts: (seconds: number) => `Muitas tentativas. Tente de novo em ${seconds} s.`,
    lostAccess: 'Esqueceu a senha? Peça um link novo a quem cuida do dwnvr.',
  },

  password: {
    placeholder: 'senha',
    show: 'mostrar senha',
    hide: 'esconder senha',
  },

  dayPicker: {
    months: [
      'Janeiro',
      'Fevereiro',
      'Março',
      'Abril',
      'Maio',
      'Junho',
      'Julho',
      'Agosto',
      'Setembro',
      'Outubro',
      'Novembro',
      'Dezembro',
    ],
    // Sunday first.
    weekInitials: ['D', 'S', 'T', 'Q', 'Q', 'S', 'S'],
    monthYear: (month: string, year: number) => `${month} ${year}`,
    // What the days with a dot have, when the screen doesn't say.
    recording: 'gravação',
    day: (date: string) => `dia: ${date}`,
    calendar: (material: string) => `calendário: dias com ${material}`,
    previousMonth: 'mês anterior',
    nextMonth: 'próximo mês',
    cellDate: (day: number, month: string, year: number) => `${day} de ${month} de ${year}`,
    withMaterial: (has: boolean, material: string) => `${has ? 'com' : 'sem'} ${material}`,
    selected: 'selecionado',
    today: 'Hoje',
  },

  format: {
    today: (time: string) => `hoje ${time}`,
    yesterday: (time: string) => `ontem ${time}`,
    days: (n: number) => `${n} ${n === 1 ? 'dia' : 'dias'}`,
  },
};

export type Catalog = typeof ptBR;

export default ptBR;
