#!/usr/bin/env python3
"""Gera logo.svg, print.png e demo.gif do ARA 201 (PIL, offline)."""
import math
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "assets")
os.makedirs(RAIZ, exist_ok=True)
FUNDO, LIMA, VERDE, TEXTO, MUTED = (3, 5, 4), (212, 255, 79), (46, 230, 107), (238, 247, 234), (147, 168, 148)


def fonte(tamanho, negrito=False):
    caminhos = [
        "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if negrito else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
    ]
    for c in caminhos:
        if os.path.exists(c):
            return ImageFont.truetype(c, tamanho)
    return ImageFont.load_default()


def logo():
    svg = """<svg xmlns="http://www.w3.org/2000/svg" width="240" height="240" viewBox="0 0 240 240">
<defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#d4ff4f"/><stop offset="1" stop-color="#2ee66b"/></linearGradient></defs>
<rect x="14" y="14" width="212" height="212" rx="52" fill="#050807"/>
<path d="M52 62h136a20 20 0 0 1 20 20v62a20 20 0 0 1-20 20h-86l-38 34v-34H52a20 20 0 0 1-20-20V82a20 20 0 0 1 20-20z" fill="url(#g)"/>
<circle cx="78" cy="113" r="11" fill="#06130a"/><circle cx="120" cy="113" r="11" fill="#06130a"/><circle cx="162" cy="113" r="11" fill="#06130a"/>
</svg>
"""
    with open(os.path.join(RAIZ, "logo.svg"), "w", encoding="utf-8") as f:
        f.write(svg)


def medidor(d, cx, cy, raio, valor, rotulo):
    d.ellipse([cx - raio, cy - raio, cx + raio, cy + raio], outline=(40, 55, 42), width=14)
    d.arc([cx - raio, cy - raio, cx + raio, cy + raio], start=-90, end=-90 + 360 * valor / 100, fill=LIMA, width=14)
    d.text((cx, cy - 6), str(valor), font=fonte(44, True), fill=TEXTO, anchor="mm")
    d.text((cx, cy + raio + 26), rotulo, font=fonte(19), fill=MUTED, anchor="mm")


def tela(progresso=1.0):
    img = Image.new("RGB", (1200, 760), FUNDO)
    d = ImageDraw.Draw(img, "RGBA")
    for i in range(90, 0, -6):  # brilho neon no canto
        d.ellipse([1050 - i * 3, -i * 3, 1050 + i * 3, i * 3], fill=(180, 255, 60, 3))
    d.rounded_rectangle([36, 30, 96, 90], 18, fill=LIMA)
    d.text((66, 60), "201", font=fonte(24, True), fill=(6, 19, 10), anchor="mm")
    d.text((112, 38), "Mensagens Claras", font=fonte(30, True), fill=TEXTO)
    d.text((112, 74), "diretas e gentis, em qualquer canal", font=fonte(18), fill=MUTED)
    d.rounded_rectangle([900, 38, 1164, 82], 22, outline=(120, 160, 90))
    d.text((1032, 60), "local · privado · 2010", font=fonte(17), fill=LIMA, anchor="mm")
    canais = ["whatsapp", "telegram", "slack", "sms", "email", "teams"]
    d.text((44, 128), "CANAL", font=fonte(15, True), fill=MUTED)
    for i, c in enumerate(canais):
        y = 160 + i * 66
        ativo = i == 0
        d.rounded_rectangle([36, y, 216, y + 52], 26, fill=LIMA if ativo else (255, 255, 255, 14))
        d.text((60, y + 26), c, font=fonte(20, ativo), fill=(7, 20, 7) if ativo else TEXTO, anchor="lm")
    d.rounded_rectangle([244, 120, 760, 690], 30, fill=(255, 255, 255, 12), outline=(255, 255, 255, 30))
    d.text((276, 150), "SUA MENSAGEM", font=fonte(15, True), fill=MUTED)
    d.rounded_rectangle([276, 186, 728, 380], 18, fill=(0, 0, 0, 120), outline=(255, 255, 255, 35))
    d.multiline_text((298, 210), "você nunca manda aquele\nnegócio, quero agora\nqualquer hora", font=fonte(26), fill=TEXTO, spacing=10)
    d.rounded_rectangle([276, 410, 728, 474], 32, fill=LIMA)
    d.text((502, 442), "Analisar e revisar", font=fonte(23, True), fill=(6, 19, 10), anchor="mm")
    d.text((276, 510), "VERSÃO REVISADA", font=fonte(15, True), fill=MUTED)
    d.rounded_rectangle([276, 542, 728, 656], 18, fill=(212, 255, 79, 26), outline=(212, 255, 79, 90))
    revisada = "Oi, Marina! Nas últimas vezes você não\nconseguiu mandar o relatório — você\nconsegue enviar até amanhã? Obrigado!"
    corte = int(len(revisada) * progresso)
    d.multiline_text((298, 560), revisada[:corte], font=fonte(21), fill=TEXTO, spacing=7)
    d.rounded_rectangle([788, 120, 1164, 690], 30, fill=(255, 255, 255, 12), outline=(255, 255, 255, 30))
    valores = [(58, "Clareza"), (40, "Gentileza"), (55, "Direção")]
    for i, (v, rotulo) in enumerate(valores):
        medidor(d, 876 + i * 132, 250, 52, int(v * progresso), rotulo)
    d.text((820, 420), "quase lá — ajuste os\npontos abaixo", font=fonte(29, True), fill=TEXTO, spacing=8)
    for i, s in enumerate(["• troque absolutos por pedido com prazo", "• nomeie a coisa concreta", "• feche agradecendo"]):
        d.text((820, 530 + i * 42), s, font=fonte(19), fill=(207, 224, 203))
    return img


def main():
    logo()
    tela(1.0).save(os.path.join(RAIZ, "print.png"))
    quadros = [tela(p / 11).resize((800, 507)) for p in range(12)]
    quadros += [quadros[-1]] * 6
    quadros[0].save(os.path.join(RAIZ, "demo.gif"), save_all=True, append_images=quadros[1:],
                    duration=130, loop=0, optimize=True)
    print("assets do ara201 gerados em", RAIZ)


if __name__ == "__main__":
    main()
