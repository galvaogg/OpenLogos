<p align="center">
  <img src="docs/media/openlogos.png" alt="Mascote do OpenLogos" width="80" height="80">
</p>

<h1 align="center">OpenLogos</h1>

<p align="center">
  Estude um assunto com IA. Transforme o que aprendeu em um mapa que você pode editar.
</p>

<p align="center">
  <strong><a href="https://github.com/galvaogg/OpenLogos/releases/latest/download/OpenLogos.exe">Baixar para Windows 11 x64</a></strong> · <a href="https://github.com/galvaogg/OpenLogos/releases">Versões</a>
</p>

<p align="center">
  <img src="docs/media/quadro.webp" alt="Quadro de estudo no OpenLogos com nós conectados, ferramentas para adicionar formas e controles de zoom" width="1100">
</p>

## Começar

Baixe e abra `OpenLogos.exe` no Windows 11 x64. O aplicativo é portátil. As lições de exemplo, a edição manual e a exportação funcionam offline.

O **X** recolhe a janela para a área de notificação do Windows, ao lado do relógio. Clique no ícone do OpenLogos para voltar ou use **Sair do OpenLogos** no menu do ícone para encerrar.

Para gerar lições e quadros, instale um dos CLIs, faça login no terminal e escolha o agente no canto superior direito do app.

