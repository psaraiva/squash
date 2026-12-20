# 🎮 Squash Game

[![project](https://img.shields.io/badge/github-psaraiva%2Fsquash-blue)](https://img.shields.io/badge/github-psaraiva%2F-squash-blue)
[![License](https://img.shields.io/badge/license-MIT-%233DA639.svg)](https://opensource.org/licenses/MIT)

[![Go Report Card](https://goreportcard.com/badge/github.com/psaraiva/squash?style=flat)](https://goreportcard.com/report/github.com/psaraiva/squash)
[![codecov](https://codecov.io/gh/psaraiva/squash/branch/main/graph/badge.svg)](https://codecov.io/gh/psaraiva/squash)

[![Language: English](https://img.shields.io/badge/Idioma-English-blue?style=flat-square)](./README.md)

Um jogo clássico de Squash desenvolvido em **Go** com **arquitetura limpa (Ports & Adapters)**, demonstrando como o mesmo core de negócio pode ser utilizado em múltiplas plataformas: **Web (WebAssembly)** e **Terminal**.

---

## 📑 Navegação Rápida

**👾 Para Jogadores:**
- [🕹️ Como Jogar](#️-como-jogar)
  - [🌐 Versão Web (WASM)](#-versão-web-wasm)
  - [💻 Versão Terminal](#-versão-terminal)
- [🎛️ Configurações do Jogo](#️-configurações-via-url)

**👨‍💻 Para Desenvolvedores:**
- [⚙️ Instalação e Execução](#️-instalação-e-execução)
- [🧪 Testes](#-testes)

**🏗️ Para Engenheiros de Software:**
- [📊 Dados Técnicos](#-dados-técnicos) - Arquitetura, Design Patterns e Stack

---

## 📋 Sobre o Jogo

Squash é um jogo arcade onde você controla uma raquete e precisa rebater a bola contra a parede, evitando que ela escape por baixo. A cada rebatida bem-sucedida, você ganha pontos e o jogo fica progressivamente mais desafiador.

**Destaques do Projeto:**
- 🎯 **Arquitetura Limpa**: Demonstração prática de Clean Architecture e Hexagonal Architecture (Ports & Adapters)
- 🔌 **Múltiplas Implementações**: Mesmo core de jogo rodando em Web (WASM) ou Terminal
- 🎮 **100% Go**: Todo o código em Go, sem dependências externas no core
- ✅ **100% Testado**: Cobertura completa de testes do domínio

## 🕹️ Como Jogar
- Rebater a bola com a raquete
- Evitar que a bola escape por baixo
- A cada rebatida, você ganha uma pontuação (**10 pontos**)
- A cada **100 pontos**, você avança de nível e a bola fica mais rápida
- Você tem **3 vidas** inicialmente

**Parâmetros disponíveis:**

| Parâmetroa | Tipo      | Range       | Descrição                                |
|------------|-----------|-------------|------------------------------------------|
| `debug`    | boolean   | true/false  | Ativa modo debug com informações         |
| `lives`    | int       | 1 - 99      | Número inicial de vidas                  |
| `level`    | int       | 0 - 50      | Nível inicial do jogo                    |
| `boost`    | float     | 0.0 - 1.0   | Incremento de velocidade por nível       |
| `ballsize` | float     | 0.0 - 1.0   | Escala do tamanho da bola                |
| `fps`      | int       | 30 ou 60    | Frames por segundo (taxa de atualização) |

### 🌐 Versão Web (WASM)

Jogue diretamente no navegador sem instalação!

![Web Squash Gameplay](asset/web-squash-gameplay.png)

#### Controles

> **Nota**: O jogo requer **mouse** ou **caneta** (stylus) para tablets. Controles touch não são suportados.

- **Mover raquete**: Movimente o mouse (ou caneta) horizontalmente
- **Iniciar jogo**: Clique esquerdo
- **Pausar**: Clique direito
- **Mudar o tamanho do jogo**: Redimensione a janela e recarregue a página (o tamanho é definido uma única vez, ao carregar; área visível mínima da página: 379x506)
- **Reiniciar**: Clique esquerdo (na tela de Game Over)

## 🎛️ Usando parâmetros via URL

Você pode personalizar o jogo através de query parameters:

```
Ex: http://localhost:8080?debug=true&lives=5&level=10&boost=0.8&ballsize=0.7&fps=60
```

### 💻 Versão Terminal

Jogue diretamente no terminal!

![Terminal Squash Gameplay](asset/terminal-squash-gameplay.png)

#### Controles

- **← / →**: Mover raquete para esquerda/direita
- **ENTER**: Iniciar/Reiniciar jogo
- **SPACE**: Pausar/Retomar
- **ESC ou Q**: Sair do jogo

> **Nota**: O terminal precisa ter no mínimo **62 colunas x 40 linhas** (verificado uma única vez, ao iniciar).


#### Configurações via Flags - versão terminal
```bash
# Exemplo com configurações personalizadas
./bin/terminal/squash-terminal --debug=true --lives=5 --level=10
```

#### Como Executar

```bash
# Build e executa
make terminal-run

# Ou execute manualmente:
make terminal-build
./bin/terminal/squash-terminal
```

---

## ⚙️ Instalação e Execução

<details>
<summary><b>📦 Pré-requisitos e Instalação</b> (clique para expandir)</summary>

### Pré-requisitos

**Opção 1: Execução Local**
- Go 1.27+
- TinyGo 0.45+ (para compilar para WASM)

**Opção 2: Execução com Docker**
- Docker instalado

### Instalação

```bash
# Clone o repositório
git clone https://github.com/psaraiva/squash.git
cd squash
```

### Build e Execução

#### 🐳 **Opção 1: Docker (Recomendado)**

```bash
# Build e executa em um único comando
make docker-web-deploy
```

Acesse: `http://localhost:8080`

**Comandos Docker disponíveis:**

```bash
make docker-web-build     # Constrói a imagem Docker
make docker-web-run       # Executa o container
make docker-web-stop      # Para e remove o container
make docker-web-clean     # Remove container e imagem
make docker-terminal-run  # Constrói e executa a versão terminal em um container
```

#### 💻 **Opção 2: Execução Local**

Requer Go 1.27+ e TinyGo 0.45+ instalados.

```bash
# Instale as dependências
go mod download

# Build e inicia o servidor local
make web-deploy-local

# Ou execute os comandos separadamente:
make web-build              # Compila para WASM
make web-serve-local-start  # Inicia servidor HTTP
```

Acesse: `http://localhost:8080`

**Limpeza:**

```bash
make web-clean  # Remove arquivos compilados (local)
```

</details>

<details>
<summary><b>🧪 Testes</b> (clique para expandir)</summary>

```bash
# Executar todos os testes com cobertura
make go-test-all

# Executar apenas testes unitários
make go-test

# Executar apenas testes WASM
make go-test-wasm

# Gerar mocks das interfaces
make go-mock
```

**Cobertura:** 100% dos statements testados

</details>

---

## 🏗️ Dados Técnicos

> **Para engenheiros de software**: Este projeto demonstra **Clean Architecture** e **Hexagonal Architecture (Ports & Adapters)** em Go com múltiplas implementações (WebAssembly e Terminal), 100% testável e extensível.

<details open>
<summary>🎯 <b>Características Técnicas</b> (resumo)</summary>

- 🌐 **Versão Web**: Roda no navegador via WebAssembly
- 💻 **Versão Terminal**: Roda no terminal
- 🎮 **Controles Web**: Mouse ou caneta (não suporta touch)
- ⌨️ **Controles Terminal**: Teclado (setas, ENTER, SPACE, ESC)
- 🎚️ Sistema de níveis progressivos com aumento de dificuldade
- 🎨 Interface limpa e responsiva  
- 🐛 Modo debug para desenvolvedores
- ⚙️ Configurações personalizáveis (query string para web, flags para terminal)
- ✅ Cobertura de testes core
- 🔌 Arquitetura extensível para novas plataformas
- 🏷️ Sistema de Build Tags (wasm/terminal)
- ⚡ Otimização de Binários (TinyGo, UPX e Multi-stage builds)

<details>
<summary>🚀 <b>Stack Tecnológica</b> (clique para expandir)</summary>

### Core
- **Go 1.27** - Linguagem de programação principal
- **TinyGo** - Compilador otimizado para WebAssembly
- **WebAssembly (WASM)** - Tecnologia para executar código Go no navegador
- **JavaScript** - Integração com APIs do navegador via `syscall/js`
- **termbox-go v1.1.1** - Terminal UI com double buffering e cores

### Arquitetura
- **Clean Architecture** - Separação clara de camadas (domain, ports, adapters)
- **Hexagonal Architecture** - Ports & Adapters pattern
- **Dependency Injection** - Interfaces para desacoplamento
- **Strategy Pattern** - Estratégias de input (mouse, teclado)

### Testes
- **Go Testing** - Framework nativo de testes
- **Custom Mocks** - Implementação própria sem dependências externas
- **Table-Driven Tests** - Padrão de testes recomendado pelo Go
- **TinyGo Test** - Testes compatíveis com WASM target

### Desenvolvimento
- **Make** - Automação de build e deploy
- **Docker** - Containerização com multi-stage build e UPX compression
- **Go Modules** - Gerenciamento de dependências
- **Build Tags** - Compilação condicional por plataforma (terminal/wasm)

</details>

<details>
<summary>🏗️ <b>Estrutura do Projeto</b> (clique para expandir)</summary>

```
squash/
├── cmd/                  # Entry points (interfaces de entrega)
│   ├── terminal/         # Implementação Terminal
│   │   └── main.go       # Wire-up e inicialização terminal
│   └── wasm/             # Implementação WebAssembly
│       ├── main.go       # Wire-up e inicialização
│       └── index.html    # Interface HTML
│
├── internal/             # Core do domínio (lógica de negócio)
│   ├── app/              # Motor do jogo e regras de negócio
│   │   ├── config.go     # Configurações e valores padrão
│   │   ├── engine.go     # Física e mecânicas do jogo
│   │   ├── game.go       # Estado e entidades do jogo
│   │   ├── screen.go     # Medidas lógicas e tamanhos mínimos
│   │   └── viewport.go   # Escala para a área disponível
│   │
│   └── ports/            # Contratos/Interfaces
│       ├── config.go     # Interface ConfigProvider
│       ├── renderer.go   # Interface Renderer
│       └── mocks/        # Mocks gerados
│
├── pkg/                  # Código reutilizável (infraestrutura)
│   └── adapters/         # Implementações dos ports
│       ├── input/        # Input adapters
│       │   ├── terminal/ # Config loader e handler Terminal
│       │   │   ├── config_loader.go
│       │   │   ├── handler.go
│       │   │   └── ui.go
│       │   ├── wasm/     # Config loader e handler WASM
│       │   │   ├── config_loader.go
│       │   │   └── handler.go
│       │   └── web/      # UI e renderização Web
│       │       ├── ui.go
│       │       └── ui_test.go
│       └── output/       # Output adapters
│           ├── terminal/ # Terminal renderer (termbox-go)
│           │   └── renderer.go
│           └── web/      # Canvas renderer
│               ├── canvas.go
│               ├── canvas_test.go
│               └── jscontext.go
│
└── bin/                  # Artefatos compilados
    ├── terminal/         # Binário do terminal
    └── web/              # Assets do WASM
```

</details>

<details>
<summary>📊 <b>Arquitetura e Design Patterns</b> (clique para expandir)</summary>

Este projeto foi desenvolvido seguindo os princípios de **Clean Architecture** e **Hexagonal Architecture (Ports & Adapters)**, tornando o código altamente testável, manutenível e extensível para diferentes plataformas.

### 🎯 Camadas da Arquitetura

#### 1. **Core Domain** (`internal/app/`)
- **Responsabilidade**: Lógica de negócio pura, regras do jogo, física
- **Arquivos**: `engine.go` (física e mecânicas), `game.go` (estado), `config.go`
- **Independente**: Não conhece detalhes de infraestrutura (Web, Terminal, CLI, etc)
- **Testável**: 100% testável sem dependências externas

#### 2. **Ports** (`internal/ports/`)
- **Responsabilidade**: Contratos/interfaces que o domínio espera
- **Interfaces**: `ConfigProvider`, `Renderer`
- **Inversão de Dependência**: Domínio define, adapters implementam

#### 3. **Adapters** (`pkg/adapters/`)
- **Responsabilidade**: Implementações concretas dos ports
- **Input Adapters**:
  - **Web/WASM**:
    - `input/wasm/config_loader.go` - Lê config da query string
    - `input/wasm/handler.go` - Captura eventos de mouse
    - `input/web/ui.go` - Lógica de renderização UI web
  - **Terminal**:
    - `input/terminal/config_loader.go` - Lê config de flags CLI
    - `input/terminal/handler.go` - Captura eventos de teclado
    - `input/terminal/ui.go` - Lógica de renderização UI terminal
- **Output Adapters**:
  - `output/web/canvas.go` - Renderer Canvas 2D
  - `output/web/jscontext.go` - Wrapper para syscall/js
  - `output/terminal/renderer.go` - Renderer para terminal
- **Intercambiável**: Fácil trocar implementações sem afetar o core

#### 4. **Entry Points** (`cmd/`)
- **Responsabilidade**: Composição (wire-up) e inicialização
- **Implementações**:
  - `cmd/wasm/main.go` - Versão WebAssembly
  - `cmd/terminal/main.go` - Versão Terminal
- **Mínimo de lógica**: Apenas instancia e conecta componentes

### 🔌 Extensibilidade: Novas Implementações

A arquitetura permite criar facilmente novas versões do jogo para diferentes plataformas. **Já implementadas**:

#### 🌐 **Versão Web (WASM)**
- **Entry point**: `cmd/wasm/main.go`
- **Input**: Mouse via `syscall/js`
- **Output**: Canvas 2D
- **Config**: Query string URL

#### 💻 **Versão Terminal**
- **Entry point**: `cmd/terminal/main.go`
- **Input**: Teclado via `github.com/eiannone/keyboard`
- **Output**: Render no terminal
- **Config**: Flags CLI

**O core (`internal/app`) é 100% compartilhado entre todas as versões!**

#### 📱 **Exemplo: Nova Versão Mobile**
```
cmd/mobile/
  └── main.go                    # Entry point mobile

pkg/adapters/
  ├── input/mobile/
  │   ├── config_loader.go       # Lê config de arquivo
  │   └── touch.go               # Captura touch gestures
  └── output/mobile/
      └── renderer.go            # Renderização nativa
```

### 🧩 Princípios SOLID Aplicados

| Princípio | Aplicação no Projeto |
|-----------|---------------------|
| **S**RP | Cada package tem uma responsabilidade única |
| **O**CP | Extensível via novos adapters sem modificar o core |
| **L**SP | Interfaces `Renderer`, `ConfigProvider` substituíveis |
| **I**SP | Interfaces pequenas e focadas |
| **D**IP | `internal/app` depende de abstrações (`ports`), não de implementações |

### 🎨 Padrões de Design Utilizados

- **Hexagonal/Ports & Adapters**: Core isolado, adapters conectam infraestrutura
- **Dependency Injection**: Componentes recebem dependências via construtor
- **Strategy Pattern**: Estratégias de input (mouse para web, teclado para terminal)
- **Factory Pattern**: `NewSquash()`, `NewRenderer()`, `NewConfigLoader()`
- **Template Method**: `PaintGame()` com lógica de renderização específica por plataforma

### ✨ Benefícios da Arquitetura

✅ **Testabilidade**: Core testável sem mocks complexos (100% cobertura)  
✅ **Manutenibilidade**: Mudanças isoladas em camadas específicas  
✅ **Reutilização**: Lógica do jogo reutilizável em qualquer plataforma  
✅ **Evolução**: Fácil adicionar features sem quebrar código existente  
✅ **Independência**: Core não depende de frameworks externos  
✅ **Portabilidade**: Mesmo core para Web, Terminal, Mobile, Desktop

</details>

---

## 📝 Licença

Este projeto é de código aberto e está disponível sob a licença MIT.

## 👨‍💻 Autor

Desenvolvido por [@psaraiva](https://github.com/psaraiva)

---

**Divirta-se jogando! 🎉**
