# Tela de configuração global

**Status (25/12/2026): decisões tomadas e a tela implementada; faltam o
formulário de câmera (decisão 5) e o SMTP (decisão 4), cada um no seu PR.** O estudo de base é o
[TODO_tela-de-configuracao-global.md](../TODO_tela-de-configuracao-global.md),
de 07/10/2026. Onde os dois divergem, vale a seção
[As decisões](#as-decisões).

## O que é

Uma tela, só do admin, para mudar o que hoje só se muda no `dwnvr.yaml`, sem
editar arquivo e sem reiniciar.

## O que o estudo de 07/10 decidiu

- **O critério das quatro perguntas**, que vale para qualquer campo: errar o
  valor derruba a gravação ou obriga a mexer no compose junto? É escolha de
  uso, que se muda olhando o efeito? É número medido de um `params.go`?
  Vale sem reiniciar?
- **Entram** o `storage.minFreeMB`, o `defaults.maxDays`, o `defaults.detect`,
  o `defaults.detectSensitivity` e o `DETECT_THREADS` do `dwnvr-detect`.
  **Ficam de fora** a ligação entre containers (`server.listen`, `go2rtc.*`,
  `storage.root`, `detector.url`), o que depende de cada câmera (cota, áudio,
  duração do segmento, tolerância de travamento, mecanismo da detecção), a
  senha do dono e os números medidos.
- **O valor da tela mora num arquivo próprio**, gravado por ela ao lado do
  `cameras.json`, e sai do `dwnvr.yaml`: o dwnvr nunca reescreve o yaml, para
  não apagar os comentários de quem o escreveu.
- **Conclusão: "não agora"**, porque a herança dos defaults era a parte cara.

## O que mudou desde então

- **A herança entrou** no PR #47, em 22/10/2026: salvar a câmera não grava mais
  nela o default que ela não tinha (`config.TiraDefaultsNovos`). O bloqueio
  principal caiu. Ficou o que é do formulário: ele não mostra o que é herdado e
  o que é próprio, e não consegue fixar numa câmera um valor igual ao default
  de hoje.
- **Seções novas no `dwnvr.yaml`**, que o estudo não avaliou: `smtp`,
  `alerts.email.to`, `server.publicUrl`, `server.loginAttemptsPerMinute` e
  `server.trustedProxies`.
- **Campos que este plano cria:** o idioma padrão da instância, na Etapa 5
  ([i18n](i18n.md)), e, se a Etapa 4 ([paleta](paleta.md)) quiser, a paleta.

## Primeira leitura dos campos novos

De 10/11/2026, antes da revisão. O que vale está em
[As decisões](#as-decisões).

| Campo | Leitura | Por quê |
| --- | --- | --- |
| `alerts.email.to` | entra | É escolha de uso, muda com quem mora na casa, e errar não para a gravação |
| `smtp.*` | entra | Errar não para a gravação, e o e-mail de teste do Diagnóstico mostra o efeito na hora. A senha é só de escrita: a tela nunca a devolve |
| `server.publicUrl` | entra | Só monta o botão do e-mail de alerta, que abre a gravação no instante |
| `server.loginAttemptsPerMinute` | a ver | Errar não para a gravação, mas é um número de segurança |
| `server.trustedProxies` | fica | Confiar de menos faz o limite do login tratar todo mundo como o proxy, e uma pessoa trava as outras; confiar demais deixa qualquer um forjar o endereço. E depende de como o proxy foi montado, fora da tela |

## As decisões

Tomadas pelo mantenedor em 25/12/2026, com cada campo conferido no código da
v0.18.1.

### 1. Os campos

| Campo | Decisão | Por quê |
| --- | --- | --- |
| `defaults.detect`, `defaults.detectSensitivity` | entra | Muda sem reconectar a câmera, e vale para toda câmera que não tem valor próprio |
| `defaults.maxDays`, `storage.minFreeMB` | entra, com confirmação | A retenção relê os dois a cada passada, de 1 min. Um valor errado apaga gravação sem volta: ver a decisão 3 |
| `language`, `server.publicUrl`, `alerts.email.to` | entra | São escolhas de uso. O notificador de e-mail copia os três uma vez, quando a primeira câmera liga o alerta: precisa passar a lê-los de novo |
| `smtp.*` | entra, num PR separado | Errar não para a gravação, e o teste de e-mail mostra o efeito na hora. O remetente é montado no boot e precisa ser refeito ao salvar |
| `server.loginAttemptsPerMinute` | fica no `dwnvr.yaml` | É proteção, e ninguém a ajusta olhando o efeito |
| `server.trustedProxies` | fica no `dwnvr.yaml` | Depende de como o proxy foi montado, fora da tela |
| `DETECT_THREADS` | fica no `.env`, ao contrário do estudo | O `auto` já usa metade dos núcleos, até 4, e respeita o limite de CPU do container. Na tela, exigiria mudar o `POST /detect` e reiniciar o `dwnvr-detect` |

O resto fica de fora, pelos motivos do estudo.

### 2. O arquivo da tela e o `dwnvr.yaml`

- A tela grava num `settings.json`, ao lado do `cameras.json`, **só o que foi
  mudado nela**. A precedência é `settings.json`, depois `dwnvr.yaml`, depois o
  padrão do código, campo a campo. A exceção é o `smtp`, que vai inteiro: com o
  servidor vindo da tela e a senha vindo do yaml, a decisão 4 seria contornada.
- Os campos continuam no `dwnvr.yaml`, ao contrário do estudo: quem só atualiza
  não precisa fazer nada, e não há valor a migrar na primeira subida.
- Para a tela não esconder um valor que o yaml contradiz, cada campo diz de
  onde veio, e o que foi mudado nela tem "voltar ao do arquivo", que apaga o
  campo do `settings.json`.

### 3. Os campos que apagam gravação

- Antes de salvar um `defaults.maxDays` ou um `storage.minFreeMB` que apagaria
  gravação, a tela diz o que sairia (quantos dias, de quantas câmeras) e pede
  confirmação. Quem calcula é o servidor, pelo índice.
- O `minFreeMB` ganha um teto na tela: um quarto do disco
  (`MinFreeDiskShare`). No `dwnvr.yaml` ele continua sem teto.

### 4. A senha do SMTP

- É só de escrita: a API diz se há uma, e nunca a devolve.
- Mudar o servidor, a porta, a segurança ou o usuário exige digitá-la de novo.
  Sem isso, um administrador apontaria o envio para um servidor dele e
  receberia a senha guardada.
- O `settings.json` guarda a senha, e por isso é gravado com `0600`.

### 5. O formulário de câmera

Só em `detect` e `detectSensitivity`, o formulário passa a mostrar "padrão (N)"
como uma opção à parte: dá para ver o que é herdado, voltar a herdar e fixar na
câmera um valor igual ao padrão de hoje. O `GET /api/cameras` passa a devolver o
valor próprio separado do resolvido, e o formulário a enviar só o que é próprio.

Isso também fecha uma brecha da primeira parte: um formulário aberto antes de o
padrão mudar em outra aba envia o padrão antigo, que vira um valor próprio da
câmera.

### 6. O desenho da tela

Escolhido num mock com três variantes:

- **Uma lista de valores**, em grupos. Cada linha mostra o valor em uso e de
  onde ele veio, e abre uma folha para editar, como em Câmeras. Cabe quase
  inteira na tela do celular, e nada muda sem querer.
- **A entrada é um ícone no topo**, que só o administrador vê. O menu do avatar
  não existe em instalação sem login, e uma sétima aba apertaria a barra do
  celular.

## Depende de

- **Da conversão**: os campos e o arquivo nascem em en-US.
- **Do i18n**: a tela nasce nos dois idiomas, e o idioma padrão entra nela.