| Agente | Login |
| --- | --- |
| [Codex](https://developers.openai.com/codex/cli) | `codex login` com conta ChatGPT |
| [Claude Code](https://code.claude.com/docs/en/setup) | `claude auth login` com assinatura Claude |

O app usa a sessão existente do CLI e consome a cota da assinatura. Quando você solicita uma geração, o agente recebe o pedido, os anexos visíveis e o quadro em revisão. Quadros, notas, pastas, preferências e progresso ficam em `%APPDATA%\OpenLogos\library.json`.

## Quadros visuais

Abra **Quadros visuais** e escolha **Mapa mental**, **Fluxograma** ou **Linha do tempo**. Comece com **Novo quadro em branco**, descreva o quadro que a IA deve gerar ou use **Criar exemplo offline**.

- Adicione retângulos, elipses, losangos e textos avulsos. Arraste para posicionar e selecione para editar. Para criar uma seta, selecione o nó de origem, clique em **Conectar** e escolha o destino. Use **Conexões** para editar os rótulos e remover setas.
- Use **Enquadrar** para ver o mapa, **Focar nó** para ler um elemento selecionado e **Desfazer** para voltar uma edição. O app salva o quadro ao concluir cada alteração e permite reabri-lo em **Quadros visuais**.
- Peça uma mudança ao agente, como “Inclua um exemplo concreto abaixo de Hipótese”. Revise e escolha **Aplicar proposta** ou **Descartar**.
- Use **Exportar** e escolha **PNG**, **PDF** ou **Excalidraw**. As cópias ficam em `Documentos\OpenLogos\Estudos`. Use **Abrir pasta** para ver os arquivos no Explorador. PNG e PDF incluem o quadro inteiro em alta resolução. Abra o arquivo `.excalidraw` no Excalidraw para editar formas, textos e setas. [Formato de cena do Excalidraw](https://plus.excalidraw.com/docs/sdk/codebase/json-schema)

## Estudo e revisão

O **Chat de estudo** transforma um tema em leitura, exercícios com dicas e resumo. Abra as pastas diretamente na barra lateral para ver as lições de cada uma. **Pastas de estudo** reúne os controles de organização. No leitor, escreva notas, use **Minhas notas** para voltar ao card original ou escolha **Criar mapa** para levar a lição ao agente visual.

Para salvar uma nota específica, abra o card por **Minhas notas** e escolha **Exportar PDF** no editor. O PDF inclui a nota aberta, os títulos da lição e do card e páginas numeradas. Cada exportação cria uma cópia na pasta **Estudos**.

<p align="center">
  <img src="docs/media/estudo.webp" alt="Lição sobre o navio de Teseu no OpenLogos com reflexão aberta, nota pessoal e roteiro dos cards" width="1000">
</p>

### Comandos do chat

Digite `/` para ver o menu ou envie um pedido direto.

Em `/aprofundar` e `/praticar`, escolha dificuldade **Básica**, **Intermediária** ou **Avançada**. Digite `@` e parte do nome de uma seção para anexar aquele card. Você pode acrescentar o que quer comparar, calcular ou revisar depois de selecionar a seção.

| Comando | Exemplo |
| --- | --- |
| `/mapa` | `/mapa relações entre a Lua, o Sol e as marés` |
| `/fluxo` | `/fluxo como testar uma hipótese com controle` |
| `/linha-do-tempo` | `/linha-do-tempo principais marcos da exploração lunar` |
| `/licao` | `/licao fases da Lua` |
| `/aprofundar` | `/aprofundar por que azul e vermelho aparecem no céu` |
| `/praticar` | `/praticar frações equivalentes` |
| `/revisar` | `/revisar leis de Newton` |
| `/questoes` | `/questoes questões do ENEM sobre probabilidade` |
| `/enem` | `/enem 2023 matemática 150` |

### Praticar com questões do ENEM

Digite `/enem 2023 matemática` para importar até cinco questões com gabarito. Acrescente um número para começar a partir dele, como em `/enem 2023 matemática 150`. Para continuar, use o número seguinte ao da última questão do lote.

O acervo da [API ENEM](https://api.enem.dev/) cobre as edições de 2009 a 2023. Use `matemática`, `natureza`, `humanas` ou `linguagens`. As questões de língua estrangeira ficam em `inglês` e `espanhol`, quando disponíveis na edição. O leitor oferece links para as imagens do caderno e para a fonte de cada exercício.

A importação precisa de internet e funciona sem chave ou conta de IA. O app consulta a API diretamente e salva o lote no dispositivo como uma lição, com notas, correção e exportação. Questões incompletas no acervo são puladas.

### Buscar questões no Google

Configure o Google Agent Search para acervos públicos e use `/questoes` ou um pedido como “Busque questões de probabilidade do ENEM”. O app mostra a origem de cada exercício e inclui links confirmados no Markdown exportado. [Configurar a busca Google](docs/busca-google.md)

### Compartilhar por link

Após configurar o servidor, use **Compartilhar** no leitor ou no quadro. O link abre uma cópia no navegador e funciona no mesmo domínio para qualquer tipo de material. Quem recebe pode consultar os gabaritos e as notas incluídas, além de deslocar e ampliar o quadro. [Configurar o servidor de compartilhamento](cmd/openlogos-share/README.md)

**Arquivos de estudo** abre os arquivos Markdown de `Documentos\OpenLogos\Estudos`. Selecione um arquivo para anexá-lo ao chat. **Exportar Markdown**, no leitor, salva leitura, dicas, gabarito e referências. Cada exportação gera uma cópia.

## Plataformas

| Plataforma | Disponibilidade |
| --- | --- |
| Windows 11 x64 | Executável portátil testado e disponível no GitHub Releases. |
| Android | APK arquivado no planejamento. |
| macOS e Linux | A interface e a entrada do app são específicas do Windows. Os builds dependem de um port. |

O OpenLogos segue open source. A IA hospedada, o uso de chaves de API e o modelo de créditos ficam arquivados no planejamento. A geração atual no Windows usa os CLIs descritos acima.

## Compilar no Windows

Use Go 1.26.3 no Windows.

```powershell
go test ./...
.\scripts\Build-Windows.ps1
```

O script usa `VERSION` para salvar o pacote em `dist\windows-x64\<versão>\OpenLogos.exe` e identificar a versão no aplicativo. Incremente `VERSION` ao distribuir um build novo. Use `-Version` para uma versão de teste.

Para instalar ou atualizar, saia do OpenLogos pelo ícone da bandeja e execute `.\scripts\Build-Windows.ps1 -Install`. Abra **OpenLogos** pelo menu Iniciar. A instalação é feita para o usuário atual e lê a biblioteca em `%APPDATA%\OpenLogos\library.json`, que fica fora dos pacotes.

### Organização do código

| Pasta | Responsabilidade |
| --- | --- |
| `cmd/openlogos` | Entrada e recursos do aplicativo Windows |
| `internal/desktop` | Interface Gio, navegação e renderização dos quadros |
| `internal/study` | Biblioteca local, validação, integrações de estudo e geração de documentos |
| `cmd/openlogos-share` | Servidor de compartilhamento e visualizador web |
| `internal/share` | Formato dos dados compartilhados pelo aplicativo e pelo servidor |

[Medições e validação da v0.1.0](docs/validacao-v0.1.0.md)
