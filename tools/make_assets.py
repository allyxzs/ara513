#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460): mesa de assinatura
de madeira com papel de contrato, caneta-tinteiro e lacre de cera, com
os dados reais da demo. O GIF faz as linhas da carteira aparecerem, a
rubrica ser desenhada e o lacre carimbar no fim."""
import math
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
W, H = 820, 460
SERIF = "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf"
SERIF_B = "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf"

MADEIRA = (90, 58, 34)
MADEIRA_ESCURA = (76, 48, 25)
PAPEL = (253, 248, 236)
TINTA = (43, 33, 24)
CINZA = (122, 106, 85)
OURO = (138, 109, 59)
LACRE = (158, 43, 37)
AZUL_RUBRICA = (29, 47, 94)

# (título, vencimento/prazo, situação, cor, valor mensal) — ordem da demo
CONTRATOS = [
    ("Distribuição regional", "30/11/2026 · há 15 dias", "vencido", (158, 43, 37), "R$ 7.300,00"),
    ("Suporte de TI", "20/12/2026 · em 5 dias", "vence em breve", (176, 125, 43), "R$ 2.390,00"),
    ("Fornecimento de embalagens", "09/01/2027 · em 25 dias", "vence em breve", (176, 125, 43), "R$ 4.850,00"),
    ("Consultoria contábil", "31/03/2027 · em 106 dias", "vigente", (46, 107, 70), "R$ 1.800,00"),
    ("Locação do galpão", "30/06/2027 · em 197 dias", "vigente", (46, 107, 70), "R$ 12.000,00"),
]


def fonte(tam, bold=False):
    try:
        return ImageFont.truetype(SERIF_B if bold else SERIF, tam)
    except OSError:
        return ImageFont.load_default()


def mesa(d):
    d.rectangle([0, 0, W, H], fill=MADEIRA)
    for x in range(0, W, 122):  # tábuas da mesa
        d.line([x, 0, x, H], fill=MADEIRA_ESCURA, width=4)
    for y in range(13, H, 26):  # veio da madeira
        d.line([0, y, W, y], fill=(84, 53, 30), width=1)


def caneta(d):
    # caneta-tinteiro diagonal no canto superior direito da mesa
    ang = math.radians(38)
    cx, cy = 742, 92

    def ponto(dx, dy):
        return (cx + dx * math.cos(ang) - dy * math.sin(ang),
                cy + dx * math.sin(ang) + dy * math.cos(ang))

    corpo = [ponto(-86, -8), ponto(86, -8), ponto(86, 8), ponto(-86, 8)]
    d.polygon(corpo, fill=(38, 48, 60))
    d.polygon([ponto(62, -8), ponto(76, -8), ponto(76, 8), ponto(62, 8)], fill=(176, 138, 60))
    d.polygon([ponto(-86, -8), ponto(-122, 0), ponto(-86, 8)], fill=(217, 180, 92))
    d.ellipse([ponto(-104, 0)[0] - 3, ponto(-104, 0)[1] - 3,
               ponto(-104, 0)[0] + 3, ponto(-104, 0)[1] + 3], fill=(38, 48, 60))


def lacre(d, cx, cy, raio):
    d.ellipse([cx - raio, cy - raio, cx + raio, cy + raio], fill=LACRE)
    r2 = int(raio * 0.78)
    d.ellipse([cx - r2, cy - r2, cx + r2, cy + r2], outline=(198, 90, 78), width=3)
    d.text((cx, cy), "513", font=fonte(max(10, int(raio * 0.62)), True),
           fill=PAPEL, anchor="mm")


def cena(t):
    """t em 0..1: progresso (linhas surgem, rubrica desenha, lacre carimba)."""
    img = Image.new("RGB", (W, H), MADEIRA)
    d = ImageDraw.Draw(img)
    mesa(d)
    # folha do contrato sobre a mesa
    d.rectangle([78, 30, 700, 438], fill=(30, 18, 6))  # sombra
    d.rectangle([70, 22, 692, 430], fill=PAPEL)
    d.rectangle([84, 36, 678, 416], outline=(201, 180, 138), width=1)
    d.text((381, 52), "FAMÍLIA ARA 5XX · LOCAL E PRIVADO", font=fonte(11, True),
           fill=OURO, anchor="mm")
    d.text((381, 84), "Contratos Comerciais", font=fonte(32, True), fill=TINTA, anchor="mm")
    d.text((381, 110), "ARA 513 · minutas, cláusulas e prazos · referência 15/12/2026",
           font=fonte(14), fill=CINZA, anchor="mm")
    d.line([110, 126, 652, 126], fill=OURO, width=2)
    d.line([110, 130, 652, 130], fill=OURO, width=1)
    # linhas da carteira, surgindo uma a uma
    y = 152
    for i, (titulo, prazo, situacao, cor, valor) in enumerate(CONTRATOS):
        if t < 0.08 + i * 0.11:
            y += 34
            continue
        d.text((110, y), titulo, font=fonte(16, True), fill=TINTA)
        d.text((110, y + 19), prazo, font=fonte(12), fill=CINZA)
        d.text((520, y + 2), situacao, font=fonte(14, True), fill=cor, anchor="ra")
        d.text((652, y + 2), valor, font=fonte(14), fill=TINTA, anchor="ra")
        d.line([110, y + 32, 652, y + 32], fill=(201, 180, 138), width=1)
        y += 34
    d.text((110, 330), "Valor mensal ativo: R$ 21.040,00 · 10 cláusulas registradas",
           font=fonte(15, True), fill=TINTA)
    # rubrica desenhada progressivamente sobre a linha de assinatura
    if t > 0.62:
        progresso = min(1.0, (t - 0.62) / 0.2)
        pontos = []
        for i in range(int(60 * progresso) + 1):
            x = 120 + i * 3.4
            pontos.append((x, 378 - 11 * math.sin(i / 7.0) - 4 * math.sin(i / 3.1)))
        if len(pontos) > 1:
            d.line(pontos, fill=AZUL_RUBRICA, width=3)
    d.line([110, 398, 330, 398], fill=TINTA, width=1)
    d.text((220, 412), "CONTRATANTE (FICTÍCIA)", font=fonte(11), fill=CINZA, anchor="mm")
    d.line([392, 398, 560, 398], fill=TINTA, width=1)
    d.text((476, 412), "ARA 513 · 127.0.0.1:5130", font=fonte(11), fill=CINZA, anchor="mm")
    caneta(d)
    # lacre: desce e carimba no trecho final
    if t > 0.8:
        p = min(1.0, (t - 0.8) / 0.14)
        raio = int(46 - 12 * p)  # "aproxima" e assenta
        cy = int(300 + 78 * p)
        lacre(d, 622, cy, raio)
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    cena(1.0).save(os.path.join(ROOT, "assets", "print.png"))
    quadros = [cena(i / 27) for i in range(28)]
    quadros += [cena(1.0)] * 6  # pausa no lacre carimbado
    quadros[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=90, loop=0)
    print("assets gerados: print.png e demo.gif")


if __name__ == "__main__":
    main()
