---
name: svg-modeler
description: Cria e corrige desenhos SVG de boa qualidade com o modelador svgm (partes nomeadas ou modelo 3D no Blender) em vez de escrever paths à mão. Use SEMPRE que pedirem um SVG, ícone, logo, ilustração, mascote, personagem, animal, objeto ou desenho vetorial, ou para melhorar um. Use whenever asked to create, draw or improve an SVG, icon, logo, illustration, mascot or vector drawing. Não use para gráficos de dados.
---

# Modelador de SVG

**Não escreva `<path d="...">` à mão.** Você não enxerga as coordenadas, e o desenho sai torto.
Descreva as partes; o programa `svgm` calcula as curvas, desenha, confere e diz em texto o que está errado.

## Escolha o caminho

| Pedido | Caminho |
|---|---|
| ícone, logo, desenho de frente ou de perfil, cena plana | **A. Partes** (`svgm build`) |
| objeto ou personagem com volume, visto de três quartos, isométrico, várias vistas da mesma coisa | **B. Blender** (`svgm blender`) |

Na dúvida, use A.

## Passos (nos dois caminhos)

1. **Planeje antes de escrever.** Em poucas linhas: a vista, a pose, as 3 a 5 marcas que fazem a coisa ser reconhecida (raposa: focinho fino, orelhas grandes, cauda grossa de ponta clara) e de 4 a 6 cores.
2. **Marque as caixas.** Diga onde fica cada parte grande no canvas, por exemplo "cabeça x 230..440, y 100..250". O desenho todo ocupa de 80 a 90% do canvas, centrado.
3. **Escreva o arquivo e rode** com `-png`. Primeiro só as partes grandes; acerte a silhueta; depois os detalhes.
4. **Leia a saída.** Ela traz os problemas, a caixa real de cada parte e um mapa em letras do que se vê. Se você consegue ver imagens, abra também o PNG: à direita ele mostra o desenho pequeno, em fundo claro e escuro.
   Linhas `look at this:` mostram buracos por onde aparece o fundo. Feche, a não ser que ele exista de verdade (asa de xícara, vão entre as pernas).
5. **Corrija e rode de novo**, até sair `no problems found`. Mude só as linhas das partes erradas, com a ferramenta de edição; **não reescreva o arquivo inteiro**, que é lento e estraga o que já estava bom. Faça no mínimo 2 rodadas depois da primeira: na segunda, compare com as marcas do passo 1 e melhore a que estiver mais fraca.
6. Entregue o `.svg` e guarde o `.json` ou `.py` ao lado: é nele que se faz qualquer mudança. Nunca edite o SVG gerado.

Só diga que terminou depois de a última rodada sair sem problemas.

## A. Partes

```
svgm build desenho.json -o desenho.svg -png desenho.png
```

É leve (menos de 1 segundo): rode **direto, sem o `heavy`**, que só serve para o Blender e faria você esperar numa fila.

```json
{
  "size": [512, 512],
  "palette": {"fur": "#E8743B", "ink": "#33231F"},
  "parts": [
    {"id": "body", "shape": "blob", "points": [[200,200],[330,230],[340,430],[180,430]], "fill": "fur", "shade": 0.1},
    {"id": "eye", "shape": "ellipse", "at": [260,250], "size": [18,24], "fill": "ink", "mirror": 256}
  ]
}
```

x cresce para a direita e **y cresce para baixo**. A primeira parte fica **atrás**; a última, na frente.

### Formas

| shape | campos | serve para |
|---|---|---|
| `limb` | `points: [[x, y, raio], ...]` | tudo o que é comprido e afina: braço, perna, cauda, pescoço, tronco, galho, chifre. Raio 0 na ponta faz bico |
| `blob` | `points: [[x, y], ...]` em volta | corpo, cabeça, folha, nuvem, pedra. Um terceiro número, `[x, y, 0]`, faz quina; 0.5, meio-termo |
| `ellipse` | `at` (centro), `size` (largura e altura totais) | olho, roda, bola, sombra no chão |
| `box` | `at`, `size`, `round` | tela, prédio, botão |
| `polygon` | `points`, `round` | orelha, telhado, estrela, seta |
| `line` | `points`, `stroke`, `closed` | boca, bigode, cabo, ícone de traço |

### Campos de qualquer parte

- `fill`: nome da paleta ou `#RRGGBB`. `to`: cor de baixo de um degradê.
- `shade`: 0.05 a 0.15 cria a sombra do lado oposto à luz. Use nas partes grandes: é o que mais dá acabamento.
- `in: "corpo"`: a parte aparece só dentro da outra. Use em mancha, barriga clara, listra, meia. Desenhe-a **maior** que o necessário, passando da borda.
- `mirror: 256`: desenha também do outro lado da linha x = 256. Use em tudo o que é simétrico.
- `repeat: {"count": 8, "around": [256, 256]}`: cópias em volta de um ponto (pétala, dente de engrenagem, raio).
- `rotate` (graus), `opacity`, `stroke` (pinta só o contorno, com essa largura).
- `group: "head"`, com `"groups": {"head": {"move": [10, -5], "rotate": 8, "scale": 1.1, "pivot": [320, 230]}}` no topo do arquivo: move várias partes juntas.
- `loose: true`: a parte flutua de propósito (nuvem, faísca).

