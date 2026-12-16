#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460): teia de aranha com
nós-campo; o GIF acende os nós um a um até o alerta N+1."""
from PIL import Image, ImageDraw, ImageFont
import math, os
RAIZ = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
W, H = 820, 460

def fonte(tam, negrito=False):
    nomes = ["/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf" if negrito
             else "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf",
             "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"]
    for n in nomes:
        if os.path.exists(n):
            return ImageFont.truetype(n, tam)
    return ImageFont.load_default()

NOS = [("pedidos", 274), ("cliente", 30), ("itens", 210), ("total", 10),
       ("nome", 10), ("pedido", 3), ("sku", 100), ("status", 10)]

def cena(quadro=11):
    img = Image.new("RGB", (W, H), (25, 20, 35))
    d = ImageDraw.Draw(img)
    cx, cy = 520, 240
    for r in (52, 104, 156, 205):
        d.ellipse([cx - r, cy - r, cx + r, cy + r], outline=(143, 127, 192), width=2)
    for i in range(8):
        a = i * math.pi / 4
        d.line([cx, cy, cx + 212 * math.cos(a), cy + 212 * math.sin(a)], fill=(143, 127, 192), width=2)
    d.text((36, 36), "ARA 788", font=fonte(15, True), fill=(232, 179, 61))
    d.text((36, 58), "GraphQL Studio", font=fonte(31, True), fill=(243, 234, 216))
    d.text((36, 102), "custo 274 - profundidade 3", font=fonte(16), fill=(184, 168, 208))
    d.text((36, 128), "alerta: N+1 em pedidos.cliente", font=fonte(16), fill=(228, 87, 46))
    d.text((36, 154), "e pedidos.itens - use DataLoader", font=fonte(16), fill=(184, 168, 208))
    for i, (nome, custo) in enumerate(NOS):
        a = i * math.pi / 4 - math.pi / 2
        r = 104 + (i % 2) * 62
        x, y = cx + r * math.cos(a), cy + r * math.sin(a)
        aceso = quadro >= i + 2
        cor = (232, 179, 61) if aceso else (74, 54, 112)
        if nome in ("cliente", "itens") and quadro >= 10:
            cor = (228, 87, 46)
        d.ellipse([x - 13, y - 13, x + 13, y + 13], fill=cor, outline=(243, 234, 216), width=3)
        if aceso:
            d.text((x, y - 26), nome, font=fonte(14, True), fill=(243, 234, 216), anchor="mm")
    d.ellipse([cx - 42, cy - 42, cx + 42, cy + 42], fill=(36, 24, 57), outline=(232, 179, 61), width=4)
    d.text((cx, cy), "{ }", font=fonte(26, True), fill=(232, 179, 61), anchor="mm")
    d.text((cx, cy + 58), "GRAPHQL", font=fonte(13, True), fill=(184, 168, 208), anchor="mm")
    return img

def main():
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    cena(11).save(os.path.join(RAIZ, "assets", "print.png"))
    quadros = [cena(q) for q in range(12)]
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=200, loop=0)
    print("print.png e demo.gif gerados")

if __name__ == "__main__":
    main()
