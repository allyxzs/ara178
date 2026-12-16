#!/usr/bin/env python3
"""Gera assets/logo.svg, assets/print.png e assets/demo.gif do ARA 178
com PIL, refletindo a UI grafite/âmbar (planta da casa + checklist)."""
import os
from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
ASSETS = os.path.join(RAIZ, "assets")
os.makedirs(ASSETS, exist_ok=True)

FUNDO = (23, 21, 18)
VIDRO = (42, 37, 28)
BORDA = (120, 95, 50)
AMBAR = (255, 176, 32)
LARANJA = (255, 122, 26)
CREME = (245, 234, 214)
MUTED = (184, 168, 136)
VERDE = (159, 232, 112)
VERMELHO = (255, 122, 92)


def fonte(tamanho, negrito=False):
    candidatos = [
        "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if negrito
        else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
        "/usr/share/fonts/truetype/liberation/LiberationSans-Bold.ttf" if negrito
        else "/usr/share/fonts/truetype/liberation/LiberationSans-Regular.ttf",
    ]
    for c in candidatos:
        if os.path.exists(c):
            return ImageFont.truetype(c, tamanho)
    return ImageFont.load_default()


LOGO = """<svg xmlns="http://www.w3.org/2000/svg" width="256" height="256" viewBox="0 0 256 256">
  <rect width="256" height="256" rx="56" fill="#171512"/>
  <path d="M48 128 L128 52 L208 128" fill="none" stroke="#ffb020" stroke-width="16" stroke-linecap="round"/>
  <rect x="72" y="118" width="112" height="86" rx="10" fill="none" stroke="#f5ead6" stroke-width="12"/>
  <path d="M104 176 l16 16 l34 -38" fill="none" stroke="#ffb020" stroke-width="14" stroke-linecap="round" stroke-linejoin="round"/>
</svg>
"""

COMODOS = [
    ("Cozinha", "60", "1 pendência"), ("Banheiro", "25", "3 pendências"),
    ("Sala", "56", "1 pendência"), ("Quarto", "100", "tudo em dia"),
    ("Área de serviço", "33", "2 pendências"), ("Casa toda", "25", "3 pendências"),
]
TAREFAS = [
    ("Limpar filtro da coifa", "vence logo", AMBAR, True),
    ("Borracha da geladeira", "em dia", VERDE, True),
    ("Limpar sifão e ralo da pia", "vencida", VERMELHO, False),
    ("Bocas do fogão", "em dia", VERDE, True),
]


def desenhar(marcadas_extra=0, nota="49"):
    img = Image.new("RGB", (1280, 800), FUNDO)
    d = ImageDraw.Draw(img, "RGBA")
    for i in range(300):
        d.ellipse([980 - i, -260 - i // 2, 1450 - i, 240 - i // 2], fill=(255, 176, 32, 1))
    d.text((48, 36), "ARA 178", font=fonte(40, True), fill=AMBAR)
    d.text((252, 36), "· Casa & Manutenção", font=fonte(40, True), fill=CREME)
    d.text((48, 88), "Planta da casa com checklist por cômodo — e o limite do faça-você-mesmo.",
           font=fonte(19), fill=MUTED)
    for i, (rotulo, valor) in enumerate([("nota da casa", nota), ("vencidas", "6"),
                                         ("nunca feitas", "4"), ("vencem logo", "3")]):
        x = 48 + i * 300
        d.rounded_rectangle([x, 128, x + 276, 228], 20, fill=VIDRO, outline=BORDA)
        d.text((x + 138, 142), valor, font=fonte(46, True), fill=AMBAR, anchor="ma")
        d.text((x + 138, 198), rotulo, font=fonte(16), fill=MUTED, anchor="ma")
    # planta
    d.rounded_rectangle([48, 252, 748, 700], 22, fill=VIDRO, outline=BORDA)
    d.text((76, 272), "Planta da casa", font=fonte(24, True), fill=CREME)
    pos = [(76, 318, 300, 560), (316, 318, 500, 430), (516, 318, 720, 430),
           (316, 446, 500, 560), (76, 576, 500, 676), (516, 446, 720, 676)]
    for (nome, n, pend), (x1, y1, x2, y2) in zip(COMODOS, pos):
        sel = nome == "Cozinha"
        d.rounded_rectangle([x1, y1, x2, y2], 16,
                            fill=(58, 46, 24) if sel else (34, 30, 22),
                            outline=AMBAR if sel else BORDA, width=3 if sel else 1)
        d.text((x1 + 16, y1 + 12), nome, font=fonte(18, True), fill=CREME)
        d.text((x1 + 16, y1 + 40), n, font=fonte(34, True), fill=AMBAR)
        d.text((x1 + 16, y2 - 32), pend, font=fonte(15), fill=MUTED)
    # checklist
    d.rounded_rectangle([772, 252, 1232, 700], 22, fill=VIDRO, outline=BORDA)
    d.text((800, 272), "Checklist · Cozinha", font=fonte(24, True), fill=CREME)
    y = 330
    for i, (desc, sit, cor, feita) in enumerate(TAREFAS):
        feita = feita or i < marcadas_extra + 2
        d.rounded_rectangle([800, y, 826, y + 26], 6, outline=AMBAR, width=2)
        if feita:
            d.line([805, y + 13, 812, y + 20], fill=AMBAR, width=4)
            d.line([812, y + 20, 822, y + 6], fill=AMBAR, width=4)
        d.text((842, y - 2), desc, font=fonte(18), fill=CREME)
        d.text((842, y + 26), "em dia" if feita and sit == "vencida" else sit,
               font=fonte(15, True), fill=VERDE if feita and sit == "vencida" else cor)
        y += 78
    d.rounded_rectangle([800, y + 6, 1204, y + 92], 14, fill=(60, 30, 22), outline=(200, 90, 60))
    d.text((818, y + 18), "Eletricidade, gás e estrutura:", font=fonte(17, True), fill=(255, 154, 133))
    d.text((818, y + 46), "sempre profissional habilitado.", font=fonte(17), fill=CREME)
    d.text((48, 736), "127.0.0.1:1780 · local e privado · sem rede externa",
           font=fonte(16), fill=MUTED)
    return img


def main():
    with open(os.path.join(ASSETS, "logo.svg"), "w", encoding="utf-8") as f:
        f.write(LOGO)
    desenhar().save(os.path.join(ASSETS, "print.png"))
    quadros = [desenhar(0, "49"), desenhar(0, "50"), desenhar(1, "53"),
               desenhar(1, "54"), desenhar(1, "55"), desenhar(1, "56")]
    quadros[0].save(os.path.join(ASSETS, "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=700, loop=0)
    print("assets gerados: logo.svg, print.png, demo.gif")


if __name__ == "__main__":
    main()
