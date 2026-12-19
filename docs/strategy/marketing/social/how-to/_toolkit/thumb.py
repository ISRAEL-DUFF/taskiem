import sys
sys.argv=['x','v']
sys.path.insert(0,'/tmp/claude-0/s/831663079174/scratchpad/work')
from PIL import Image, ImageDraw, ImageFilter
from brand import font, PINE, LIME, WHITE, wordmark
sys.path.insert(0,'/tmp/claude-0/s/831663079174/scratchpad/pitch')
from phone import mask
scr=Image.open('src/1105.jpg').convert('RGB')   # src 36.8: who wants what
M=mask()
def phone(c,cx,cy,h,rot):
    w=round(792*h/1640); p=Image.new('RGBA',(w,h)); p.paste(scr.resize((w,h)),(0,0)); p.putalpha(M.resize((w,h)))
    p=p.rotate(rot,expand=True,resample=Image.BICUBIC)
    sh=p.getchannel('A').filter(ImageFilter.GaussianBlur(30)).point(lambda v:int(v*.45))
    c.paste(Image.new('RGB',p.size,(5,25,18)),(cx-p.width//2+20,cy-p.height//2+30),sh)
    c.paste(p,(cx-p.width//2,cy-p.height//2),p)
for o,(W,H) in {'16x9':(1920,1080),'9x16':(1080,1920)}.items():
    c=Image.new('RGB',(W,H),PINE); d=ImageDraw.Draw(c)
    if o=='16x9':
        x=120
        d.text((x,170),'HOW TO',font=font('monob',60),fill=LIME)
        d.text((x-6,250),'Order',font=font('xb',200),fill=WHITE)
        d.text((x-6,460),'together',font=font('xb',200),fill=WHITE)
        d.text((x,720),'One basket for the whole group.',font=font('m',56),fill=WHITE)
        wm=wordmark(300,True); c.paste(wm,(x,900),wm)
        phone(c,1500,560,1000,-6)
    else:
        x=90
        d.text((x,130),'HOW TO',font=font('monob',56),fill=LIME)
        d.text((x-6,200),'Order together',font=font('xb',118),fill=WHITE)
        d.text((x,355),'One basket for the whole group.',font=font('m',48),fill=WHITE)
        phone(c,540,1150,1260,-5)
        wm=wordmark(260,True); c.paste(wm,((W-260)//2,1810),wm)
    c.save(f'thumb-{o}.png'); c.convert('RGB').save(f'thumb-{o}.jpg',quality=92)
Image.open('thumb-16x9.png').resize((1280,720),Image.LANCZOS).convert('RGB').save('thumb-16x9-1280x720.jpg',quality=92)
