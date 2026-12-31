# Makes the site's pictures from the app's own screens: adds the phone's status
# bar and writes ../p/<name>.webp. See ../README.md for how the screens are taken.
#   python3 pictures.py <folder of name-light.png> <folder of sb-*.png>
import json, os, sys
from PIL import Image
shots, bars = sys.argv[1:3]
here = os.path.dirname(os.path.abspath(__file__)); out = os.path.join(here, '../p')
pics = json.load(open(os.path.join(here, 'pictures.json')))
want = {x for h, t in ((v + [{}])[:2] for v in pics.values()) for x in [h, *t.values()]}
def make(name, to, width):
    f = os.path.join(shots, name + '-light.png')
    if not os.path.exists(f): return name
    im = Image.open(f).convert('RGB'); r, g, b = im.getpixel((im.width // 2, 20))
    bar = Image.open(os.path.join(bars, 'sb-%s1410.png' % ('k' if r + g + b > 380 else 'w')))
    im.paste(bar, (0, 0), bar)
    im.resize((width, round(im.height * width / im.width)), Image.LANCZOS).save(os.path.join(out, to + '.webp'), quality=84, method=6)
os.makedirs(out, exist_ok=True)
print('not taken:', [x for x in map(lambda n: make(n, n, 780), sorted(want)) if x])
for k, n in {'chats': 'order-slip-chat', 'shop': 'public-shop', 'linked': 'box-business', 'invoices': 'invoices-owed', 'stock': 'stock', 'wallet': 'wallet', 'money': 'money', 'pay': 'pay-check', 'ask': 'taskiem-order-day', 'voice': 'voice-parts', 'people': 'people-chat', 'you': 'business-chat', 'desk': 'sales-desk-order', 'team': 'team', 'payroll': 'payroll', 'schools': 'school', 'building': 'web-workflows', 'settings': 'settings-all'}.items(): make(n, 'home-' + k, 1170)
