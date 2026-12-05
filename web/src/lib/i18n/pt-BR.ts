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
