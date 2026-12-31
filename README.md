# svgm: modelador de SVG para o opencode

Modelos de linguagem erram ao escrever `<path>` à mão, porque não enxergam as coordenadas.
Aqui eles descrevem **partes** (membro, forma orgânica, elipse...) ou montam um modelo no Blender, e o `svgm`
calcula as curvas, desenha e diz em texto o que está errado: parte solta, cortada, escondida, sem contraste.

## Instalar

Precisa do [Go](https://go.dev/dl/) 1.27.5 ou mais novo; um Go mais antigo (desde o 1.21) baixa essa versão sozinho. O [Blender](https://www.blender.org/) é opcional.

Linux e macOS:

    curl -fsSL https://raw.githubusercontent.com/gabrielluizsf/svg-creator/main/install.sh | bash

Windows, no PowerShell:

    irm https://raw.githubusercontent.com/gabrielluizsf/svg-creator/main/install.ps1 | iex

O instalador baixa o código, monta o `svgm` e põe a skill `svg-modeler` na pasta do opencode, só para o seu usuário.
Para atualizar, rode o mesmo comando de novo.

## Usar

    svgm build examples/fox.json -o fox.svg -png fox.png
    svgm blender examples/fox3d.py -o fox3d.svg -png fox3d.png -view three-quarter

É só pedir um SVG ao opencode: ele usa a skill sozinho. Também dá para rodar à mão, como acima.

## Por dentro

- `skill/svg-modeler/SKILL.md`: as instruções que o opencode lê.
- `internal/geom`: curvas. `internal/draw`: SVG e imagem. `internal/scene`: as partes.
  `internal/check`: a conferência. `internal/mesh` e `internal/blender`: do 3D para curvas.
- Testes: `go test ./...`. Não há dependências além do Go; o Blender só é preciso para `svgm blender`.
