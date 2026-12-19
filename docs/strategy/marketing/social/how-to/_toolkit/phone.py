import numpy as np
from PIL import Image, ImageDraw, ImageFilter
X0,Y0,X1,Y1,R=144,140,936,1780,110
PW,PH=X1-X0,Y1-Y0
def mask(ss=4):
    m=Image.new('L',(PW*ss,PH*ss),0)
    ImageDraw.Draw(m).rounded_rectangle((ss*1,ss*1,PW*ss-ss*1-1,PH*ss-ss*1-1),radius=R*ss,fill=255)
    return m.resize((PW,PH),Image.LANCZOS)
