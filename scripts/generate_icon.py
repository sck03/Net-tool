"""Draw the project icon from simple geometry; Pillow is a build-artwork tool only."""
from pathlib import Path
from PIL import Image, ImageDraw

root = Path(__file__).resolve().parents[1]
image = Image.new('RGBA', (1024, 1024), (0, 0, 0, 0))
draw = ImageDraw.Draw(image)
draw.rounded_rectangle((16, 16, 1008, 1008), radius=210, fill='#102637')
draw.rounded_rectangle((84, 84, 940, 940), radius=160, fill='#127e70')
draw.line([(352, 400), (352, 720)], fill='#d8fff3', width=38)
draw.line([(410, 316), (718, 316), (718, 656)], fill='#d8fff3', width=38)
for x, y in [(238, 218), (238, 605), (603, 605)]:
    draw.rounded_rectangle((x, y, x+226, y+206), radius=22, fill='#127e70', outline='#d8fff3', width=32)
image.resize((256, 256), Image.Resampling.LANCZOS).save(root/'build/appicon.png')
image.save(root/'build/windows/icon.ico', sizes=[(16,16),(32,32),(48,48),(64,64),(128,128),(256,256)])
