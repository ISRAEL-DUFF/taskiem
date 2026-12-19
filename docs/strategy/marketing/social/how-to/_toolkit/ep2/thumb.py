import sys
sys.path.insert(0,'/tmp/claude-0/s/831663079174/scratchpad/work'); sys.path.insert(0,'/tmp/claude-0/s/831663079174/scratchpad/pitch'); sys.path.insert(0,'.')
from PIL import Image, ImageDraw, ImageFilter
from brand import font, PINE, LIME, WHITE, wordmark
from phone import mask
import banks
t=70.5
scr=banks.apply(Image.open('src/%04d.jpg'%(round(t*30)+1)).convert('RGB'),t)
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
        d.text((x,150),'HOW TO',font=font('monob',60),fill=LIME)
        for j,ln in enumerate(['Pay the','people','you owe']): d.text((x-6,210+j*160),ln,font=font('xb',170),fill=WHITE)
        d.text((x,800),'3 ways: saved, just ask, or from a chat.',font=font('m',48),fill=WHITE)
        wm=wordmark(300,True); c.paste(wm,(x,930),wm)
        phone(c,1500,560,1000,-6)
    else:
        x=90
        d.text((x,120),'HOW TO',font=font('monob',56),fill=LIME)
        d.text((x-6,190),'Pay the people',font=font('xb',112),fill=WHITE)
        d.text((x-6,315),'you owe',font=font('xb',112),fill=WHITE)
        d.text((x,465),'3 ways: saved, just ask, or from a chat.',font=font('m',40),fill=WHITE)
        phone(c,540,1200,1200,-5)
        wm=wordmark(260,True); c.paste(wm,((W-260)//2,1820),wm)
    c.convert('RGB').save(f'thumb-{o}.jpg',quality=92)
Image.open('thumb-16x9.jpg').resize((1280,720),Image.LANCZOS).save('thumb-16x9-1280x720.jpg',quality=92)
a=Image.open('thumb-16x9.jpg').resize((960,540));b=Image.open('thumb-9x16.jpg').resize((304,540))
S=Image.new('RGB',(1274,540),'white');S.paste(a,(0,0));S.paste(b,(970,0));S.save('thumbs.jpg')