No topo do arquivo também cabem `background` (cor de fundo) e `light` (de onde vem a luz; o normal é `[-0.6, -0.8]`, do alto à esquerda).

### O que separa um desenho bom de um ruim

- **Silhueta primeiro.** Pintado todo de preto, ainda daria para saber o que é? Se não, mude as partes grandes.
- **Partes se sobrepõem.** O membro começa *dentro* do corpo, com o raio da junta, e nunca encosta só na borda.
- **Poucos pontos.** Um blob bom tem de 5 a 10. Muitos pontos fazem calombos.
- **Nada de membro em `box`.** Perna é `limb`: grossa na coxa, fina no tornozelo, e um último ponto para a frente faz o pé.
- **Uma peça só, dividida por dentro.** Bico, focinho, casco e concha são **uma** forma inteira; a segunda cor entra com `in`, e a boca é uma `line` por cima. Duas metades soltas deixam um vão no meio.
- **Cauda não é bola.** Cauda de bicho é `limb` curvo; de ave, `limb` reto que alarga até a ponta ou `polygon`, saindo de dentro do corpo e continuando a linha das costas.
- **Cabeça e corpo se fundem.** Entre os dois há um pescoço: um `limb` da mesma cor, ou um só `blob`. Duas bolas encostadas parecem boneco de neve.
- **Pata de ave** é curta e grossa o bastante para se ver, começa dentro do corpo e termina com os dedos por cima do galho.
- **Longe é mais escuro.** Perna, braço e orelha do lado de lá vêm antes na lista e com a cor mais escura.
- **Varie os tamanhos.** Uma forma grande, algumas médias, poucas pequenas. Tudo igual fica sem graça.
- **Cena com fundo:** 3 a 5 camadas, do céu ao chão, cada uma um pouco mais escura ou mais viva que a de trás; o personagem é o que mais contrasta. Complete com detalhes pequenos e repetidos (nuvens, capim, pedras, árvore ao longe menor que o personagem), sem encostar no rosto.
- **Olho:** elipse escura e um brilho branco pequeno no alto. Os dois olhos no mesmo y.
- **Cores:** uma principal, uma mais escura dela, uma clara, uma quase preta (não `#000000`) e uma de destaque.
- **Ícone:** `size` `[24, 24]`, desenho entre 2 e 22, todos os traços com o mesmo `stroke` (2), sem `shade`, no máximo 5 partes. Círculo um pouco maior que quadrado (20 contra 18) para parecerem iguais.

Exemplos completos, na pasta desta skill. Leia um antes do primeiro desenho de bicho ou personagem: `examples/fox.json` (quadrúpede) ou `examples/bird.json` (ave num galho). Aprenda a construção, mas **não copie os números**: desenhe a pose e as proporções do que foi pedido.

## B. Blender

O Blender só monta o modelo, sem renderizar; o `svgm` acha o que a câmera vê e desenha curvas limpas em até 3 tons.

```
svgm blender modelo.py -o modelo.svg -png modelo.png -view three-quarter
```

É um comando pesado: rode **um de cada vez**. Se existir o arquivo `~/.claude/skills/agent-resources/heavy`, ponha-o sempre na frente (`~/.claude/skills/agent-resources/heavy svgm blender ...`); ele limita memória e processador. Se aparecer `heavy: waiting`, espere; não rode outro.

`-view`: `front`, `back`, `left`, `right`, `top`, `three-quarter`, `iso`. A câmera se enquadra sozinha.
`-tones` 1 a 3, `-line 3` (contorno; ajuda quando partes da mesma cor se confundem), `-size 512x512`, `-background "#F4E9D8"`.
Também aceita um `.blend` salvo.

No script, **z é para cima e a frente olha para -y**. A cena já começa vazia. Medidas em qualquer unidade.

```python
from svgm_model import *

ball("head", (0, 0, 2.3), (1.3, 1.1, 1.0), "#E8743B")                      # centro, tamanho total, cor
box("base", (0, 0, 0.1), (2, 2, 0.2), "#8A5A3C", round=0.05)               # round: raio das quinas
tube("arm", [(0.4, 0, 1.5, 0.2), (0.7, -0.3, 1.0, 0.12)], "#E8743B", mirror=True)  # x, y, z, raio
turned("vase", [(0.4, 0), (0.7, 0.5), (0.3, 1.2)], "#3A7CA5")              # (raio, altura), de baixo para cima
```

`mirror=True` faz também o outro lado de x = 0. `ball` e `box` aceitam `turn=(graus x, y, z)`; `tube` aceita `flat=0.5` para achatar.
O resto do `bpy` funciona (modificadores, booleanos, curvas, texto).

- Encaixe as peças umas dentro das outras, para não haver vão.
- Duas superfícies quase no mesmo lugar fazem borda serrilhada: deixe uma claramente maior ou mais à frente.
- O que é pintado sobre a superfície (olho, barriga) é uma `ball` achatada, metade para fora.

Exemplo completo: `examples/fox3d.py`, na pasta desta skill.

## Se algo falhar

- `svgm: ...` com código 2: o arquivo tem erro e a mensagem diz qual parte. Corrija só aquilo.
- Código 1: desenhou, mas há problemas na lista. Resolva um por um.
- `svgm: command not found`: diga ao usuário para instalar com o comando que está em https://github.com/gabrielluizsf/svg-creator. Não volte a escrever paths à mão sem avisar.
