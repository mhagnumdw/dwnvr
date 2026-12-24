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
    confirm: 'confirmar',
    cancel: 'cancelar',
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
    thumbnailHttp: (status: number) => `miniatura: HTTP ${status}`,
    thumbnailUnreadable: 'miniatura ilegível',
    timedOut: 'tempo esgotado',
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

  // The help texts shared between screens: the Diagnostics column and the chip
  // on the Cameras screen show the SAME quantity, and one text keeps the two
  // from diverging. The retained/fit pair is what makes the quota
  // understandable: one is the past that exists, the other is what it still has
  // room for. Alone, each one misleads.
  help: {
    retained:
      'Tempo desde a gravação mais antiga em disco, incluídos os períodos sem gravar. Quando eles passam de 1h, aparece também o gravado: o vídeo que existe de fato.',
    fit: 'Quanto tempo de gravação cabe na cota, pelo consumo médio do que a câmera já gravou. É estimativa: encolhe se ela passar a gastar mais por dia. Com a cota cheia, encosta no retido.',
    sensitivity:
      'Quantas vezes por hora, nesta câmera, o dwnvr para para olhar a imagem. Subir o nível pega mais movimento e custa mais CPU.',
    // The motion sensitivity levels, 1 to 5 (lib/help.ts).
    levels: ['muito baixa', 'baixa', 'média', 'alta', 'muito alta'],
  },

  // The rules of an area (lib/area.ts): when an object counts as inside.
  areaRules: {
    foot: 'pisa',
    footHint:
      'conta o pé: o meio da borda de baixo da caixa tem de estar dentro. Desenhe a área no chão.',
    touch: 'encosta',
    touchHint: 'basta a caixa tocar a área. Pega também quem só passa na frente dela.',
    label: (name: string, rule: string) => `${name}, regra ${rule}`,
  },

  areaEditor: {
    title: 'Área',
    apply: 'aplicar',
    nameRequired: 'Dê um nome à área.',
    nameTaken: 'Já existe uma área com esse nome.',
    points: (n: number) => `${n} ${n === 1 ? 'ponto' : 'pontos'}`,
    tapAtLeast: (n: number) => `Toque pelo menos ${n} pontos.`,
    tapFirst: 'Toque no ponto verde para fechar.',
    fetchingFrame: 'buscando um quadro da câmera…',
    canvas: 'toque para pôr os pontos da área',
    fetching: 'buscando…',
    refreshFrame: 'atualizar o quadro',
    name: 'Nome',
    namePlaceholder: 'Portão, Garagem…',
    rules: 'quando o objeto conta como dentro',
    undo: 'desfazer',
    clear: 'limpar',
    delete: 'apagar área',
    back: 'voltar',
    saving: 'salvando…',
    saveArea: 'salvar área',
    full: (n: number) => `a câmera já tem ${n} áreas`,
    saveOnCameraHint: 'grava a área no cadastro da câmera, com um nome',
    saveOnCamera: 'salvar na câmera',
    help: 'Toque para pôr um ponto; toque no primeiro para fechar. Arraste um ponto para ajustar.',
  },

  // The day names and the summaries of the alert schedules (lib/schedules.ts).
  schedules: {
    // Sunday first.
    weekdays: ['dom', 'seg', 'ter', 'qua', 'qui', 'sex', 'sáb'],
    longWeekdays: ['Domingo', 'Segunda', 'Terça', 'Quarta', 'Quinta', 'Sexta', 'Sábado'],
    noDay: 'nenhum dia',
    everyDay: 'todo dia',
    wholeDay: 'dia inteiro',
    // A run of days or of hours: "seg a sex", "08h a 10h".
    span: (from: string, to: string) => `${from} a ${to}`,
    hourSpan: (from: string, to: string) => `${from} às ${to}`,
  },

  // The Alert tab of the camera form.
  alertTab: {
    enable: 'Avisar quando detectar',
    families: 'famílias que avisam',
    where: 'onde',
    anywhere: 'em qualquer lugar da imagem',
    inAreas: 'só nas áreas marcadas',
    drawAreasFirst: 'Desenhe as áreas na aba Áreas para escolher onde o alerta vale.',
    areas: 'áreas do alerta',
    destination: 'Para onde vai',
    addresses: (n: number) => `${n} ${n === 1 ? 'endereço' : 'endereços'}`,
    failing: (addresses: string, since: string, error: string) =>
      `Por e-mail, para ${addresses}, mas falhando ${since}: ${error}.`,
    alsoMarked: 'E fica marcado na detecção (filtro "só alertas").',
    byEmailTo: (addresses: string) => `Por e-mail, para ${addresses}:`,
    onlyMarked: 'Só fica marcado na detecção (filtro "só alertas").',
    // Why the alert doesn't go by e-mail: the smtp section is broken (its
    // error, from the server) or missing, and maybe the list too.
    emailOff: (smtpError: string, noList: boolean) =>
      `O e-mail do dwnvr está desligado: ${
        smtpError
          ? `${smtpError}. Com a seção smtp consertada`
          : 'falta a seção smtp no dwnvr.yaml. Com ela'
      }${
        noList
          ? ' e a lista alerts.email.to, o alerta sai por e-mail.'
          : ', o alerta sai por e-mail para a lista alerts.email.to.'
      }`,
    noList:
      'Para receber por e-mail, ponha os endereços em alerts.email.to no dwnvr.yaml e reinicie o dwnvr.',
    limit:
      'Ficar sem aviso não quer dizer que não veio ninguém: o alerta só sai do que a detecção marcar, e ela não pega toda chegada.',
  },

  alertSchedules: {
    section: 'os horários do alerta',
    title: 'Horários',
    limit: 'Limitar o alerta a alguns horários',
    anyTime: 'O alerta vale a qualquer hora.',
    timezone: (zone: string) => `No fuso do servidor${zone ? `: ${zone}` : ''}.`,
    list: 'Os horários',
    schedule: 'horário',
    days: 'os dias',
    from: 'De',
    to: 'Até',
    remove: 'remover este horário',
    empty: 'Nenhum horário ainda: marque na grade, ou digite um novo.',
    add: 'novo horário',
    everyNightHint: 'dois horários: todo dia das 22:00 às 23:59 e das 00:00 às 05:59',
    everyNight: '+ toda noite',
    weekendHint: 'sábado e domingo, o dia inteiro',
    weekend: '+ fim de semana',
    toBeforeFrom:
      'O "Até" precisa ser depois do "De". Para passar da meia-noite, use dois horários: um até 23:59 e outro a partir de 00:00, no dia seguinte.',
    chooseDaysAndTime: 'Escolha os dias e o horário.',
    chooseDay: 'Escolha ao menos um dia.',
    missingTime: 'Falta o horário.',
  },

  // The week grid of the alert schedules.
  scheduleGrid: {
    hour: (hh: string) => `${hh}h`,
    free: 'livre',
    marked: 'marcada',
    clip: (from: string, to: string) => `das ${from} às ${to}`,
    markedClips: (clips: string[]) => `marcada ${clips.join(' e ')}`,
    touchHelp:
      'Toque numa hora para marcar ou desmarcar. O dia e a hora nas bordas marcam a coluna ou a linha inteira.',
    mouseHelp:
      'Clique numa hora para marcar ou desmarcar, ou arraste para um bloco. O dia e a hora nas bordas marcam a linha ou a coluna inteira.',
    marking: 'marcando',
    unmarking: 'desmarcando',
    redone: 'A lista foi refeita pela grade',
    redoneHow: 'cada dia com as horas dele',
    grid: 'as horas da semana',
    hourAllDays: (hour: string) => `${hour} de todos os dias`,
    wholeDay: (day: string) => `${day}: o dia inteiro`,
  },

  // The Cameras screen and its form. A text split around a `<code>` or a bold
  // word comes in a `…Before` and an `…After`.
  cameras: {
    tabs: {
      recording: 'Gravação',
      detection: 'Detecção',
      areas: 'Áreas',
      alert: 'Alerta',
    },
    areasCount: (n: number) => `Áreas (${n})`,
    onlyIn: (names: string) => `só em ${names}`,
    anyTime: 'a qualquer hora',
    frameStoreFailed: 'não deu para guardar o quadro',
    noRecordingYet:
      'Esta câmera ainda não gravou nada. Salve, e depois do primeiro minuto de gravação volte aqui, em editar, na aba Áreas, para desenhar sobre a imagem dela.',
    noRecordingToDraw: 'esta câmera ainda não tem gravação para desenhar em cima',
    frameOf: (day: string, time: string) => `quadro de ${day}, ${time}`,
    needFamily: 'Marque ao menos uma família para o alerta.',
    needArea: 'Marque ao menos uma área para o alerta, ou escolha em qualquer lugar da imagem.',
    badSchedule:
      'Há um horário sem dia, sem hora ou com o "Até" que não fica depois do "De": corrija ou remova.',
    needSchedule: 'Marque ao menos um horário, ou desmarque "Limitar o alerta a alguns horários".',
    tooManySchedules: (n: number) => `São até ${n} horários por câmera: junte ou remova alguns.`,
    saveTimeout: (seconds: number) =>
      `O servidor não respondeu em ${seconds} s. Confira a lista antes de tentar de novo: o salvar pode ter chegado.`,
    go2rtcUnreachable: (error: string) => `Não foi possível falar com o go2rtc: ${error}`,
    stillRecording:
      'As câmeras já cadastradas continuam gravando, mas não dá para descobrir novas.',
    edit: 'editar',
    deleteRecordings: 'apagar gravações',
    remove: 'remover',
    delete: 'apagar',
    disabled: 'desabilitada',
    audioChip: (audio: string) => `áudio: ${audio}`,
    motionChip: (level: string | number) => `movimento: ${level}`,
    usage: (used: string, quota: string) => `${used} de ${quota}`,
    since: (day: string) => `Desde ${day}`,
    retained: (time: string) => `retido: ${time}`,
    recorded: (time: string) => `gravado ${time}`,
    fits: (days: string) => `cabem ≈ ${days}`,
    storageHint: 'pasta das gravações desta câmera',
    storage: (dir: string) => `storage: ${dir}`,
    alertOff: 'desligado',
    available: 'Disponíveis no go2rtc',
    refresh: 'atualizar',
    refreshHint: 'perguntar de novo ao go2rtc quais streams ele serve',
    fileChangedBefore: 'O ',
    fileChangedAfter:
      ' mudou depois que o go2rtc subiu. Ele só lê o arquivo quando sobe, então estas mudanças ainda não valem:',
    fileAdded: 'nova - aparece para cadastrar depois do reinício',
    fileUpdated: 'configuração mudou',
    fileLeftRegistered: 'saiu do arquivo - para de gravar depois do reinício',
    fileLeftNew: 'saiu do arquivo - some desta lista depois do reinício',
    restarting: 'reiniciando…',
    restartGo2rtc: 'reiniciar go2rtc',
    restartTheGo2rtc: 'reiniciar o go2rtc',
    clickToAdd: 'Clique para adicionar',
    audioStream: 'áudio',
    noStreamsNoDwnvr: 'Não dá para listar os streams sem resposta do dwnvr.',
    noStreamsNoGo2rtc: 'Não dá para listar os streams enquanto o go2rtc não responder.',
    noNewStreams: 'Nenhum stream novo - o dwnvr já grava todos os que o go2rtc serve.',
    explainBefore:
      'Câmera não se cadastra aqui do zero: o dwnvr grava o que o go2rtc entrega e não guarda endereço nem senha de câmera. Declare o stream no ',
    explainAfter:
      ' e reinicie o go2rtc, que só lê o arquivo quando sobe. Aí ele aparece nesta lista - um clique escolhe cota, áudio e retenção, e a gravação começa. Vale também para mudar uma câmera que já grava.',
    notHereBefore: 'Mudou o ',
    notHereAfter: ' e não apareceu aqui?',
    orphans: 'Gravações de câmeras removidas',
    orphansExplain:
      'Não contam na cota de ninguém, não abrem na tela de Gravações e a retenção não as alcança, nem com o disco cheio - só saem do disco por aqui.',
    orphanSpan: (from: string, to: string, days: string) => `${from} a ${to} · ${days}`,
    noIndex: 'sem índice',
    noDetectorBefore: 'O detector de objetos não está configurado no ',
    noDetectorAfter: (unused: string) => `. Sem ele não há detecção de objetos, e ${unused}.`,
    // The README section, in this language, appended to the repository URL.
    detectorDocs: '/blob/main/README.pt-BR.md#ligar-o-detector-de-objetos',
    howToEnableDetector: 'como ligar o detector de objetos',
    noDetectionBefore: 'Esta câmera está sem detecção. Ligue ',
    noDetectionAfter: (toUse: string) => ` na aba Detecção para ${toUse}.`,
    goToDetection: 'ir para a aba Detecção',
    registerTitle: (id: string) => `Cadastrar ${id}`,
    editTitle: (id: string) => `Editar ${id}`,
    name: 'Nome',
    recordThis: 'Gravar esta câmera',
    audio: 'Áudio',
    audioNone: 'nenhum - custo zero',
    audioFlac: 'FLAC - ~0,6% de CPU, +260 kbps de disco',
    audioAac: 'AAC - ~10% de CPU, +64 kbps (exige fonte ffmpeg no go2rtc)',
    probing: 'Verificando se esta câmera entrega áudio...',
    probeFailed: (error: string) =>
      `Não deu para verificar o áudio desta câmera (${error}). As opções estão liberadas; o Diagnóstico avisa se o áudio não chegar.`,
    noAudioBefore: 'Esta câmera não entrega trilha de áudio. Remova o ',
    noAudioAfter: ' da fonte no go2rtc.yaml para habilitá-la.',
    audioCodecs: (codecs: string) => `Esta câmera entrega ${codecs}.`,
    quota: 'Cota em disco (MB)',
    quotaEstimate: (days: string) => `≈ ${days} no consumo médio medido`,
    quotaNoEstimate: 'a estimativa aparece após a primeira medição de taxa',
    segment: 'Duração do segmento (s)',
    segmentHint: 'o corte real espera o próximo keyframe',
    markMotion: 'Marcar movimento na timeline',
    sensitivity: 'Sensibilidade',
    perHour: (n: number | string) => `≈ ${n} marcas por hora nesta câmera`,
    method: 'Mecanismo',
    methodStatistical: 'estatístico (recomendado)',
    methodPeriodic: 'periódico',
    periodicHint:
      'dispara em intervalo fixo, ignorando a imagem - custo previsível, mas pega menos',
    statisticalHint: 'dispara quando a imagem destoa do normal da própria câmera',
    useAreas: 'usar as áreas',
    areasNothing: 'as áreas não têm o que filtrar',
    areasKept: (n: number) =>
      n === 1
        ? 'A área desta câmera fica guardada.'
        : `As ${n} áreas desta câmera ficam guardadas.`,
    explainAreas:
      'Pedaços da imagem com nome, como "Portão". Em Detecções, qualquer pessoa filtra por eles. Se a câmera for movida, redesenhe.',
    newArea: 'nova área',
    maxAreas: (n: number) => `Até ${n} áreas por câmera.`,
    useAlert: 'usar o alerta',
    alertNothing: 'o alerta não tem o que avisar',
    alertKept: 'O alerta desta câmera fica guardado, e volta a valer com a detecção.',
    back: 'voltar',
    next: 'próximo',
    saving: 'salvando…',
    save: 'salvar',
    editArea: 'Editar área',
    newAreaTitle: 'Nova área',
    createArea: 'criar área',
    deleteAreaTitle: (name: string) => `Apagar a área ${name}?`,
    deleteAndDisable: 'apagar e desligar o alerta',
    lastAreaBefore: 'Ela é a única área do alerta desta câmera. Apagá-la ',
    lastAreaStrong: 'desliga o alerta',
    lastAreaAfter:
      ', que não passa a valer na imagem inteira. As famílias ficam guardadas, para religar.',
    areaInAlert:
      'O alerta desta câmera usa esta área, e ela sai dele também. As outras áreas do alerta continuam.',
    areaLeaves:
      'Ela sai da câmera quando você salvar. Até lá, cancelar o formulário a traz de volta.',
    removeTitle: (name: string) => `Remover ${name}?`,
    removeAndDelete: (size: string) => `remover e apagar ${size}`,
    removeLeaves: 'A câmera sai do dwnvr e para de gravar agora.',
    alsoDelete: (size: string) => `apagar também as gravações (${size})`,
    keepFilesBefore: 'Sem marcar, os arquivos ficam em disco e passam a aparecer aqui em ',
    keepFilesAfter: ', de onde dá para apagá-los depois.',
    restartTitle: 'Reiniciar o go2rtc?',
    restart: 'reiniciar',
    rereadsBefore: 'Ele volta a ler o ',
    rereadsAfter: '.',
    restartPause: (n: number) =>
      n === 1
        ? 'Enquanto isso, a câmera para de gravar por alguns segundos e volta sozinha.'
        : `Enquanto isso, as ${n} câmeras param de gravar por alguns segundos e voltam sozinhas.`,
    willStop: ' saiu do arquivo: depois do reinício ela para de gravar.',
    deleteRecordingsTitle: (name: string) => `Apagar as gravações de ${name}?`,
    deleteSize: (size: string) => `apagar ${size}`,
    orphanGoneBefore: 'Tudo o que sobrou de ',
    orphanGoneAfter: ' sai do disco, e não há como desfazer.',
    recordingsGone:
      'Tudo o que essa câmera gravou sai do disco, e não há como desfazer. A câmera continua cadastrada e volta a gravar em seguida - a gravação fica interrompida por alguns segundos.',
  },

  // The errors the screen words itself. The ones the server explains come in
  // its own text.
  api: {
    sessionExpired: 'sessão expirada',
    httpStatus: (status: number) => `o servidor respondeu ${status}`,
    wrongLogin: 'usuário ou senha inválidos',
  },

  // How an alert goes out, as it reads in a sentence: "Alertas por e-mail".
  alertNotifiers: {
    email: 'por e-mail',
    other: (name: string) => `por ${name}`,
  },

  // The notices of Diagnostics and of the header bell (lib/notices.ts). `since`
  // comes ready from the `since` below, and empty when the instant is unknown.
  notices: {
    since: (when: string, ago: string) => `desde ${when} (${ago})`,
    diskBelowMin: (min: string, since: string, free: string) =>
      `Disco abaixo do mínimo livre (${min})${since && ` ${since}`}: restam ${free}. A retenção está apagando gravações antigas de todas as câmeras.`,
    notRecording: (name: string, since: string, error: string) =>
      `${name} NÃO ESTÁ GRAVANDO ${since || 'e não gravou nada desde que o dwnvr subiu'}${error && `: ${error}`}`,
    disconnected: (name: string, since: string, error: string | undefined) =>
      `${name} desconectada${since && ` ${since}`}: ${error ?? 'motivo desconhecido'}`,
    transcoding: (name: string) =>
      `${name} usa uma fonte ffmpeg no go2rtc, ou seja, há transcodificação consumindo CPU.`,
    noAudioTrack: (name: string, audio: string) =>
      `${name} está configurada com áudio ${audio}, mas o stream não entrega trilha de áudio.`,
    // The reconnection notice, in parts: how many and since when, then the
    // recent count and the last one.
    reconnectedTotal: (name: string, n: number) => `${name} já reconectou ${n} vezes.`,
    reconnected: (name: string, n: number, origin: string, between: string) =>
      `${name} reconectou ${n} vezes ${origin} (${between})`,
    sinceStart: 'desde que o dwnvr subiu',
    sinceInstant: (when: string) => `desde ${when}`,
    perHour: (rate: string) => `~${rate} por hora`,
    inLastHours: (n: number, hours: number) => `, ${n} nas últimas ${hours}h`,
    lastAt: (time: string) => `, a última às ${time}`,
    lastOn: (day: string, time: string) => `, a última em ${day} às ${time}`,
    go2rtcDown: (since: string, error: string) => `go2rtc inacessível ${since}: ${error}`,
    detectorDown: (since: string, error: string) =>
      `Detector de objetos inacessível ${since}: ${error}. As câmeras seguem gravando e marcando movimento, mas nenhuma marca de objeto é criada enquanto isso.`,
    emailOff: (error: string) =>
      `E-mail desligado: ${error}. Corrija o dwnvr.yaml e reinicie o dwnvr.`,
    usersUnreadable: (error: string) =>
      `Cadastro de usuários ilegível: ${error}. Só o dono do dwnvr.yaml entra até o arquivo ser corrigido e o dwnvr reiniciado.`,
    usersWarning: (warning: string) =>
      `Cadastro de usuários: ${warning}. Corrija o users.json e reinicie o dwnvr.`,
    alertsWarning: (warning: string) =>
      `Alertas por e-mail: ${warning}. Corrija o dwnvr.yaml e reinicie o dwnvr.`,
    alertsFailing: (notifier: string, since: string, error: string) =>
      `Alertas ${notifier} falhando ${since}: ${error}. As detecções seguem gravadas, mas ninguém está sendo avisado.`,
    // The dropped alerts: what happened, why and where they are.
    dropped: (what: string, reason: string, where: string) => `${what}: ${reason}. ${where}`,
    droppedOne: (when: string) => `1 alerta não foi enviado, às ${when}`,
    droppedMany: (n: number, since: string, last: string) =>
      `${n} alertas não foram enviados ${since}, o último às ${last}`,
    overLimit: (n: number, limit: number) =>
      `${n === 1 ? 'passou' : 'passaram'} do teto de ${limit} por hora`,
    queueFull: 'a fila de envio encheu',
    overLimitAndQueueFull: (over: number, limit: number, full: number) =>
      `${over} ${over === 1 ? 'passou' : 'passaram'} do teto de ${limit} por hora, e ${full} não ${full === 1 ? 'coube' : 'couberam'} na fila de envio`,
    droppedWhere: (n: number) =>
      `${n === 1 ? 'Ele está gravado' : 'Eles estão gravados'} em Detecções, no filtro só alertas.`,
  },

  // The line below Cameras and Diagnostics: how fresh the numbers are.
  healthFooter: {
    noAnswer: (since: string) => `Sem resposta do servidor desde ${since}`,
    dataFrom: (when: string) => `os dados na tela são de ${when}`,
    retrying: (seconds: number) => `tentando de novo a cada ${seconds}s`,
    updated: (seconds: number) => `Atualizado a cada ${seconds}s`,
    lastRead: (when: string) => `última leitura às ${when}`,
  },

  // The Diagnostics cards, "Este navegador" and "Este servidor".
  diagnosticsCard: {
    copy: 'copiar',
    copied: 'copiado',
    copyFailed: 'não deu para copiar',
  },

  // The "Este navegador" card (lib/browser.ts).
  browserInfo: {
    yes: 'sim',
    no: 'não',
    unknown: 'desconhecido',
    identity: 'Identidade',
    browser: 'navegador',
    system: 'sistema',
    device: 'aparelho',
    noModelHttp: 'indisponível (http)',
    noModel: 'o navegador não informa',
    runningIn: 'rodando em',
    webview: 'WebView de outro app',
    installed: 'app instalado (PWA)',
    browserTab: 'aba do navegador',
    screen: 'Tela',
    pageArea: 'área da página',
    visibleArea: 'área visível',
    pixelDensity: 'densidade de pixels',
    orientation: 'orientação',
    textScale: 'escala do texto',
    touch: 'toque',
    systemTheme: 'tema do sistema',
    light: 'claro',
    dark: 'escuro',
    animations: 'animações',
    reduced: 'reduzidas',
    video: 'Vídeo',
    environment: 'Ambiente',
    secure: 'endereço seguro (https)',
    localStorage: 'armazenamento local',
    blocked: 'bloqueado',
    timezone: 'fuso',
    language: 'idioma',
    memory: 'memória',
    cores: 'núcleos',
    network: 'rede',
    saveData: ', economia de dados',
    clock: 'relógio do aparelho',
    clockSame: 'igual ao do servidor',
    clockAhead: (by: string) => `${by} adiantado`,
    clockBehind: (by: string) => `${by} atrasado`,
  },

  // The "Este servidor" card (lib/server-diagnostics.ts).
  serverInfo: {
    machine: 'Máquina',
    board: 'placa',
    processor: 'processador',
    kernel: 'kernel',
    cores: 'núcleos',
    allowedCores: (n: string) => ` (o container pode usar ${n})`,
    load: 'carga (1, 5, 15 min)',
    temperature: 'temperatura',
    temperatureOf: (sensor: string) => `temperatura (${sensor})`,
    cpuFrequency: 'frequência da CPU',
    governor: 'política de frequência',
    // An amount out of its total: "300 MB de 1 GB".
    of: (part: string, whole: string) => `${part} de ${whole}`,
    process: 'Processo do dwnvr',
    cpu: 'CPU',
    cpuUsage: (percent: string, when: string) => `${percent}% da máquina (${when})`,
    cpuLast: (time: string) => `últimos ${time}`,
    cpuAverage: 'média desde que subiu',
    processMemory: 'memória',
    ofLimit: (used: string, limit: string) => `${used} de ${limit} do limite`,
    goroutines: 'goroutines',
    openFiles: 'arquivos abertos',
    userAndGroup: 'usuário e grupo',
    binary: 'binário',
    memory: 'Memória',
    availableMemory: 'memória disponível',
    swapUsed: 'swap usada',
    swap: 'swap',
    noSwap: 'nenhuma',
    containerLimit: 'limite do container',
    oomKills: 'processos encerrados por falta de memória (OOM kill)',
    oomKillsSinceBoot: (n: number) => `${n || 'nenhum'} desde que a máquina ligou`,
    pressure: 'Pressão (último minuto)',
    waiting: {
      cpu: 'esperando CPU',
      memory: 'esperando memória',
      io: 'esperando disco',
    },
    ofTheTime: (percent: string) => `${percent}% do tempo`,
    storage: 'Armazenamento',
    path: 'caminho',
    fileSystem: 'sistema de arquivos',
    device: 'dispositivo',
    mountedAs: 'montado como',
    readOnly: 'SOMENTE LEITURA',
    readWrite: 'leitura e escrita',
    writeTest: 'teste de escrita',
    writeOk: (ms: string) => `ok em ${ms} ms`,
    writeFailed: 'falhou',
    responds: 'responde',
    respondsIn: (ms: string) => `sim, em ${ms} ms`,
    noResponse: (error: string) => `não: ${error}`,
    version: 'versão',
    address: 'endereço',
    detector: 'Detector de objetos',
    model: 'modelo',
    modelInput: (model: string, size: string) => `${model}, entrada ${size}`,
    threads: 'threads',
    email: 'E-mail',
    status: 'situação',
    emailOff: (error: string) => `desligado: ${error}`,
    server: 'servidor',
    security: 'segurança',
    directTls: 'TLS direto',
    noTls: 'sem TLS',
    sender: 'remetente',
    alerts: (notifier: string) => `Alertas ${notifier}`,
    sent: 'enviados',
    failures: 'falhas',
    lastSend: 'último envio',
    noneYet: 'nenhum ainda',
    sendFailed: (at: string, error: string) => `falhou em ${at}: ${error}`,
    sendOk: (at: string) => `ok em ${at}`,
    collectedAt: (when: string) => `Coletado em ${when}`,
  },

  // The test of the smtp section, inside the "Este servidor" card.
  emailTest: {
    title: 'Testar o e-mail',
    placeholder: 'fulano@exemplo.com',
    destination: 'para onde vai o e-mail de teste',
    send: 'enviar',
    sending: 'enviando…',
    sent: (to: string) => `Enviado para ${to}. Confira a caixa de entrada e o spam.`,
  },

  diagnostics: {
    // The camera table. The label has to fit in one word: `help` says what the
    // column measures.
    columns: {
      camera: 'câmera',
      cameraHelp:
        'Nome da câmera. O ponto mostra o estado: verde gravando, vermelho parada ou desconectada. O horário ao lado é o do último segmento gravado.',
      bitrate: 'taxa',
      bitrateHelp: 'Taxa de bits que está chegando da câmera agora, medida no fluxo gravado.',
      disk: 'disco',
      diskHelp:
        'Espaço que as gravações desta câmera ocupam hoje, somando todos os dias em disco, e a cota configurada para ela.',
      retained: 'retido',
      fit: 'cabem',
      reconnects: 'reconex.',
      reconnectsHelp:
        'Quantas vezes o dwnvr precisou reabrir a conexão desde o início da contagem: a subida do dwnvr, ou o último zerar. Número alto indica enlace instável com a câmera.',
    },
    since: (day: string) => `Desde ${day}`,
    sinceWithGap: (day: string, gap: string) => `Desde ${day}. ${gap} sem gravar.`,
    sort: 'ordenar',
    sortBy: (column: string) => `ordenar por ${column}`,
    notRecording: 'não grava',
    audio: 'áudio',
    // Goes between the usage and the quota, each with its own markup.
    of: 'de',
    recorded: (time: string) => `${time} grav.`,
    noData: 'sem dados ainda',

    appUptime: 'dwnvr no ar há',
    machineUptime: 'máquina há',
    serverTime: 'horário do servidor',
    disk: 'Disco',
    diskFree: (free: string, total: string) => `${free} livres de ${total}`,
    diskBar:
      'azul: gravações do dwnvr; amarelo: gravações de câmeras removidas; cinza: outros dados',
    orphansHint: 'Gravações de câmeras removidas. A retenção não as apaga; apague em Câmeras.',
    orphans: (size: string) => `câmeras removidas: ${size}`,
    others: (size: string) => `outros: ${size}`,
    minFree: (size: string) => `mínimo livre: ${size}`,
    connected: 'conectadas',
    totalBitrate: 'taxa somada',
    perDay: 'por dia',

    notices: 'Avisos',
    countedSince: (when: string) => `reconexões contadas desde ${when}`,
    resetHint: 'Zera a contagem de reconexões de todas as câmeras',
    reset: 'zerar reconexões',
    resetFailed: (error: string) => `Não foi possível zerar as reconexões: ${error}`,
    noProblem: 'Nenhum problema detectado.',
    resetTitle: 'Zerar a contagem de reconexões?',
    resetConfirm: 'zerar',
    // Around the column name, in bold.
    resetExplainBefore: 'Vale para todas as câmeras: a coluna ',
    resetExplainAfter:
      ' volta a zero e a contagem recomeça agora. Nenhuma conexão cai. Não tem como desfazer.',

    // Object recognition: the funnel, with what became of each motion mark.
    recognition: 'Reconhecimento de objetos',
    sinceStart: (ago: string) => `desde que o dwnvr subiu, há ${ago}`,
    queueHint: (perCamera: number) =>
      `marcas esperando a vez agora, e o teto: ${perCamera} por câmera com detecção ligada`,
    queue: (length: number, cap: number) => `fila ${length}/${cap}`,
    peakHint: 'o maior tamanho que a fila já teve desde que o dwnvr subiu',
    peak: (n: number) => `pico ${n}`,
    funnelHint: 'o que aconteceu com cada marca de movimento',
    outcomes: {
      dropped: 'descartada: fila da câmera cheia',
      inferred: 'olhou, nada novo',
      object: 'achou objeto',
      waiting: 'em andamento',
      waitingHelp:
        'Marcas que ainda não têm resultado: esperando o melhor quadro (até 3 s), esperando a vez na fila, ou em análise agora. O chip da fila e as bolinhas da tabela contam só as que esperam a vez.',
      lost: 'não analisadas',
    },
    // Each one comes right after its number, in bold.
    motionMarks: 'marcas de movimento',
    becameObject: 'viraram objeto na timeline',
    inferenceBefore: 'analisar leva ',
    inferenceAfter: ' por marca',
    queueWait: 'espera de cada marca na fila ',
    unanalyzed: (n: number) => `das ${n} não analisadas:`,
    noVideo: 'sem vídeo inteiro para mandar, logo depois de conectar',
    corrupted: 'vídeo corrompido vindo da câmera',
    detectorSilent: 'o detector não respondeu',
    noMarks: 'nenhuma marca de movimento desde que o dwnvr subiu',

    detectionColumns: {
      inferences: 'olhadas',
      inferencesHelp:
        'Marcas de movimento desta câmera que o detector olhou, desde que o dwnvr subiu.',
      object: 'com objeto',
      objectHelp: 'Destas, quantas viraram marca de pessoa, veículo ou animal na timeline.',
      hitRate: 'acerto',
      hitRateHelp:
        'A fatia das olhadas que achou algo. Perto de 100% costuma ser cena parada com objeto fixo no quadro, e não qualidade.',
      dropped: 'descartadas',
      droppedHelp:
        'Marcas que chegaram com esta câmera já com o limite dela esperando na fila. Foram descartadas: não vão ao detector nem depois, e ficam só como movimento na timeline. É o freio que impede uma câmera agitada de tomar a vez das outras - ela só perde o que é dela.',
      lost: 'perdidas',
      lostHelp:
        'Marcas que ficaram sem resposta: sem vídeo inteiro para mandar, vídeo corrompido vindo da câmera, ou o detector que não respondeu.',
      queue: 'na fila',
      queueHelp: (n: number) =>
        `Os lugares desta câmera na fila: até ${n} marcas esperando a vez (cinza). Com os ${n} ocupados (âmbar), a próxima marca desta câmera é descartada e fica só como movimento na timeline. O ponto azul, à parte, é a câmera cuja imagem o detector está processando agora - essa marca já saiu da fila.`,
    },
    turnOn: 'ligar',
    busyHint: 'o detector está processando uma imagem desta câmera agora',
    slotsTaken: (taken: number, total: number) => `${taken} de ${total} lugares ocupados`,
    detectionOff: 'detecção de movimento desligada',
    slotFree: 'lugar livre',
    slotWaiting: 'esperando a vez',
    slotsFull: 'lugares cheios: a próxima é descartada',
    processing: 'imagem sendo processada pelo detector',

    thisBrowser: 'Este navegador',
    thisServer: 'Este servidor',
    // The first line of the text that "copiar" carries.
    browserReport: (version: string) => `dwnvr ${version} - diagnóstico do navegador`,
    serverReport: (version: string) => `dwnvr ${version} - diagnóstico do servidor`,
    log: 'Últimos avisos e erros do log',
    logCount: (shown: number, total: number) => `${shown} de ${total}`,
    logEmpty: 'Nenhum desde que o dwnvr subiu.',
    serverFailed: (error: string) => `Não deu para ler o servidor: ${error}`,

    compiledAt: (when: string) => `compilado em ${when}`,
    newVersion: (version: string) => `${version} disponível`,
    sourceCode: 'Código no GitHub',
    releaseNotes: 'Notas de versão',
    reportProblem: 'Reportar problema',
  },

  users: {
    loadFailed: (error: string) => `Não deu para ler os usuários: ${error}`,
    // With authentication off, around the settings to write and their file.
    noAuthBefore:
      'A autenticação está desligada, e sem ela não há usuários: quem alcança o dwnvr entra direto. Para ligar, defina ',
    noAuthAnd: ' e ',
    noAuthIn: ' no ',
    noAuthAfter:
      ' e reinicie o dwnvr. Essa é a sua conta, a de administrador; as outras pessoas você cria aqui.',
    add: '+ Novo usuário',
    you: 'você',
    fromYaml: 'do dwnvr.yaml',
    lastAccess: 'último acesso',
    activeSince: 'ativo desde',
    noAccess: 'nenhum acesso registrado',
    linkExpiresIn: (time: string) => `link vence em ${time}`,
    linkExpired: 'link vencido',
    options: (name: string) => `opções de ${name}`,
    passwordReset: 'Redefinir senha',
    newLink: 'Gerar link novo',
    changeEmail: 'Alterar o e-mail',
    addEmail: 'Cadastrar o e-mail',
    removePhoto: 'Remover a foto',
    remove: 'Remover',
    empty: 'Ninguém além de você ainda. Crie uma pessoa para mandar o link.',

    // The link just generated.
    linkOf: (name: string) => `Link de ${name}`,
    expiresIn: (time: string) => `vence em ${time}`,
    expired: 'vencido',
    linkHint: (name: string) =>
      `Mande para ${name} abrir agora: vale uma vez só, e não aparece de novo depois que você sair desta tela.`,
    copy: 'Copiar',
    copied: 'copiado',
    copyFailed: 'não deu para copiar',
    share: 'Compartilhar',
    shareText: (name: string) => `Link para ${name} definir a senha no dwnvr`,
    sendByEmail: 'Enviar por e-mail',
    sending: 'enviando…',
    sentTo: (address: string) => `enviado para ${address}`,

    noDelivery:
      'O envio de e-mail não está configurado neste dwnvr: o link não vai por e-mail, só copiado.',
    newTitle: 'Novo usuário',
    name: 'Nome, como aparece na tela',
    namePlaceholder: 'João Silva',
    username: 'Usuário, para entrar: letras minúsculas, números, ponto, _ e -',
    usernamePlaceholder: 'joao.silva',
    emailAndLink: 'E-mail, para entrar e receber o link (opcional)',
    email: 'E-mail, para entrar (opcional)',
    emailPlaceholder: 'joao@exemplo.com',
    explain: (minutes: number) =>
      `O dwnvr gera um link que vale ${minutes} minutos, para a pessoa definir a própria senha. Ela vê o ao vivo, as gravações e as detecções; o cadastro de câmeras, os usuários e o diagnóstico do servidor ficam só com você.`,
    creating: 'criando…',
    create: 'criar e gerar o link',

    emailOf: (name: string) => `E-mail de ${name}`,
    emailUseAndLink: 'Para entrar e receber o link de definir a senha',
    emailUse: 'Para entrar, no lugar do usuário',
    emailHint: (name: string) => `Vazio apaga o e-mail. A senha e o link de ${name} não mudam.`,
    saving: 'salvando…',
    save: 'salvar',

    resetTitle: (name: string) => `Redefinir a senha de ${name}?`,
    resetConfirm: 'redefinir senha',
    resetExplain: (name: string) =>
      `A senha atual de ${name} deixa de valer agora, e os aparelhos em que ela entrou saem na hora. O dwnvr gera um link novo, e ela volta a entrar definindo uma senha nova por ele.`,
    removePhotoTitle: (name: string) => `Remover a foto de ${name}?`,
    removePhotoConfirm: 'remover a foto',
    removePhotoExplain: (name: string) =>
      `A foto é apagada, e no lugar dela ficam as iniciais. ${name} pode pôr outra pela Minha conta.`,
    removeTitle: (name: string) => `Remover ${name}?`,
    removeConfirm: 'remover',
    // Around the username, in bold.
    removeExplainBefore: (name: string) =>
      `${name} sai na hora de todos os aparelhos, e o usuário `,
    removeExplainAfter: ' fica livre.',
  },

  account: {
    loadFailed: (error: string) => `Não deu para ler a sua conta: ${error}`,
    saving: 'salvando…',
    save: 'Salvar',
    changePhoto: 'Trocar a foto',
    addPhoto: 'Pôr uma foto',
    removePhoto: 'Remover a foto',
    // What the browser says when it can't shrink the chosen photo.
    photoUnreadable: 'este aparelho não abriu a imagem escolhida',
    photoTooBig: 'esta foto não coube no tamanho do avatar: tente outra',
    name: 'Nome',
    nameHint: 'Como você aparece na tela, para você e para quem administra.',
    namePlaceholder: 'João Silva',
    nameLabel: 'nome',
    nameSaved: 'nome salvo',
    theme: 'Tema',
    themeHint: 'Vale para este aparelho. O que fica sobre o vídeo é sempre escuro.',
    themes: {
      system: 'Sistema',
      light: 'Claro',
      'light-dim': 'Pouco claro',
      dark: 'Escuro',
      'dark-dim': 'Pouco escuro',
    },
    passwordChange: 'Trocar senha',
    // Around the file and the setting where the owner's password lives.
    ownerPasswordBefore: 'A senha do administrador fica no ',
    ownerPasswordAfter: ', e se troca lá.',
    passwordCurrent: 'senha atual',
    newPassword: (min: number) => `senha nova, com ${min} caracteres ou mais`,
    passwordRepeat: 'repita a senha nova',
    passwordsDiffer: 'a senha nova e a repetida não são iguais',
    changing: 'trocando…',
    passwordChanged: 'Senha trocada. Os outros aparelhos em que você entrou vão pedir a nova.',
    otherDevices: 'Os outros aparelhos em que você entrou vão pedir a senha nova.',
  },

  // The screen an invite link opens.
  invite: {
    // Around the person's name, in bold.
    helloBefore: 'Olá, ',
    helloAfter: '. Defina a sua senha para entrar.',
    username: 'Seu usuário, para entrar das próximas vezes',
    newPassword: (min: number) => `Senha nova, com ${min} caracteres ou mais`,
    passwordPlaceholder: 'senha nova',
    passwordRepeat: 'repita a senha nova',
    passwordsDiffer: 'a senha e a repetida não são iguais',
    saving: 'salvando…',
    passwordSet: 'Definir a senha e entrar',
    validUntil: (time: string) => `Este link vale uma vez só, até as ${time}.`,
    invalid: 'Este link venceu ou já foi usado.',
    invalidHint:
      'Peça outro link a quem administra este dwnvr. Se você já definiu a senha, é só entrar.',
    goToSignIn: 'Ir para a tela de entrar',
    checkFailed: (error: string) => `Não deu para conferir o link: ${error}`,
    checking: 'conferindo o link…',
  },
};

export type Catalog = typeof ptBR;

export default ptBR;
