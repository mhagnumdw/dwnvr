# dwnvr <!-- omit in toc -->

[English](README.md) · **Português (Brasil)**

[![CI](https://github.com/mhagnumdw/dwnvr/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/mhagnumdw/dwnvr/actions/workflows/ci.yml)
[![Cobertura](https://codecov.io/gh/mhagnumdw/dwnvr/graph/badge.svg)](https://app.codecov.io/gh/mhagnumdw/dwnvr)
[![CodeQL](https://github.com/mhagnumdw/dwnvr/actions/workflows/github-code-scanning/codeql/badge.svg?branch=main)](https://github.com/mhagnumdw/dwnvr/actions/workflows/github-code-scanning/codeql)
[![Dependabot](https://github.com/mhagnumdw/dwnvr/actions/workflows/dependabot/dependabot-updates/badge.svg)](https://github.com/mhagnumdw/dwnvr/actions/workflows/dependabot/dependabot-updates)
[![Release](https://img.shields.io/github/v/release/mhagnumdw/dwnvr)](https://github.com/mhagnumdw/dwnvr/releases)
![Plataformas](https://img.shields.io/badge/linux-amd64%20%7C%20arm64-blue)
[![Go](https://img.shields.io/github/go-mod/go-version/mhagnumdw/dwnvr)](go.mod)

![Logo](web/public/favicon.svg)

NVR de gravação contínua **projetado com foco em hardware extremamente
limitado**. Ele não é feito para um hardware específico.

O dwnvr vem sendo testado durante todo o seu desenvolvimento em um Orange Pi
Zero 3 (4 cores Cortex-A53, 1,5 GB RAM), gravando 9 câmeras Yoosee 24/7.

**Sem transcodificação de vídeo. Sem banco de dados. Sem decodificar vídeo para
achar movimento.**

Medido nesse Orange Pi Zero 3 com as 9 câmeras gravando simultaneamente:

| | CPU | RAM |
| --- | --- | --- |
| dwnvr | **5% de 1 core** (1% dos 4) | **18 MB** |
| go2rtc | 10% de 1 core | 89 MB |

Com o [detector de objetos](#detecção-de-movimento-e-de-objetos) ligado, que é opcional, nas 9
câmeras e no nível de sensibilidade 5, o mais alto:

| | CPU | RAM |
| --- | --- | --- |
| dwnvr | 5% de 1 core | 29 MB |
| go2rtc | 9% de 1 core | 80 MB |
| dwnvr-detect | 157% de 1 core (39% dos 4) | 229 MB, com picos de 246 MB |

Com a detecção desligada, o dwnvr custa o mesmo que uma versão sem ela.

> **ATENÇÃO:** esse projeto é totalmente vibe codado e é meu primeiro projeto assim. Além de querer resolver uma necessidade minha, que eu acho que é de várias outras pessoas, eu queria saber como seria a experiência de desenvolver totalmente nesse estilo.
>
> Embora seja vibe codado, o projeto já nasceu desde o início com foco em extrema performance, baixíssimo consumo de CPU e memória, tempo de resposta ultra rápido, uma UI super rápida, leve, reativa e responsiva com excelente usabilidade para mobile (browser) e desktop (browser). Parte disso era uma necessidade em razão do hardware real que usei e uso, que é um Orange Pi Zero 3 e tudo isso se constata nos testes que faço e no meu uso no dia a dia. Testei diversas outras opções e nenhuma passou perto dos resultados que tenho, fora outros problemas/chatices diversas.

- [O que você precisa](#o-que-você-precisa)
- [Experimentar em poucos minutos](#experimentar-em-poucos-minutos)
- [Instalar de verdade](#instalar-de-verdade)
- [Detecção de movimento e de objetos](#detecção-de-movimento-e-de-objetos)
- [Atualizar](#atualizar)
- [Acesso remoto](#acesso-remoto)
- [HTTPS](#https)
- [A tela como app, no celular e no computador](#a-tela-como-app-no-celular-e-no-computador)
- [Casos específicos](#casos-específicos)
- [Como funciona](#como-funciona)
- [Configuração](#configuração)
- [Documentação](#documentação)
- [Desenvolvimento](#desenvolvimento)
  - [Subir a partir do código](#subir-a-partir-do-código)
  - [Tecnologias](#tecnologias)
  - [Estrutura do projeto](#estrutura-do-projeto)
  - [Build](#build)
  - [Testes](#testes)
  - [Lint](#lint)
  - [Release](#release)

## O que você precisa

- Linux em **amd64** ou **arm64** (Orange Pi, Raspberry Pi, um PC qualquer);
- **Docker com Compose v2**, ou Podman.

Só isso. Nada é compilado nem instalado na sua máquina: o dwnvr já vem pronto
para rodar. E nem câmera é preciso para experimentar, porque o teste rápido
traz oito câmeras de teste.

## Experimentar em poucos minutos

> Se você já quer instalar para valer, com as suas câmeras, pule para
[instalar de verdade](#instalar-de-verdade).

Sobe o dwnvr com oito câmeras de teste: cinco sintéticas, desenhadas pelo
ffmpeg, e três streams públicos da internet, com imagem de rua de verdade. Tudo
fica dentro do diretório do clone, e apagá-lo desfaz tudo.

```sh
git clone https://github.com/mhagnumdw/dwnvr && cd dwnvr

# Precisam existir antes: se o Docker os criar, eles nascem de root e o
# container - que não roda como root - não consegue escrever dentro deles.
mkdir -p config/dwnvr config/go2rtc storage

# A configuração do dwnvr e a do go2rtc, com as câmeras de teste.
cp dwnvr.example.yaml  config/dwnvr/dwnvr.yaml
cp go2rtc.example.yaml config/go2rtc/go2rtc.yaml

# O container grava com o seu usuário, para os arquivos serem seus no disco,
# e no fuso da sua máquina, para a timeline virar o dia na hora certa.
printf 'DWNVR_UID=%s\nDWNVR_GID=%s\nTZ=%s\n' \
  "$(id -u)" "$(id -g)" "$(timedatectl show -p Timezone --value)" > .env

docker compose up
```

> Com [Podman](#com-podman-) no lugar do Docker, o último comando é
`PODMAN_USERNS=keep-id podman-compose --in-pod false up`.

Quando o log disser `dwnvr is up`, abra <http://localhost:8080>:

1. na aba **Câmeras**, clique na `cam_teste1`, que aparece em *Disponíveis no
   go2rtc* junto com as outras sete - a `cam_teste5` tem áudio, e a
   `traffic`, a `roadcam` e a `accident` são imagem de rua de verdade;
2. a aba **Ao vivo** já mostra a câmera;
3. em ~30s o primeiro trecho fecha e aparece na aba **Gravações**.

Não há tela de login: ela fica desligada até você definir usuário e senha. Isso
é proposital, para o teste rápido não travar numa senha, e vale só para ele: na
[instalação de verdade](#instalar-de-verdade), ligar o login é um dos passos.
Enquanto ele estiver desligado, o dwnvr avisa no log.

> Não há aba **Detecções** porque o teste rápido não sobe o detector de objetos,
> e é ele que traz essa aba. Para ligar a detecção, veja
> [detecção de movimento e de objetos](#detecção-de-movimento-e-de-objetos).

Para desfazer tudo:

```sh
docker compose down
rm -rf config storage .env
```

> Com [Podman](#com-podman-) no lugar do Docker, o primeiro comando é
`podman-compose --in-pod false down`.

## Instalar de verdade

É o mesmo `docker-compose.yml` do teste rápido, sem editar uma linha dele: o que
muda é o `.env`, que diz onde as coisas moram no disco. Por isso o `git pull`
da atualização nunca conflita com a sua instalação.

### 1. O código <!-- omit in toc -->

```sh
git clone https://github.com/mhagnumdw/dwnvr && cd dwnvr
```

O clone pode ficar onde você quiser: ele guarda só o `docker-compose.yml` e o
`.env`. A configuração e as gravações moram no diretório do próximo passo. Se
você já clonou para o teste rápido, desfaça o teste e use o mesmo clone.

### 2. Os diretórios <!-- omit in toc -->

Supondo um disco em `/mnt/storage` - troque pelo seu na primeira linha do bloco
de comandos, rodado dentro do clone:

```sh
# O diretório da instalação, no seu disco
DWNVR_DIR=/mnt/storage/dwnvr

sudo mkdir -p "$DWNVR_DIR"/{config/dwnvr,config/go2rtc,recordings}
sudo chown -R "$(id -u):$(id -g)" "$DWNVR_DIR"

cp dwnvr.example.yaml  "$DWNVR_DIR/config/dwnvr/dwnvr.yaml"
cp go2rtc.example.yaml "$DWNVR_DIR/config/go2rtc/go2rtc.yaml"

# A senha de login do dwnvr e as senhas das câmeras vão ficar nestes arquivos
# do jeito que você as escrever: só o seu usuário lê e escreve neles, nem o
# seu grupo nem os outros.
chmod 600 "$DWNVR_DIR/config/dwnvr/dwnvr.yaml"
chmod 600 "$DWNVR_DIR/config/go2rtc/go2rtc.yaml"
```

Ficará assim:

```text
No Host                                                            No Container
/mnt/storage/dwnvr/
├── config/
│   ├── dwnvr/       dwnvr.yaml, cameras.json, .session-secret  →  /etc/dwnvr
│   └── go2rtc/      go2rtc.yaml: as suas câmeras, com senha    →  /config
└── recordings/      as gravações                               →  /storage
```

Crie-os **antes** de subir, pelo mesmo motivo do teste rápido. Cada serviço
tem a sua subpasta em `config/` de propósito: cada container enxerga só a
própria. As URLs RTSP, com usuário e senha, não ficam visíveis para o dwnvr, e
o segredo de sessão e a senha de login do dwnvr não ficam visíveis para o
go2rtc.

O `chmod 600` não tira o acesso dos containers: o dwnvr roda com o seu
usuário, o do `DWNVR_UID` do passo 3, e o go2rtc roda como root no Docker e
com o seu usuário no Podman. Quando a interface web do go2rtc salva o
`go2rtc.yaml`, a permissão continua a mesma. Se você instalou antes de estes
`chmod` entrarem aqui, rode os dois agora.

### 3. O `.env` <!-- omit in toc -->

Ao lado do `docker-compose.yml`, no mesmo terminal do passo anterior, que já
tem o `DWNVR_DIR`:

```sh
cat > .env <<EOF
# Onde as coisas moram no host
DWNVR_CONFIG_DIR=$DWNVR_DIR/config/dwnvr
DWNVR_STORAGE_DIR=$DWNVR_DIR/recordings
GO2RTC_CONFIG_DIR=$DWNVR_DIR/config/go2rtc

# O usuário com que o container grava
DWNVR_UID=$(id -u)
DWNVR_GID=$(id -g)

# O fuso da sua máquina, como America/Fortaleza
TZ=$(timedatectl show -p Timezone --value)
EOF

# Confira como ficou
cat .env
```

`DWNVR_UID` e `DWNVR_GID` errados fazem a tela de cadastro falhar ao gravar o
`cameras.json`. O `TZ` decide a que dia cada gravação pertence: errado, a
virada de dia da timeline cai no horário errado.

### 4. As suas câmeras <!-- omit in toc -->

> **Antes:** o dwnvr lê o stream direto da câmera, e muita câmera vem com isso
> desligado. Ative o RTSP (ou ONVIF) na interface web ou no app da câmera.
> Ele costuma ter usuário e senha próprios. Se a sua câmera não tiver RTSP, o
> go2rtc aceita [outras fontes](https://github.com/AlexxIT/go2rtc#module-streams),
> como RTMP, HTTP e protocolos de fabricante.

No `go2rtc.yaml`, apague todas as câmeras de teste e coloque as suas. O bloco
comentado do arquivo traz exemplos: alta e baixa resolução, áudio, o formato
geral da URL RTSP. Depois de subir, elas aparecem sozinhas na aba **Câmeras**,
prontas para cadastrar.

Mexeu no arquivo com tudo já no ar - câmera nova, câmera removida ou só uma
URL trocada? O go2rtc só lê o `go2rtc.yaml` quando sobe, então ele precisa
reiniciar para a mudança valer. A aba **Câmeras** avisa quando percebe a
diferença e tem o botão para reiniciar; `docker compose restart go2rtc` faz o
mesmo. Enquanto isso, as câmeras param de gravar por alguns segundos.

### 5. O login <!-- omit in toc -->

Preencha `server.username` e `server.password` no `dwnvr.yaml`. Enquanto os
dois estiverem vazios, quem abrir a interface enxerga as gravações de todas as
câmeras.

Essa é a sua conta, a de administrador. As outras pessoas da casa você cria na
aba **Usuários**: o dwnvr gera um link que vale 10 minutos, e cada uma define a
própria senha por ele. Quem entra assim vê o ao vivo, as gravações e as
detecções; o cadastro de câmeras, os usuários e o diagnóstico do servidor
ficam só com você. Esqueceu a senha ou perdeu o celular: gere um link novo para
a pessoa, e a senha antiga para de valer na hora. Pelo avatar, no canto do
topo, cada um abre a **Minha conta**, onde troca o nome, a foto e, menos você,
a senha.

### 6. Subir <!-- omit in toc -->

```sh
docker compose up -d
```

> Com [Podman](#com-podman-) no lugar do Docker:
`PODMAN_USERNS=keep-id podman-compose --in-pod false up -d`.

Quando o `docker compose logs dwnvr` disser `dwnvr is up`, abra
`http://<ip-da-máquina>:8080` no navegador:

1. entre com o usuário e a senha do passo 5;
2. na aba **Câmeras**, clique numa câmera em *Disponíveis no go2rtc*;
3. ajuste nome, cota e o que mais quiser, e clique em **salvar** - ela começa a
   gravar na hora.

Repita o passo 2 para cada câmera.

## Detecção de movimento e de objetos

Opcional, e desligada por padrão. Os passos abaixo partem de uma
[instalação de verdade](#instalar-de-verdade) já no ar. São duas camadas:

- **Movimento** marca na timeline os instantes em que algo mexeu. Não precisa
  de nada além do dwnvr: ligue por câmera, na aba **Câmeras**. Quase não custa
  CPU, porque não decodifica vídeo.
- **Objetos** diz se aquele movimento era pessoa, veículo ou animal. Precisa do
  container `dwnvr-detect`, e custa CPU e RAM de verdade - veja a segunda
  tabela lá no topo.

> **O que esperar da precisão.** O dwnvr foi feito para hardware modesto, e
> toda a detecção roda na CPU, sem acelerador dedicado. Por isso ela não tem a
> precisão de um sistema com hardware especializado: a detecção de movimento,
> em especial, pode marcar o que não interessa e deixar passar algum evento.
> Mesmo assim, a detecção de objetos acerta muito, e impressiona pelo que
> entrega num hardware tão limitado. Usar hardware especializado, como NPU ou
> Coral, pode entrar no futuro.

### Ligar a detecção de movimento <!-- omit in toc -->

Ela é ligada câmera a câmera, e é requisito para o detector de objetos: ele só
olha as câmeras com a detecção de movimento ligada.

1. na aba **Câmeras**, clique em **editar** na câmera - ou ligue já no
   cadastro dela;
2. na aba **Detecção** do formulário, marque **Marcar movimento na timeline**;
3. escolha a **Sensibilidade**: quanto maior, mais movimento ela pega e mais
   marcas por hora ela gera - a tela mostra quantas. O padrão é o 5;
4. deixe o **Mecanismo** em *estatístico (recomendado)* e clique em **salvar**.

O resultado aparece alguns segundos depois na aba **Gravações**: uma faixa
âmbar na timeline marca os instantes de movimento. Com o detector de objetos,
a timeline ganha também o ícone de pessoa, veículo ou animal, e surge a aba
**Detecções**, com todas elas.

### Ligar o detector de objetos <!-- omit in toc -->

Na pasta do clone:

```sh
# O compose passa a subir o serviço dwnvr-detect junto
echo "COMPOSE_PROFILES=detect" >> .env
```

No `dwnvr.yaml`, descomente:

```yaml
detector:
  url: http://dwnvr-detect:8480
```

E suba de novo. O `restart` faz o dwnvr reler o `dwnvr.yaml`, caso ele já
estivesse no ar:

```sh
docker compose up -d && docker compose restart dwnvr
```

> Com [Podman](#com-podman-) no lugar do Docker:
>
> ```sh
> PODMAN_USERNS=keep-id podman-compose --in-pod false up -d \
>   && podman-compose --in-pod false restart dwnvr
> ```

O detector de objetos usa metade dos núcleos da máquina, até 4 threads, e
deixa a outra metade para a gravação. Para outro número, ponha no `.env`, como
por exemplo `DETECT_THREADS=2`, e rode o `up -d` de novo.

### Ligar o alerta <!-- omit in toc -->

Com o detector de objetos ligado, cada câmera pode avisar quando
detectar, por exemplo, uma pessoa no portão:

1. na aba **Câmeras**, clique em **editar** na câmera;
2. se quiser que o alerta valha só num pedaço da imagem, desenhe esse pedaço na
   aba **Áreas**;
3. na aba **Alerta**, marque **Avisar quando detectar**, escolha o que avisa
   (pessoa, veículo, animal) e onde (a imagem inteira ou só as áreas marcadas),
   e clique em **salvar**.

O alerta vai para o log do dwnvr e fica marcado na detecção: na aba
**Detecções**, o botão **só alertas** mostra só as que alertaram, com a área
em que o objeto caiu. Com a lista `alerts.email.to` e a seção `smtp` do
`dwnvr.yaml`, ele também chega por e-mail, com o quadro já com as caixas e as
áreas desenhadas e, com o `server.publicUrl`, um botão que abre a gravação no
instante do alerta (ver
[`docs/configuration.md`](docs/configuration.md#e-mail-alerts)); o bloco
**Para onde vai**, no fim da aba Alerta, diz se ele sai por e-mail e para
quem. E ele avisa do que a detecção marcar, que não é toda chegada: não é
alarme. Os limites estão em [`docs/detection.md`](docs/detection.md#the-alert).

## Atualizar

Atualiza o dwnvr para a última versão - e, junto, o `dwnvr-detect`, se
estiver ligado, e o go2rtc. O que mudou em cada versão está nas
[releases](https://github.com/mhagnumdw/dwnvr/releases) e no
[`CHANGELOG.md`](CHANGELOG.md). Na mesma pasta do clone:

```sh
git pull && docker compose up -d --pull always
```

> Com [Podman](#com-podman-) no lugar do Docker:
>
> ```sh
> git pull && PODMAN_USERNS=keep-id podman-compose --in-pod false up -d --pull-always
> ```

O `git pull` traz o `docker-compose.yml` novo, que aponta para as imagens da
versão dele; o `--pull always` baixa essas imagens e recria só os containers
que mudaram. A configuração e as gravações ficam onde estão: o `dwnvr.yaml` e
o `go2rtc.yaml` são seus e nenhuma atualização os reescreve. Para ver se chegou
opção nova, compare o seu `dwnvr.yaml` com o `dwnvr.example.yaml` do clone.

Se o pull falhar, o comando para aí e o que está no ar continua gravando.

Uma release que pede ação de quem atualiza diz isso no topo das notas, em
**Action required on upgrade**. Para a 1.0.0, os passos estão em
[`docs/upgrading.md`](docs/upgrading.md), em inglês.

Quando sai versão nova, a interface avisa com uma pílula `↑ vX.Y.Z` no topo,
que leva às releases. Quem pergunta é o navegador, direto ao GitHub, no máximo
uma vez a cada 12 horas: o servidor do dwnvr não sai para a internet, e numa
rede sem ela o aviso simplesmente não aparece.

**Fixar ou voltar uma versão.** A tag das imagens vem de `DWNVR_VERSION` no
`.env`, que passa por cima da versão escrita no compose. Para ficar numa
versão, ou voltar para uma anterior, ponha a tag dela no `.env`, como
`DWNVR_VERSION=v0.1.0`, e rode o mesmo comando de cima; as gravações e a
configuração ficam nos volumes, fora da imagem. Para voltar a seguir as
releases, apague a linha do `.env`. Com `DWNVR_VERSION=main`, a instalação
segue cada commit da `main`, antes de virar versão: é o canal de quem testa.

O go2rtc também tem versão fixa no compose, a que foi testada com aquela
versão do dwnvr, e só muda quando o compose muda. Para usar outra, ponha
`GO2RTC_VERSION` no `.env`, como `GO2RTC_VERSION=1.9.14`, com uma das
[tags do go2rtc](https://hub.docker.com/r/alexxit/go2rtc/tags).

## Acesso remoto

Para abrir o dwnvr fora de casa, pelo celular ou por outro computador, sem
abrir porta no roteador nem expor o servidor na internet, o caminho é o
[Tailscale](https://tailscale.com): uma VPN, gratuita para uso pessoal, que de
quebra dá ao dwnvr um endereço `https://` com certificado válido. Dá também
para dar acesso à família, cada pessoa com a própria conta e só ao dwnvr.

No dwnvr não há nada para configurar. O passo a passo, do servidor a cada
dispositivo, está em [`docs/remote-access.md`](docs/remote-access.md).

## HTTPS

O dwnvr serve só `http://`. Para o `https://`, há dois caminhos:

- **em casa e fora dela**, pelo Tailscale:
  [`docs/remote-access.md`](docs/remote-access.md);
- **só em casa**, sem o Tailscale:
  [`docs/https-local-network.md`](docs/https-local-network.md).

## A tela como app, no celular e no computador

Isto não instala nada no servidor: é a tela do dwnvr, a que você abre no
navegador, virando um app no dispositivo de quem assiste. Ela ganha um ícone na
tela inicial e abre em janela própria, sem a barra de endereço do navegador. É
o que se chama de PWA.

- **Android e computador:** no Chrome, menu ⋮ > **Instalar app**. No
  computador, também pelo ícone de instalar na barra de endereço.
- **iPhone:** no Safari, compartilhar > **Adicionar à Tela de Início**. Ainda
  não testado.

O navegador só oferece instalar quando o endereço é `https://` (ver
[HTTPS](#https)). Pelo `http://<ip-da-máquina>:8080` da rede de casa, o Chrome
do Android cria só um atalho, que abre numa aba comum.

## Casos específicos

### Com Podman <!-- omit in toc -->

O mesmo compose sobe com `podman-compose`, desde que o Podman mapeie o seu
usuário para ele mesmo dentro do container:

```sh
PODMAN_USERNS=keep-id podman-compose --in-pod false up
```

Sem o `keep-id`, o Podman rootless faz o seu UID virar root dentro do
container, e o dwnvr, que roda com o `DWNVR_UID`, não consegue ler o
`.session-secret` nem gravar em `config/dwnvr/` e `storage/`. O `--in-pod false` é
porque, dentro de um pod, o `PODMAN_USERNS` é ignorado. As duas opções ficam
fora do `docker-compose.yml` porque o Docker recusa o `keep-id`.

Para derrubar, o `--in-pod false` continua necessário. Sem ele, o
`podman-compose` procura um pod `pod_dwnvr` que nunca foi criado e termina com
`Error: no pod with name or ID pod_dwnvr found`:

```sh
podman-compose --in-pod false down
```

Com SELinux ligado (Fedora, RHEL), o Podman também bloqueia a leitura dos
volumes, e o `:z` que o compose já traz em cada um é o que libera. Nesse caso,
a primeira subida troca o label de todas as gravações que já estiverem no
disco, e pode demorar se forem muitas.

### O go2rtc já roda em outro lugar <!-- omit in toc -->

Se o go2rtc já roda em outro compose ou direto no host, este é o único caso em
que você edita o `docker-compose.yml`:

1. apague o serviço `go2rtc` e o `depends_on: [go2rtc]` do `dwnvr`, e
   descomente o `extra_hosts`;
2. no `dwnvr.yaml`, troque a `go2rtc.url` para `http://host.docker.internal:1984`.

Com o arquivo editado, o `git pull` da atualização pode conflitar: guarde a
edição com `git stash` antes e devolva com `git stash pop` depois.

### Abrir o go2rtc para a rede <!-- omit in toc -->

A interface web do go2rtc (porta 1984) e o RTSP dele (porta 8554) abrem só no
próprio servidor: `http://localhost:1984` funciona lá, e de outra máquina não.
O dwnvr não precisa de mais que isso, porque fala com o go2rtc pela rede do
compose. E nenhum dos dois pede senha por padrão: aberto para a rede, qualquer
aparelho da sua Wi-Fi leria a configuração do go2rtc, com as senhas das
câmeras, e assistiria as câmeras sem passar pelo login do dwnvr.

Para usar a interface de outra máquina só de vez em quando, um túnel ssh
basta, sem abrir nada:

```sh
ssh -L 1984:localhost:1984 <usuário>@<ip-da-máquina>
# e abra http://localhost:1984 na sua máquina
```

Para abrir de vez, como para um app de RTSP no celular, ponha a senha antes:

1. no `go2rtc.yaml`, `username` e `password` na seção `api:`, na `rtsp:` ou
   nas duas - os comentários do
   [`go2rtc.example.yaml`](go2rtc.example.yaml) mostram onde;
2. se pôs na `api:`, a mesma em `go2rtc.username` e `go2rtc.password` do
   `dwnvr.yaml`. Sem ela, o dwnvr deixa de alcançar o go2rtc;
3. no `.env`, `GO2RTC_API_PORT=1984`, `GO2RTC_RTSP_PORT=8554` ou as duas;
4. `docker compose up -d`, que recria o go2rtc com as portas novas, e
   `docker compose restart dwnvr`, para ele ler o `dwnvr.yaml`.

O app de RTSP passa a pedir o usuário e a senha na URL:
`rtsp://usuario:senha@<ip-da-máquina>:8554/<stream>`.

### Conferir as gravações por fora da interface <!-- omit in toc -->

As gravações ficam no diretório do `DWNVR_STORAGE_DIR` - no teste rápido,
`./storage` -, com o seu usuário:

```sh
# o init, o índice NDJSON e os segmentos
find storage -type f

# Qualquer segmento abre sozinho, sem pré-processamento e sem o init ao lado
ffplay "$(find storage/cam_teste1/2* -name '*.mp4' | head -1)"
```

Como copiar um trecho da gravação, e o resto do dia a dia - logs, container
sem shell -, está em [`docs/operations.md`](docs/operations.md).

## Como funciona

```mermaid
flowchart LR
    cam[9 câmeras] -- RTSP --> go2rtc
    go2rtc -- HTTP fMP4 --> dwnvr
    dwnvr --> disco[(disco)]
    go2rtc -. "live: WebRTC/MSE, via proxy do dwnvr" .-> nav[navegador]
    dwnvr -- gravações --> nav
```

O dwnvr consome o fMP4 que o **go2rtc já produz** (`/api/stream.mp4`) e corta em
segmentos alinhados a keyframe. Ele nunca decodifica, nunca remuxa e nunca toca
nos bytes de mídia - só lê cabeçalhos de caixa para saber onde cortar. É daí que
vêm os 4% de um core.

> **Segmento** é um arquivo de vídeo curto - por padrão ~30s - que toca
> sozinho. A gravação de um dia não é um arquivo gigante: é uma fila de
> segmentos, e é por isso que apagar o mais antigo, pular para um horário
> específico ou exportar um trecho custa quase nada.

**O go2rtc fica fora do escopo.** Configurá-lo é responsabilidade de quem
instala; o dwnvr apenas descobre os streams existentes via `/api/streams` e
recomenda configuração.

> Talvez no futuro o dwnvr faça a configuração automática
do go2rtc, mas por enquanto não.

O porquê de cada decisão de formato está em
[`docs/architecture.md`](docs/architecture.md).

**A detecção é opcional**, e vem desligada. Ligada numa câmera, ela marca na
timeline os instantes de movimento, calculados do tamanho dos quadros - de novo
sem decodificar nada. Com o container `dwnvr-detect`, ela diz também se era
pessoa, veículo ou animal. Como funciona e quanto custa, em
[`docs/detection.md`](docs/detection.md).

## Configuração

Três arquivos, de propósito:

- **`dwnvr.yaml`** - infraestrutura, editado à mão, **nunca reescrito** pela
  aplicação. Veja [`dwnvr.example.yaml`](dwnvr.example.yaml).
- **`cameras.json`** - a lista de câmeras, gravada pela tela de cadastro.
- **`settings.json`** - o que o administrador mudou na tela Configuração (por
  quanto tempo guardar as gravações, a detecção, os e-mails de alerta), que vale
  por cima do `dwnvr.yaml` sem reiniciar. Veja
  [`docs/configuration.md`](docs/configuration.md#the-settings-screen).

Estão separados porque têm ciclos de vida diferentes: a infraestrutura é
editada à mão e quase nunca muda; os outros dois são gravados pela aplicação a
cada clique. Num arquivo só, o dwnvr teria que reescrever, várias vezes por dia,
um arquivo que alguém pode ter aberto no editor naquele instante - apagando no
caminho os comentários que essa pessoa escreveu. Do jeito que está, um erro
numa tela ou uma queda de energia no meio dela não alcançam a
configuração do serviço.

Tudo que é política de gravação é **por câmera**: qual stream do go2rtc usar
(alta ou baixa resolução), áudio, cota, tamanho do segmento, o limiar de
inatividade e a detecção - ligada ou não, o mecanismo e o nível de
sensibilidade, de 1 a 5. Detalhes, incluindo o custo de cada modo de áudio em
CPU e disco, em [`docs/configuration.md`](docs/configuration.md).

O login limita as tentativas de cada endereço (`server.loginAttemptsPerMinute`,
ligado por padrão), para ninguém testar senhas sem parar. Detalhes em
[`docs/configuration.md`](docs/configuration.md#login-attempt-limit).

O detector de objetos é opcional: um container à parte, `dwnvr-detect`,
apontado por `detector.url` no `dwnvr.yaml`. Sem ele, a detecção marca só
movimento.

O e-mail também é opcional: com a seção `smtp` do `dwnvr.yaml`, de qualquer
provedor, o link de definir a senha vai direto para a pessoa. Detalhes, com o
passo a passo do Gmail, em
[`docs/configuration.md`](docs/configuration.md#e-mail). A lista
`alerts.email.to`, também opcional, diz quem recebe o alerta de detecção
por e-mail (ver
[`docs/configuration.md`](docs/configuration.md#e-mail-alerts)). Os e-mails
saem em português; `language: en-US` os passa para o inglês. O link de definir
a senha segue o idioma que a pessoa escolheu na Minha conta, se escolheu (ver
[`docs/configuration.md`](docs/configuration.md#the-language-of-the-e-mails)).

## Documentação

| Documento | Para quê |
| --- | --- |
| [`docs/operations.md`](docs/operations.md) | o dia a dia: arquivos, copiar um trecho da gravação, logs, container sem shell |
| [`docs/configuration.md`](docs/configuration.md) | os dois arquivos, política por câmera, retenção, áudio |
| [`docs/remote-access.md`](docs/remote-access.md) | `https://` de qualquer lugar, app instalável e acesso da família, sem expor o servidor |
| [`docs/https-local-network.md`](docs/https-local-network.md) | `https://` só na rede de casa, sem o Tailscale: o Caddy e a CA em cada aparelho |
| [`docs/architecture.md`](docs/architecture.md) | o formato em disco e por que ele é assim |
| [`docs/detection.md`](docs/detection.md) | a detecção de movimento e de objetos: o fluxo, o custo e os limites |
| [`docs/resilience.md`](docs/resilience.md) | queda de energia e o go2rtc que emudece sem avisar |
| [`docs/api.md`](docs/api.md) | referência dos endpoints HTTP |
| [`docs/upgrading.md`](docs/upgrading.md) | o guia da atualização para a 1.0.0, em inglês |
| [`web/README.md`](web/README.md) | desenvolver a interface |
| [`docs/github.md`](docs/github.md) | o que está ligado no GitHub e o PR do Dependabot |
| [`docs/README.md`](docs/README.md) | índice completo, incluindo as medições datadas |
| [`CHANGELOG.md`](CHANGELOG.md) | o que mudou em cada versão |

## Desenvolvimento

O que vem daqui para baixo é para quem vai mexer no código. Para usar o dwnvr,
as seções do topo bastam.

### Subir a partir do código

O `docker-compose.yml` usa as imagens publicadas. Para subir o que está no seu
clone, some o `docker-compose.build.yml`, que compila as duas imagens com a
tag local `:dev`:

```sh
docker compose -f docker-compose.yml -f docker-compose.build.yml up --build
```

A primeira compilação leva alguns minutos; as seguintes reaproveitam o cache.

### Tecnologias

| O quê | Onde entra |
| --- | --- |
| **Go 1.27** | Todo o servidor. Só a biblioteca padrão, **sem [cgo](https://pkg.go.dev/cmd/cgo)** - o binário é estático, de ~8 MB |
| **go2rtc** | Fonte dos streams: fala RTSP com as câmeras e entrega fMP4, WebRTC e MJPEG |
| **fMP4** (MP4 fragmentado) | O formato em disco. É o que o go2rtc já produz, então gravar é copiar bytes |
| **NDJSON** | O índice das gravações, um arquivo por câmera por dia, append-only |
| **Svelte 5 + TypeScript + Vite** | A interface, embutida no binário com `go:embed` |
| **MSE** (Media Source Extensions) | Player das gravações, escrito à mão para não carregar [hls.js](https://github.com/video-dev/hls.js/) |
| **Docker** | Imagem `FROM scratch` multi-arch, para `linux/arm64` e `linux/amd64` |
| **dwnvr-detect** (opcional) | O detector de objetos: Python, PyAV e onnxruntime rodando o RF-DETR nano (Apache-2.0) a 512x288 em int8 |

A única dependência Go do projeto é `go.yaml.in/yaml/v3`. Não há banco de dados,
ORM, framework HTTP nem ffmpeg - e essa ausência é o projeto, não uma etapa que
faltou. O que exige código nativo, decodificar vídeo e rodar um modelo de
visão, mora fora do binário, no container opcional `dwnvr-detect`.

### Estrutura do projeto

```text
├── cmd/
│   └── dwnvr/              o binário: lê a config, sobe um recorder por câmera, serve HTTP
├── internal/
│   ├── api/                servidor HTTP
│   │   ├── server.go       rotas e o papel que cada uma exige
│   │   ├── auth.go         login e sessão por pessoa, em cookie assinado (HMAC), sem estado no servidor
│   │   ├── address.go      o endereço de quem fez a requisição, atrás de proxy ou não, para o limite do login
│   │   ├── users.go        a tela Usuários e o link de convite
│   │   ├── email.go        o e-mail de teste do Diagnóstico e as peças do link de convite por e-mail
│   │   ├── account.go      a Minha conta: a própria senha, o nome e a foto, e o serviço das fotos
│   │   ├── drop.go         fecha o ao vivo e o aviso de sessão de quem é removido ou ganha link novo
│   │   ├── cameras.go      cadastro de câmeras, cruzado com os streams do go2rtc
│   │   ├── settings.go     a tela Configuração, e a confirmação do que ela apagaria
│   │   ├── probe.go        descobre se um stream ocioso entrega áudio, com cache
│   │   ├── recordings.go   dias, timeline, init, segmentos, thumbnail, HLS, exportação
│   │   ├── detections.go   as detecções de todas as câmeras, paginadas, e o quadro de cada uma
│   │   ├── live.go         proxy do go2rtc, com a credencial ficando no servidor
│   │   ├── diagnostics_server.go   a máquina que grava, para o Diagnóstico: temperatura, memória, storage, go2rtc, detector
│   │   ├── diagnostics_process.go  o próprio dwnvr, para o Diagnóstico: CPU, memória, arquivos abertos, UID
│   │   ├── messages.go     o que a API diz à tela, com o código de cada mensagem
│   │   ├── texts.go        os textos dos e-mails de convite e de teste, em cada idioma
│   │   ├── web.go          serve a SPA embutida
│   │   └── dist/           build da interface, versionado (ver web/README.md)
│   ├── alert/              quando a detecção vira alerta, o registro e o contrato dos meios de envio
│   ├── area/               o polígono sobre a imagem e as regras de "o objeto está dentro?"
│   ├── buildinfo/          versão, commit e data injetados no build
│   ├── config/             leitura do dwnvr.yaml (infra), do cameras.json (câmeras) e do settings.json (o que a tela Configuração mudou), e a configuração em vigor
│   ├── detect/             a detecção: do tamanho dos quadros à marca de objeto
│   ├── email/              envia e-mail pelo servidor SMTP da seção smtp, só com a biblioteca padrão
│   ├── fmp4/               leitor de caixas MP4 - o coração do "sem decodificar"
│   │   ├── box.go          percorre as caixas sem tocar em mídia
│   │   ├── moov.go         lê o init segment (ftyp+moov) e suas trilhas
│   │   ├── fragment.go     lê moof+mdat e descobre quais frames são keyframe
│   │   ├── rebase.go       reescreve o tfdt para cada segmento começar do zero
│   │   ├── probe.go        hash do init e sondagem de segmento órfão
│   │   ├── sps.go          resolução real a partir do SPS de H264/H265
│   │   └── fixinit.go      troca os parameter sets do init pelos que vêm no stream
│   ├── go2rtc/             cliente da API do go2rtc e do stream fMP4
│   ├── language/           os idiomas que o dwnvr tem, e o mecanismo dos textos escritos em cada um
│   ├── logbuf/             guarda em memória os últimos avisos e erros do log, para o Diagnóstico
│   ├── message/            o que o servidor diz à tela: um código, os parâmetros e o texto em inglês
│   ├── ratelimit/          o limite de requisições por cliente (GCRA), que o login usa
│   ├── recorder/           um recorder por câmera: corta em keyframe e grava
│   ├── retention/          apaga o mais antigo quando cota, idade ou disco estouram, e diz antes o que um limite novo apagaria
│   ├── store/              layout em disco e índice NDJSON
│   └── users/              o users.json, o papel, o e-mail e o idioma de cada um, o link de convite, a senha em hash (PBKDF2, uma conta por vez), a foto e o último acesso
├── dwnvr-detect/           o detector de objetos, opcional, num container à parte (ver dwnvr-detect/README.md)
├── web/                    interface Svelte 5 + TypeScript + Vite (ver web/README.md)
├── docs/                   documentação longa (ver docs/README.md)
├── CHANGELOG.md            o que mudou em cada versão, gerado na release
├── cliff.toml              o formato do CHANGELOG.md e das notas de cada release (git-cliff)
├── docker-compose.yml      dwnvr + go2rtc (+ dwnvr-detect, opcional), o único arquivo para subir tudo
├── Dockerfile              imagem FROM scratch, multi-arch
├── dwnvr.example.yaml      configuração do dwnvr, campo a campo
├── go2rtc.example.yaml     configuração do go2rtc, com as câmeras de teste
└── Makefile                build, testes e deploy
```

<details>
<summary><b>Por que as pastas se chamam assim</b></summary>

Alguns nomes acima não são escolha deste projeto. Uns são **convenção da
comunidade Go** - você pode ignorá-los e nada quebra, só fica estranho para
quem lê. Outros são **exigência do Go**: mudar o nome faz o build falhar.
Resumo antes do detalhe:

| Caminho | O que é | Se você renomear |
| --- | --- | --- |
| `cmd/` | convenção da comunidade | compila igual, só surpreende quem lê |
| `internal/` | **exigência do Go** | o pacote passa a ser importável por qualquer projeto |
| `internal/api/dist/` | escolha nossa, **imposta pelo `go:embed`** | o build quebra |
| `web/src/vendor/` | convenção, e do lado JavaScript | nada acontece |
| `*_test.go` | **exigência do Go** | o arquivo passa a entrar no binário final |

#### `cmd/` - convenção da comunidade <!-- omit in toc -->

Não é invenção deste projeto nem exigência do compilador: é o hábito adotado em
praticamente todo projeto Go de porte - Kubernetes, Docker, Prometheus, o
próprio go2rtc.

A regra é simples: **cada subdiretório de `cmd/` vira um binário**, e é o único
lugar onde mora `package main`. O nome do subdiretório é o nome do executável -
`cmd/dwnvr` produz `dwnvr`. Aqui só existe uma pasta porque só existe um
binário; um segundo executável seria uma pasta irmã, sem reorganizar mais nada.

O que a convenção compra: `main` fica magro - lê configuração, monta as peças e
sai da frente, com toda a lógica em pacotes testáveis sob `internal/`;
`go build ./cmd/dwnvr` fica inequívoco, sem caçar qual arquivo tem a função
`main`; e acrescentar um segundo binário não reorganiza nada.

#### `internal/` - exigência do Go <!-- omit in toc -->

Aqui não é hábito, é regra que o próprio Go impõe. Um pacote sob `internal/` só
pode ser importado de dentro do próprio módulo. Outro projeto que tente
importar `github.com/mhagnumdw/dwnvr/internal/store` recebe:

```text
use of internal package github.com/mhagnumdw/dwnvr/internal/store not allowed
```

É o que permite reorganizar tudo que está aqui dentro sem quebrar ninguém lá
fora: nada disto é API pública, e o Go garante isso em vez de pedir por favor.

#### `internal/api/dist/` - o build da interface, versionado <!-- omit in toc -->

Commitar artefato gerado costuma ser sinal de desleixo. Aqui é deliberado, e
duas restrições explicam o formato.

**Por que está versionado:** `go:embed` exige que os arquivos existam em tempo
de compilação. Com o `dist` no repositório, `go build ./cmd/dwnvr` funciona num
clone limpo, sem Node instalado - o que importa porque o alvo é um dispositivo
onde ninguém quer instalar toolchain de frontend.

**Por que fica dentro de `internal/api/`, e não em `web/dist/`:** o `go:embed`
não consegue sair do diretório do pacote. Um `//go:embed ../web/dist` não
compila:

```text
pattern ../web/dist: invalid pattern syntax
```

Por isso o `vite.config.ts` manda o build para `../internal/api/dist`, ao lado
do `web.go` que o embute. Ao mexer em `web/`, rode `npm run build` **antes** de
commitar - a CI reprova se os dois divergirem.

#### `web/src/vendor/` - convenção, e do outro lado da cerca <!-- omit in toc -->

Guarda código de terceiros: o player de live do go2rtc (MIT), copiado sem
modificação. Ver [`web/src/vendor/README.md`](web/src/vendor/README.md).

Uma armadilha de leitura: em Go, um diretório `vendor/` **na raiz do módulo** é
especial - é onde `go mod vendor` despeja as dependências, e a partir daí o
build passa a usá-las em vez do cache de módulos. Este `vendor/` não é aquele:
está dentro de `web/`, é JavaScript, e para o Go não significa nada. O nome foi
emprestado pelo costume, não pela regra.

#### `*_test.go` - exigência do Go <!-- omit in toc -->

O sufixo não é estilo: **o Go só compila esses arquivos durante `go test`**.
Eles ficam de fora do binário final, o que permite deixá-los ao lado do código
que exercitam sem inchar o que vai para produção - e é por isso que aqui não
existe uma pasta `tests/` separada.

A parte que é convenção: mantê-los no **mesmo pacote** do código testado, o que
dá acesso ao que não é exportado.

Referências: [Organizing a Go module](https://go.dev/doc/modules/layout),
[go/build - build constraints](https://pkg.go.dev/go/build#hdr-Build_Constraints)
e [golang-standards/project-layout](https://github.com/golang-standards/project-layout).

</details>

### Build

```sh
make all         # interface + binário local, na ordem certa
make help        # lista todos os alvos
```

**A interface precisa ser construída antes do binário**, porque o Go a embute
com `go:embed`. Esquecer isso produz um binário que compila e sobe
normalmente, mas serve a tela antiga - um erro silencioso. O `Makefile`
encadeia as duas coisas, e o commit e a CI reprovam se o `internal/api/dist`
versionado divergir de `web/`.

| Alvo | O que faz |
| --- | --- |
| `make web` | constrói a interface para `internal/api/dist` (precisa de Node) |
| `make build` | binário para a máquina local |
| `make image-arm64` | imagem docker arm64, carregada no docker local |
| `make image-amd64` | imagem docker amd64, carregada no docker local |
| `make image` | imagem multi-arch (amd64 + arm64), como a que a CI publica |
| `make deploy` | recria o container no servidor remoto via ssh, com a imagem que a CI publicou |
| `make deploy-wip` | leva o código **não commitado** para o servidor, só para experimentar |

Como o `internal/api/dist` é versionado, **`go build ./cmd/dwnvr` funciona num
clone limpo sem Node instalado**. Isso é deliberado: o alvo é um dispositivo
onde ninguém quer instalar toolchain de frontend.

### Testes

```sh
make test        # testes de unidade, com o detector de corrida
make check       # testes + os lints do prek
```

O detector de corrida (`-race`) exige um compilador C na máquina que roda os
testes. Só nela: o binário do dwnvr continua sem C.

Um dos hooks do prek reconstrói a interface numa pasta temporária, para
conferir se o `internal/api/dist` versionado ainda corresponde a `web/`. Roda
em todo commit que mexe na tela, e no `make check`. A CI faz a mesma conferência
no `ci.yml`.

Os testes vivem ao lado do código que exercitam, em `internal/*/*_test.go`, e
cobrem o que quebra em silêncio: a leitura de caixas fMP4, a reescrita do
`tfdt`, o corte em keyframe, a reconciliação de órfãos, a retenção e os
endpoints HTTP.

A cobertura dos testes é o badge no topo deste README. Quem a mede é o
`.github/workflows/coverage.yml`, a cada push na main e em pull request, onde
o Codecov comenta o que o PR muda nela. O relatório linha a linha fica no
[Codecov](https://app.codecov.io/gh/mhagnumdw/dwnvr). A mesma medida, local:

```sh
go test ./... -count=1 -cover                        # por pacote
go test ./... -count=1 -coverprofile=/tmp/cobertura.out
go tool cover -func=/tmp/cobertura.out | tail -n1    # o total
go tool cover -html=/tmp/cobertura.out               # as linhas, no navegador
```

O total local sai por instrução, e o do Codecov por linha, então os dois
diferem um pouco.

O workflow de CI está em `.github/workflows/ci.yml` e roda a cada push na
main e em pull request. As imagens saem do `.github/workflows/images.yml`,
que ele chama depois dos testes: na main, com a tag `main`; em pull request,
só para conferir que as duas imagens constroem, sem publicar. A release também
o chama, com a versão (ver [Release](#release)).

### Lint

Os lints rodam pelo [prek](https://prek.j178.dev), que lê o formato do
pre-commit. A versão mínima está no `minimum_prek_version` do
`.pre-commit-config.yaml`. Uma vez por máquina e uma vez por clone:

```sh
uv tool install prek    # instala o prek
prek install            # liga os hooks neste clone
prek run --all-files    # roda todos, como a CI
```

A cada commit, os hooks do `.pre-commit-config.yaml` conferem os arquivos do
commit e corrigem o que dá. Quando um hook corrige algo, o commit é
interrompido: confira a correção, dê `git add` e commite de novo.

A CI roda o mesmo arquivo no `.github/workflows/lint.yml`, em todos os
arquivos, e não corrige nada: se algum hook mudaria um arquivo, o job falha e
mostra o diff. Esse workflow é separado do `ci.yml`, então lint vermelho não
segura a publicação das imagens.

### Release

Uma versão sai por um botão: **Actions > release > Run workflow**, na `main`,
com o número no formato `X.Y.Z`. O `.github/workflows/release.yml` faz o resto,
em três jobs:

| Job | O que faz |
| --- | --- |
| `prepare` | confere que a versão é nova e maior que a última, que há commit desde ela e que a CI do commit terminou verde; escreve o `CHANGELOG.md` e troca a versão do `image:` no `docker-compose.yml`; faz o commit `chore(release): vX.Y.Z`, a tag e o push das duas |
| `images` | o `images.yml` a partir da tag: `vX.Y.Z`, `latest`, `main` e `sha-*` das duas imagens |
| `publish` | a página da release, com as notas do git-cliff e, no fim, o link para a seção Updating do [`README.md`](README.md#updating), o equivalente do [Atualizar](#atualizar) |

A página vem por último porque ela é o anúncio: só existe quando as imagens
existem. Se as imagens falharem, o commit e a tag já estão na `main`, e basta
o **Re-run failed jobs** na execução.

Antes de clicar, dá para ver as notas e a sugestão de número pelos commits
(`feat` sobe o minor, o resto sobe o patch):

```sh
git cliff --unreleased --tag vX.Y.Z   # prévia do que entra no CHANGELOG.md
git cliff --bumped-version            # a próxima versão sugerida
```

Mudança que pede ação de quem atualiza, como uma porta que deixa de abrir, vai
com `!` no tipo (`fix(compose)!: ...`) e um rodapé `BREAKING CHANGE:` no corpo,
dizendo o que fazer. O texto do rodapé abre as notas da versão, numa seção
**Action required on upgrade**, antes dos grupos. O `!` sobe o minor, como o `feat`.

O formato das notas mora no `cliff.toml`. O `CHANGELOG.md` não se edita à mão:
a release o reescreve.
