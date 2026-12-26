# The voice drawings, as HTML in the app's calm look: V1 (docs/spec/voice.md
# §23, parts 1 to 3), the listening buddy (§26, parts 4 to 6) and V2 (§27,
# parts 7 and 8) V4, schools (§29, parts 9 to 11) and V5, typing by voice (§31, parts 12
# and 13) V6, riders (§33, parts 14 and 15) and V7,
# customers and parents (§35, parts 16 and 17).
# python3 mock.py OUT.html light|dark 1..8, then: node shot.cjs DIR (Playwright; .cjs as the repository is ESM).
import sys, random, os
OUT, MODE, PART = sys.argv[1], sys.argv[2], sys.argv[3]
FONTS = os.path.normpath(os.path.join(os.path.dirname(os.path.abspath(__file__)), '../../../mobile/assets/fonts'))
D = MODE == 'dark'
T = dict(bg='#0b0d0c' if D else '#ffffff', text='#e9edef' if D else '#111b21', muted='#8696a0' if D else '#667781',
    line='#1f2622' if D else '#e9edef', soft='#1f2622' if D else '#f0f2f5', chipOn='#1d3a2d' if D else '#d8fdd2',
    chipOnText='#c8f169' if D else '#0d3b2e', green='#b6f23a' if D else '#1a7f52', greenSoft='#1d3a2d' if D else '#e3f6ea',
    icon='#aebac1' if D else '#54656f', red='#f15c6d' if D else '#c8323c', amber='#ffb27a' if D else '#b4510e',
    amberSoft='#3a2a1d' if D else '#fff1e3', pine='#0d3b2e', lime='#c8f169',
    btn='#c8f169' if D else '#0d3b2e', btnText='#0d3b2e' if D else '#ffffff', panel='#141816' if D else '#f7f8fa',
    bar='#111513' if D else '#ffffff', toast='#e9edef' if D else '#1f2c33', toastText='#111b21' if D else '#ffffff',
    toastAccent='#1a7f52' if D else '#c8f169', scrim='rgba(0,0,0,.55)' if D else 'rgba(11,20,26,.35)', sheet='#141816' if D else '#ffffff')
I = {
 'back':'<path d="M15 5l-7 7 7 7"/>','more':'<circle cx="12" cy="5.5" r="1.3"/><circle cx="12" cy="12" r="1.3"/><circle cx="12" cy="18.5" r="1.3"/>',
 'mic':'<rect x="9" y="3" width="6" height="11" rx="3"/><path d="M5.5 11a6.5 6.5 0 0 0 13 0M12 17.5V21M8.5 21h7"/>',
 'chat':'<path d="M4 18.5V6a2 2 0 0 1 2-2h12a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H7.5z"/>','home':'<path d="M4 11l8-6.5 8 6.5M6 9.5V20h12V9.5"/>',
 'bank':'<path d="M3 10l9-6 9 6M5 10v8M9 10v8M15 10v8M19 10v8M3 20h18"/>','box':'<path d="M4 7.5l8-4 8 4v9l-8 4-8-4zM4 7.5l8 4 8-4M12 11.5v9"/>',
 'play':'<path d="M8 5.5v13l10.5-6.5z" fill="currentColor"/>','undo':'<path d="M9 14L4 9l5-5"/><path d="M4 9h10a6 6 0 0 1 0 12h-3"/>',
 'cloud':'<path d="M7 18h10a4 4 0 0 0 .6-7.95A6 6 0 0 0 6.1 9.2 4.5 4.5 0 0 0 7 18z"/><path d="M3 3l18 18"/>',
 'sort':'<path d="M4 13h4l2 3h4l2-3h4M4 13l2.5-7h11L20 13v6H4z"/>','edit':'<path d="M4 20h4l11-11-4-4L4 16z"/>',
 'doc':'<path d="M6 3h9l4 4v14H6zM14 3v5h5"/>','send':'<path d="M4 12l16-8-6 16-3-6z"/>','clock':'<circle cx="12" cy="12" r="8"/><path d="M12 8v4l3 2"/>',
 'tick':'<path d="M5 12l5 5 9-10"/>','cart':'<path d="M3 4h2l2.4 11h10.2L20 8H7"/><circle cx="9" cy="19" r="1.4"/><circle cx="17" cy="19" r="1.4"/>',
 'cash':'<rect x="3" y="7" width="18" height="10" rx="2"/><circle cx="12" cy="12" r="2"/>','user':'<circle cx="12" cy="8" r="4"/><path d="M4 20c1.5-4 4.5-6 8-6s6.5 2 8 6"/>',
 'q':'<circle cx="12" cy="12" r="9"/><path d="M9.5 9.5a2.5 2.5 0 1 1 3.5 2.3c-.7.3-1 .8-1 1.5V14M12 17.2v.1"/>','trash':'<path d="M5 7h14M10 7V4h4v3M7 7l1 13h8l1-13"/>',
 'lock':'<rect x="5" y="10" width="14" height="10" rx="2"/><path d="M8 10V7a4 4 0 0 1 8 0v3"/>','globe':'<circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3c3 3.5 3 14.5 0 18M12 3c-3 3.5-3 14.5 0 18"/>',
 'stock':'<path d="M4 7.5l8-4 8 4v9l-8 4-8-4z"/>','x':'<path d="M6 6l12 12M18 6L6 18"/>','search':'<circle cx="11" cy="11" r="6.5"/><path d="M20 20l-4-4"/>',
 'note':'<path d="M5 4h14v11l-5 5H5z"/><path d="M14 20v-5h5M8.5 9h7M8.5 12.5h4"/>','bell':'<path d="M6 16V11a6 6 0 0 1 12 0v5l1.5 2h-15z"/><path d="M10 20.5h4"/>',
 'chev':'<path d="M9 5l7 7-7 7"/>','hash':'<path d="M5 9h15M4 15h15M10 3L8 21M16 3l-2 18"/>',
 'school':'<path d="M3 9l9-5 9 5-9 5z"/><path d="M7 11.5V16c1.5 1.5 3 2 5 2s3.5-.5 5-2v-4.5"/>',
 'shield':'<path d="M12 3l7 3v6c0 4.5-3 7.5-7 9-4-1.5-7-4.5-7-9V6z"/>','warn':'<path d="M12 4l9 16H3z"/><path d="M12 10v4M12 17v.1"/>',
 'bolt':'<path d="M13 3L5 14h6l-1 7 8-11h-6z"/>','gauge':'<path d="M4 16a8 8 0 1 1 16 0"/><path d="M12 16l4-5"/>',
}
def ic(n,c=None,s=22,sw=1.9): return f'<svg width="{s}" height="{s}" viewBox="0 0 24 24" fill="none" stroke="{c or T["icon"]}" color="{c or T["icon"]}" stroke-width="{sw}" stroke-linecap="round" stroke-linejoin="round" style="flex:none">{I[n]}</svg>'
LAST = [('box','Orders')]
def phone(x, h=844, bar=None, over=''):
    b = tabbar(bar) if bar else ''
    return (f'<div style="position:relative;width:390px;height:{h}px;overflow:hidden;background:{T["bg"]};color:{T["text"]};font-family:Inter;flex:none;border-radius:6px;box-shadow:0 0 0 1px {T["line"]}">'
            f'<div style="height:{h - (78 if bar else 0)}px;overflow:hidden">{x}</div>{b}{over}</div>')
def tabbar(on):
    tabs=[('chat','Chats'),('home','Today'),None,('bank','Wallet'),LAST[0]]
    out=''
    for t in tabs:
        if t is None:
            out+=(f'<div style="flex:1;display:flex;justify-content:center"><div style="width:58px;height:58px;margin-top:-16px;border-radius:50%;background:{T["btn"]};display:flex;align-items:center;justify-content:center;box-shadow:0 2px 8px rgba(0,0,0,.18)">{ic("mic",T["btnText"],26,2)}</div></div>')
            continue
        n,l=t; o=l==on; ink=T['text'] if o else T['icon']
        out+=(f'<div style="flex:1;display:flex;flex-direction:column;align-items:center;gap:3px;padding-top:10px">'
              f'<div style="width:60px;height:30px;border-radius:999px;background:{T["chipOn"] if o else "transparent"};display:flex;align-items:center;justify-content:center">{ic(n,T["chipOnText"] if o else ink,23,1.9)}</div>'
              f'<div style="font:{600 if o else 500} 12.5px Inter;color:{ink}">{l}</div></div>')
    return f'<div style="position:absolute;left:0;right:0;bottom:0;height:78px;background:{T["bar"]};border-top:1px solid {T["line"]};display:flex">{out}</div>'
def head(title, right='', back=True, sub=None):
    b = f'<span style="width:40px;height:40px;display:flex;align-items:center;justify-content:center">{ic("back",T["text"],22,2)}</span>' if back else '<span style="width:10px"></span>'
    s = f'<div style="padding:2px 16px 8px;font:14px Inter;color:{T["muted"]}">{sub}</div>' if sub else ''
    return f'<div style="padding:44px 8px 6px 6px;display:flex;align-items:center;gap:4px">{b}<div style="flex:1"><div style="font:600 {20 if back else 22}px Inter">{title}</div></div>{right}</div>{s}'
def hb(n): return f'<span style="width:40px;height:40px;display:flex;align-items:center;justify-content:center">{ic(n,T["icon"],22,2)}</span>'
def label(t,r=''): return f'<div style="padding:20px 16px 6px;display:flex;justify-content:space-between;font:500 13.5px Inter;color:{T["muted"]}"><span>{t}</span><span style="color:{T["green"]};font-weight:600">{r}</span></div>'
def row(icon,title,sub=None,right='',rc=None,last=False,sub2=None):
    h=62 if sub else 52
    subs=(f'<div style="font:14px Inter;color:{T["muted"]};margin-top:2px">{sub}</div>' if sub else '')+(f'<div style="font:14px Inter;color:{T["muted"]};margin-top:1px">{sub2}</div>' if sub2 else '')
    return (f'<div style="display:flex;align-items:center;gap:22px;padding:0 16px 0 20px;min-height:{h}px"><span style="flex:none;display:flex">{ic(icon,None,23,1.8)}</span>'
            f'<div style="flex:1;min-width:0;min-height:{h}px;padding:8px 0;box-sizing:border-box;display:flex;align-items:center;border-bottom:{"0" if last else "1px solid "+T["line"]}"><div style="flex:1;min-width:0">'
            f'<div style="font:16.5px Inter">{title}</div>{subs}'
            f'</div><div style="font:500 15px Inter;color:{rc or T["text"]};flex:none;margin-left:10px;text-align:right">{right}</div></div></div>')
def chips(items, on=0):
    return (f'<div style="display:flex;gap:8px;padding:10px 16px 4px;white-space:nowrap">'+''.join(
        f'<span style="padding:7px 14px;border-radius:999px;font:500 14px Inter;background:{T["chipOn"] if i==on else T["soft"]};color:{T["chipOnText"] if i==on else T["icon"]}">{c}</span>' for i,c in enumerate(items))+'</div>')
def wave(n=34, seed=3, played=0, h=22, col=None):
    random.seed(seed); out=''
    for i in range(n):
        v=random.choice([.25,.4,.55,.7,.9,1,.6,.35])
        c = (col or T['green']) if i < played else T['muted']
        out+=f'<span style="width:3px;border-radius:2px;height:{int(4+v*(h-4))}px;background:{c};opacity:{1 if i<played else .55}"></span>'
    return f'<div style="display:flex;align-items:center;gap:2px;height:{h}px;flex:1">{out}</div>'
def player(secs='0:06', played=0, seed=3, pad='0 16px'):
    return (f'<div style="margin:{pad};display:flex;align-items:center;gap:12px;background:{T["soft"]};border-radius:999px;padding:6px 14px 6px 6px">'
            f'<div style="width:36px;height:36px;border-radius:50%;background:{T["btn"]};display:flex;align-items:center;justify-content:center">{ic("play",T["btnText"],16,0)}</div>'
            f'{wave(48,seed,played)}<span style="font:500 13px Inter;color:{T["muted"]}">{secs}</span></div>')
def mark(t): return f'<span style="color:{T["green"]};font-weight:600">{t}</span>'
def heard(words): return f'<div style="font:16.5px/1.45 Inter">“{words}”</div>'
def textbtn(t, danger=False): return f'<span style="font:600 15px Inter;color:{T["red"] if danger else T["green"]}">{t}</span>'
def cta(t): return f'<div style="margin:18px 16px 0;height:50px;border-radius:999px;background:{T["btn"]};color:{T["btnText"]};font:600 16px Inter;display:flex;align-items:center;justify-content:center">{t}</div>'
def callout(icon,title,sub,col=None):
    return (f'<div style="margin:12px 16px 0;padding:12px 14px;border-radius:14px;background:{T["panel"]};display:flex;gap:12px">{ic(icon,col or T["icon"],20,2)}'
            f'<div><div style="font:500 15px Inter">{title}</div><div style="font:14px Inter;color:{T["muted"]};margin-top:2px">{sub}</div></div></div>')
def toast(lines):
    out=''
    for t,a in lines:
        out+=(f'<div style="margin:6px 12px 0;padding:11px 14px;border-radius:12px;background:{T["toast"]};color:{T["toastText"]};font:14.5px Inter;display:flex;align-items:center;gap:10px;box-shadow:0 2px 10px rgba(0,0,0,.2)">'
              f'<span style="flex:1">{t}</span><span style="font-weight:600;color:{T["toastAccent"]}">{a}</span></div>')
    return out
def counter(t, icon='mic'):
    return f'<div style="display:inline-flex;align-items:center;gap:7px;padding:6px 12px;border-radius:999px;background:{T["soft"]};font:500 13.5px Inter;color:{T["icon"]}">{ic(icon,T["icon"],15,2)}{t}</div>'

# ---------- screens ----------
def today():
    top=(f'<div style="padding:44px 16px 4px;display:flex;align-items:center"><div style="flex:1"><div style="font:600 22px Inter">Good afternoon, Ada</div>'
         f'<div style="font:14px Inter;color:{T["muted"]};margin-top:2px">Thursday 12 March · Ada’s Kitchen</div></div>'
         f'<div style="width:40px;height:40px;border-radius:50%;background:{"#2d2a4a" if D else "#e9e3fb"};color:{"#c9b8ff" if D else "#5b3fc4"};font:600 15px Inter;display:flex;align-items:center;justify-content:center">AO</div></div>')
    pine=(f'<div style="margin:12px 16px 0;border-radius:22px;background:{T["pine"]};padding:16px 18px;color:#fff">'
          f'<div style="font:600 13.5px Inter;color:{T["lime"]}">Money in today</div><div style="font:700 30px Inter;margin-top:4px">₦45,000</div>'
          f'<div style="font:13px Inter;color:rgba(255,255,255,.72);margin-top:2px">14 sales · 9 by voice</div></div>')
    return phone(top+pine
        + label('Needs you')
        + row('sort','5 voice notes to sort','2 not understood · 3 to check', f'<span style="display:inline-block;min-width:22px;padding:2px 7px;border-radius:999px;background:{T["amberSoft"]};color:{T["amber"]};font:600 13px Inter">5</span>')
        + row('box','Order from Tunde','#AK-2 · ₦3,000 · 11:00',last=True)
        + label('Today')
        + row('cart','Sales','14 today · 9 by voice','₦45,000')
        + row('stock','Stock','2 running low',last=True),
        bar='Today')
def listening():
    page=phone(head('Today',back=False)+label('Today')+row('cart','Sales','14 today','₦45,000')+row('stock','Stock','2 running low',last=True), bar='Today',
        over=(f'<div style="position:absolute;inset:0;background:{T["scrim"]}"></div>'
              f'<div style="position:absolute;left:0;right:0;bottom:0;background:{T["sheet"]};border-radius:22px 22px 0 0;padding:14px 20px 26px">'
              f'<div style="width:36px;height:4px;border-radius:2px;background:{T["line"]};margin:0 auto 16px"></div>'
              f'<div style="display:flex;align-items:center;justify-content:space-between"><div style="font:600 18px Inter">Listening…</div>{counter("2 being read","clock")}</div>'
              f'<div style="font:14px Inter;color:{T["muted"]};margin-top:4px">Say a sale, stock, a payment or a question</div>'
              f'<div style="margin:26px 0 8px;display:flex;align-items:center;gap:14px">{wave(62,9,62,40,T["green"])}<span style="font:500 15px Inter;color:{T["muted"]}">0:04</span></div>'
              f'<div style="display:flex;align-items:center;justify-content:space-between;margin-top:26px">'
              f'<span style="font:600 16px Inter;color:{T["icon"]}">Cancel</span>'
              f'<div style="width:72px;height:72px;border-radius:50%;background:{T["btn"]};display:flex;align-items:center;justify-content:center;box-shadow:0 0 0 10px {T["greenSoft"]}">{ic("tick",T["btnText"],30,2.4)}</div>'
              f'<span style="font:600 16px Inter;color:{T["green"]}">Done</span></div>'
              f'<div style="text-align:center;font:13px Inter;color:{T["muted"]};margin-top:16px">Stops by itself when you stop talking</div></div>'))
    return page
def results():
    body=today_body()
    over=(f'<div style="position:absolute;left:0;right:0;bottom:100px">'
          + toast([('Sale recorded: 2 × rice, ₦5,000','Undo'),('Ada’s payment of ₦5,000 cash recorded','Undo'),('Not sorted yet: “sold … Indomie”','Sort')])
          + f'<div style="display:flex;justify-content:center;margin-top:10px">{counter("1 being read","clock")}</div></div>')
    return phone(body, bar='Today', over=over)
def today_body():
    return (head('Today',back=False)+label('Needs you')+row('sort','3 voice notes to sort','1 not understood · 1 message · 1 to pay','3')
            +label('Today')+row('cart','Sales','16 today · 11 by voice','₦50,000')+row('stock','Stock','2 running low',last=True))
def vrow(icon, words, line, state, sc=None, last=False, play=True):
    p = f'<div style="width:34px;height:34px;border-radius:50%;background:{T["soft"]};display:flex;align-items:center;justify-content:center;flex:none">{ic("play",T["icon"],14,0)}</div>' if play else ''
    return (f'<div style="display:flex;gap:14px;padding:0 16px;align-items:center">'
            f'<div style="flex:1;min-width:0;padding:12px 0;border-bottom:{"0" if last else "1px solid "+T["line"]};display:flex;gap:12px;align-items:center">'
            f'<div style="flex:1;min-width:0"><div style="font:16px/1.4 Inter">{words}</div>'
            f'<div style="font:13.5px Inter;color:{T["muted"]};margin-top:3px">{line} · <span style="color:{sc or T["muted"]};font-weight:{600 if sc else 400}">{state}</span></div></div>{p}</div></div>')
def tosort():
    return phone(head('Voice notes', hb('search')+hb('more'))+chips(['To sort · 5','All','Waiting to send'],0)
        + label('Not understood')
        + vrow('', f'“sold three … Indomie, uh, for …”', '12:52 · Ada', 'No amount heard', T['amber'])
        + vrow('', f'“Bisi took two carton on credit”', '12:47 · Tunde', 'No customer called Bisi', T['amber'], last=True)
        + label('Messages to check','Send all')
        + vrow('', f'“invoice {mark("Kemi")} {mark("18,500")} for hair braiding”', '12:30 · Ada', 'Invoice made, not sent', T['amber'], last=True)
        + label('To pay')
        + vrow('', f'“send {mark("45k")} to {mark("0123456789 GTB")} {mark("Chidi Okeke")} for cement”', '11:58 · Ada', 'Ready to pay', T['green'], last=True)
        + label('Said twice?')
        + vrow('', f'“sold {mark("3 Indomie")} {mark("1,500")}”', '12:41 and 12:41 · Ada', '2 sales recorded', None, last=True),
        bar=None)
def allv():
    return phone(head('Voice notes', hb('search')+hb('more'))+chips(['To sort · 5','All','Waiting to send'],1)
        + label('Today','14')
        + vrow('', f'“sold {mark("2 rice")} {mark("5k")}”', '12:58 · Ada', 'Sale recorded')
        + vrow('', f'“{mark("Ada")} paid {mark("5,000")} cash”', '12:57 · Ada', 'Payment recorded')
        + vrow('', f'“{mark("20 cartons")} of {mark("Peak milk")} came in”', '12:20 · Tunde', 'Stock recorded')
        + vrow('', f'“how much came in today?”', '12:10 · Ada', 'Answered: ₦38,000')
        + vrow('', f'“sold {mark("1 jollof")} {mark("2,500")}”', '11:40 · Ada', 'Undone')
        + vrow('', f'“{mark("change jollof rice price")} to {mark("2,800")}”', '11:31 · Ada', 'Waiting for a tap', T['amber'])
        + vrow('', f'“okay, okay, I go call you back”', '11:02 · Ada', 'Nothing to do', last=True), bar=None)
def waiting():
    return phone(head('Voice notes', hb('more'))+chips(['To sort · 5','All','Waiting to send · 3'],2)
        + callout('cloud','No network','3 voice notes are safe on this phone. They are sent by themselves when the network is back, and recorded at the time you said them.', T['amber'])
        + label('On this phone')
        + vrow('', 'Said at 13:05 · 0:05', 'Ada', 'Waiting to send', T['amber'])
        + vrow('', 'Said at 13:04 · 0:07', 'Ada', 'Waiting to send', T['amber'])
        + vrow('', 'Said at 13:02 · 0:04', 'Ada', 'Waiting to send', T['amber'], last=True)
        + f'<div style="padding:14px 16px 0;font:14px Inter;color:{T["muted"]}">Today’s figures show +3 waiting until they are read.</div>'
        + f'<div style="padding:16px 16px 0">{textbtn("Try sending now")}</div>', bar=None)
def sortone():
    return phone(head('Not understood', hb('more'), sub='12:52 · Ada · 0:06')
        + player('0:06', 11, 5, '8px 16px 0')
        + label('What was heard')
        + f'<div style="padding:0 16px">{heard("sold three … Indomie, uh, for …")}</div>'
        + callout('q','No amount heard','A sale needs what it was sold for. Listen, then change the words or fill it in.', T['amber'])
        + label('What Taskiem read')
        + row('cart','Sale','3 × Indomie (carton) · amount missing',last=True)
        + cta('Fill it in')
        + f'<div style="display:flex;justify-content:center;gap:28px;padding:18px 16px 0">{textbtn("Change the words")}{textbtn("Nothing to do")}</div>'
        + f'<div style="padding:22px 16px 0;font:13.5px Inter;color:{T["muted"]};text-align:center">Filling it in opens the sale with what was read.</div>', bar=None)
def held():
    msg=(f'<div style="margin:0 16px;padding:12px 14px;border-radius:14px;background:{T["panel"]};font:15px/1.45 Inter">'
         f'Hello Kemi, here is your invoice from Ada’s Kitchen: <b>₦18,500</b> for hair braiding, due 19 March. Pay to Wema Bank 9900 000 001.</div>')
    return phone(head('Message to check', hb('more'), sub='12:30 · Ada · by voice')
        + player('0:04', 0, 8, '8px 16px 0')
        + f'<div style="padding:12px 16px 0">{heard("invoice "+mark("Kemi")+" "+mark("18,500")+" for hair braiding")}</div>'
        + label('Made')
        + row('doc','Invoice INV-0142','Kemi Adeyemi · due 19 March','₦18,500',last=True)
        + label('Will be sent to Kemi on WhatsApp') + msg
        + cta('Send')
        + f'<div style="display:flex;justify-content:center;gap:28px;padding:18px 16px 0">{textbtn("Change first")}{textbtn("Don’t send",True)}</div>'
        + f'<div style="padding:20px 16px 0;font:13.5px Inter;color:{T["muted"]};text-align:center">Nothing reaches Kemi until you send it. Don’t send keeps the invoice.</div>', bar=None)
def sale():
    return phone(head('Sale', hb('more'), sub='Today 12:41 · by voice')
        + f'<div style="padding:10px 16px 0"><div style="font:500 13.5px Inter;color:{T["muted"]}">Total</div><div style="font:700 28px Inter;margin-top:2px">₦5,000</div>'
        + f'<div style="font:14px Inter;color:{T["muted"]};margin-top:2px">Cash · recorded by Ada</div></div>'
        + label('What was said')
        + player('0:05', 14, 2, '0 16px')
        + f'<div style="padding:10px 16px 0">{heard("sold "+mark("two rice")+" "+mark("5k"))}</div>'
        + f'<div style="padding:6px 16px 0;font:13.5px Inter;color:{T["muted"]}">Kept until 10 June · the words stay with the sale</div>'
        + label('Items')
        + row('cart','Rice (bag)','2 × ₦2,500','₦5,000',last=True)
        + label('')
        + row('undo','Undo this sale','Puts the 2 bags of rice back in stock')
        + row('trash','Delete the recording','The sale and its words stay',last=True), bar=None)
def settings():
    tog=lambda on: f'<span style="width:44px;height:26px;border-radius:999px;background:{T["green"] if on else T["soft"]};display:inline-flex;align-items:center;padding:3px;box-sizing:border-box;justify-content:{"flex-end" if on else "flex-start"}"><span style="width:20px;height:20px;border-radius:50%;background:{"#0b0d0c" if (on and D) else "#fff"}"></span></span>'
    return phone(head('Voice', hb('more'))
        + label('Voice')
        + row('mic','Use your voice','The microphone in the bar, for everyone in the business',tog(True))
        + row('bolt','Record at once','Sales, stock, payments and orders without a tap. Paying always asks.',tog(True),last=True)
        + label('Recordings')
        + row('clock','Keep recordings','The words stay with the record','90 days')
        + row('gauge','A big figure waits','Ten times your usual · now ₦25,000 for a sale','Learnt',last=True)
        + label('This month')
        + row('mic','Minutes used','612 voice notes · 4 people','58 of 600',last=True)
        + label('Languages')
        + row('globe','English, Pidgin','Ready')
        + row('globe','Yoruba, Hausa, Igbo','Beta: more waits to be sorted',last=True), bar=None)
def firsttime():
    sheet=(f'<div style="position:absolute;inset:0;background:{T["scrim"]}"></div>'
           f'<div style="position:absolute;left:0;right:0;bottom:0;background:{T["sheet"]};border-radius:22px 22px 0 0;padding:14px 20px 26px">'
           f'<div style="width:36px;height:4px;border-radius:2px;background:{T["line"]};margin:0 auto 18px"></div>'
           f'<div style="width:52px;height:52px;border-radius:50%;background:{T["greenSoft"]};display:flex;align-items:center;justify-content:center">{ic("mic",T["green"],26,2)}</div>'
           f'<div style="font:600 20px Inter;margin-top:14px">Talk to Taskiem</div>'
           f'<div style="font:15px/1.5 Inter;color:{T["muted"]};margin-top:6px">Say a sale, stock, a payment or a question, and keep going. Taskiem records what it understands and keeps the rest for you to sort.</div>'
           + ''.join(f'<div style="display:flex;gap:12px;margin-top:14px">{ic(i,T["icon"],20,2)}<div style="font:14.5px/1.45 Inter">{t}</div></div>' for i,t in [
               ('undo','Everything can be undone. Paying always asks for your PIN.'),
               ('clock','Your recording is kept 90 days so you can play it back; you can delete it.'),
               ('lock','It is sent to a speech service to be put in words, and not used to train it.')])
           + f'<div style="margin-top:22px;height:50px;border-radius:999px;background:{T["btn"]};color:{T["btnText"]};font:600 16px Inter;display:flex;align-items:center;justify-content:center">Start talking</div>'
           f'<div style="text-align:center;margin-top:14px">{textbtn("Not now")}</div></div>')
    return phone(today_body(), bar='Today', over=sheet)

# ---------- the listening buddy (§25, §26) ----------
def pill(t, on=False):
    return f'<span style="padding:8px 15px;border-radius:999px;font:500 15px Inter;background:{T["chipOn"] if on else T["soft"]};color:{T["chipOnText"] if on else T["text"]}">{t}</span>'
def pills(ts, pad='10px 16px 0'):
    return f'<div style="display:flex;flex-wrap:wrap;gap:8px;padding:{pad}">'+''.join(pill(t) for t in ts)+'</div>'
def qrow(ask, said, meta, taps, last=False):
    return (f'<div style="padding:12px 16px 14px;border-bottom:{"0" if last else "1px solid "+T["line"]}">'
            f'<div style="display:flex;gap:12px;align-items:flex-start"><div style="flex:1"><div style="font:500 16.5px/1.4 Inter">{ask}</div>'
            f'<div style="font:14px Inter;color:{T["muted"]};margin-top:3px">“{said}” · {meta}</div></div>'
            f'<div style="width:34px;height:34px;border-radius:50%;background:{T["soft"]};display:flex;align-items:center;justify-content:center;flex:none">{ic("play",T["icon"],14,0)}</div></div>'
            + pills(taps, '10px 0 0') + '</div>')
def nrow(words, about, meta, last=False):
    return (f'<div style="display:flex;gap:20px;padding:0 16px 0 20px;align-items:center"><span style="display:flex">{ic("note",None,22,1.8)}</span>'
            f'<div style="flex:1;min-width:0;padding:11px 0;border-bottom:{"0" if last else "1px solid "+T["line"]};display:flex;gap:12px;align-items:center">'
            f'<div style="flex:1;min-width:0"><div style="font:16px/1.4 Inter">“{words}”</div>'
            f'<div style="font:13.5px Inter;color:{T["muted"]};margin-top:3px">{about} · {meta}</div></div>'
            f'<div style="width:34px;height:34px;border-radius:50%;background:{T["soft"]};display:flex;align-items:center;justify-content:center;flex:none">{ic("play",T["icon"],14,0)}</div></div></div>')
def search(t):
    return f'<div style="margin:8px 16px 2px;height:42px;border-radius:999px;background:{T["soft"]};display:flex;align-items:center;gap:10px;padding:0 14px;font:15px Inter;color:{T["muted"]}">{ic("search",T["muted"],18,2)}{t}</div>'
def b_lines():
    over=(f'<div style="position:absolute;left:0;right:0;bottom:100px">'
          + toast([('Recorded: 2 rice, ₦5,000','Undo'),('Kept as a note: Ada will pay on Friday','See'),('One question about the Indomie','Answer')])
          + f'<div style="display:flex;justify-content:center;margin-top:10px">{counter("1 being read","clock")}</div></div>')
    return phone(b_today_body(), bar='Today', over=over)
def b_today_body():
    return (head('Today',back=False)+label('Needs you')+row('q','Taskiem has 1 question','About the Indomie',last=True)
          +label('Today')+row('cart','Sales','16 today · 11 by voice','₦50,000')+row('note','Notes','3 kept today')+row('stock','Stock','2 running low',last=True))
def b_today():
    top=(f'<div style="padding:44px 16px 4px;display:flex;align-items:center"><div style="flex:1"><div style="font:600 22px Inter">Good morning, Ada</div>'
         f'<div style="font:14px Inter;color:{T["muted"]};margin-top:2px">Friday 13 March · Ada’s Kitchen</div></div>'
         f'<div style="width:40px;height:40px;border-radius:50%;background:{"#2d2a4a" if D else "#e9e3fb"};color:{"#c9b8ff" if D else "#5b3fc4"};font:600 15px Inter;display:flex;align-items:center;justify-content:center">AO</div></div>')
    pine=(f'<div style="margin:12px 16px 0;border-radius:22px;background:{T["pine"]};padding:16px 18px;color:#fff">'
          f'<div style="font:600 13.5px Inter;color:{T["lime"]}">Money in today</div><div style="font:700 30px Inter;margin-top:4px">₦12,500</div>'
          f'<div style="font:13px Inter;color:rgba(255,255,255,.72);margin-top:2px">5 sales · 4 by voice</div></div>')
    return phone(top+pine+label('Needs you')
        + row('q','Taskiem has 2 questions','When you have a minute')
        + row('note','Ada said she’d pay today','Your note on Tuesday · she owes ₦5,000',last=True)
        + label('Today')
        + row('cart','Sales','5 today · 4 by voice','₦12,500')
        + row('note','6 notes last week','3 about prices · 2 about customers',last=True), bar='Today')
def b_questions():
    return phone(head('Voice', hb('search')+hb('more'))+chips(['Questions · 4','Notes','Everything'],0)
        + label('Send or pay')
        + qrow('I made Kemi’s invoice for ₦18,500. Send it?', 'invoice Kemi 18,500 for hair braiding', '12:30', ['Send','Change first','Don’t send'])
        + qrow('Pay Chidi Okeke ₦45,000 for cement?', 'send 45k to Chidi for cement', '11:58', ['Pay','Not now'], last=True)
        + label('Questions')
        + qrow('How much were the 3 Indomie?', 'sold three Indomie, uh, for…', '12:52', ['₦1,500','₦4,500','Just keep it'])
        + qrow('Who is Bisi?', 'Bisi took two carton on credit', '12:47 · Tunde', ['Bisola Ade','Bisi Market','Someone new'], last=True), bar=None)
def b_question():
    return phone(head('A question', hb('more'), sub='Today 12:52 · Ada · 0:06')
        + player('0:06', 11, 5, '8px 16px 0')
        + f'<div style="padding:14px 16px 0;font:14px Inter;color:{T["muted"]}">You said</div>'
        + f'<div style="padding:4px 16px 0">{heard("sold three Indomie, uh, for…")}</div>'
        + f'<div style="padding:22px 16px 0;font:600 20px/1.35 Inter">How much were the 3 Indomie?</div>'
        + f'<div style="padding:4px 16px 0;font:14px Inter;color:{T["muted"]}">Your usual: ₦500 each</div>'
        + pills(['₦1,500','₦4,500'], '14px 16px 0')
        + f'<div style="margin:22px 16px 0;height:50px;border-radius:999px;background:{T["btn"]};color:{T["btnText"]};font:600 16px Inter;display:flex;align-items:center;justify-content:center;gap:10px">{ic("mic",T["btnText"],20,2)}Answer by voice</div>'
        + f'<div style="text-align:center;padding:16px 0 0">{textbtn("Type it")}</div>'
        + label('Or')
        + row('edit','Change what I heard','Read again as you put it')
        + row('cart','Do it myself','The sale, with what I read')
        + row('note','Just keep it','As a note, nothing recorded',last=True)
        + f'<div style="padding:14px 16px 0;font:13.5px Inter;color:{T["muted"]};text-align:center">I’ll record the sale when you answer. No rush: I keep it and its recording until then.</div>', bar=None)
def b_notes():
    return phone(head('Voice', hb('more'))+chips(['Questions · 4','Notes','Everything'],1)
        + search('Search your notes')
        + label('Today')
        + nrow('Ada said she will pay on Friday', 'Ada Obi · Friday 13 March', '12:57')
        + nrow('rice is going up next week, Mama Nkechi said', 'Rice (bag) · Mama Nkechi', '12:21', last=True)
        + label('This week')
        + nrow('the freezer is making noise again', 'The shop', 'Wed 11:40')
        + nrow('remember to ask Tunde about the carton he broke', 'Tunde (staff)', 'Tue 17:05')
        + nrow('Saturdays are slow since the road was closed', 'Sales', 'Mon 19:30', last=True), bar=None)
def b_note():
    return phone(head('Note', hb('more'), sub='Tuesday 10 March, 12:57 · Ada · by voice')
        + player('0:04', 0, 4, '8px 16px 0')
        + f'<div style="padding:12px 16px 0">{heard("Ada said she will pay on Friday")}</div>'
        + f'<div style="padding:6px 16px 0;font:13.5px Inter;color:{T["muted"]}">Kept as a note · the recording until 8 June, the words always</div>'
        + label('About')
        + row('user','Ada Obi','Customer · owes ₦5,000')
        + row('clock','Friday 13 March','I’ll bring it back that morning',last=True)
        + label('Do something with it')
        + row('note','Make it into something','A debt, a task or a reminder, with what you said')
        + row('edit','Change the words')
        + row('trash','Delete the note',last=True), bar=None)
def b_customer():
    return phone(head('Ada Obi', hb('more'), sub='Customer since January · 0803 555 0142')
        + f'<div style="padding:10px 16px 0"><div style="font:500 13.5px Inter;color:{T["muted"]}">Owes you</div><div style="font:700 28px Inter;margin-top:2px">₦5,000</div>'
        + f'<div style="font:14px Inter;color:{T["muted"]};margin-top:2px">1 debt · since 2 March</div></div>'
        + label('Notes','See all 4')
        + nrow('Ada said she will pay on Friday', 'Friday 13 March', 'Tue')
        + nrow('she wants the big pot of jollof for her daughter’s party', 'April', '4 March')
        + nrow('Ada says end of the month for the balance', 'End of March', '2 March', last=True)
        + label('Recent')
        + row('cart','Sale on credit','2 March · by voice','₦5,000')
        + row('cash','Paid','14 February','₦3,000',last=True), bar=None)
def b_ask():
    sheet=(f'<div style="position:absolute;inset:0;background:{T["scrim"]}"></div>'
           f'<div style="position:absolute;left:0;right:0;bottom:0;background:{T["sheet"]};border-radius:22px 22px 0 0;padding:14px 20px 26px">'
           f'<div style="width:36px;height:4px;border-radius:2px;background:{T["line"]};margin:0 auto 16px"></div>'
           f'<div style="font:14px Inter;color:{T["muted"]}">You asked</div>'
           f'<div style="font:16.5px Inter;margin-top:3px">“what did Ada say about paying?”</div>'
           f'<div style="font:600 18px/1.4 Inter;margin-top:16px">Ada said twice when she’d pay. She owes you ₦5,000.</div>'
           + ''.join(f'<div style="margin-top:12px;padding:10px 12px;border-radius:14px;background:{T["panel"]}"><div style="font:15px Inter">“{w}”</div><div style="display:flex;align-items:center;gap:10px;margin-top:8px"><div style="width:30px;height:30px;border-radius:50%;background:{T["soft"]};display:flex;align-items:center;justify-content:center">{ic("play",T["icon"],12,0)}</div><span style="font:13.5px Inter;color:{T["muted"]}">{m}</span></div></div>' for w,m in [
               ('Ada said she will pay on Friday','Your note, Tuesday 10 March'),('Ada says end of the month for the balance','Your note, 2 March')])
           + f'<div style="display:flex;justify-content:center;gap:28px;margin-top:18px">{textbtn("See Ada")}{textbtn("All her notes")}</div></div>')
    return phone(b_today_body(), bar='Today', over=sheet)
def b_everything():
    return phone(head('Voice', hb('search')+hb('more'))+chips(['Questions · 4','Notes','Everything'],2)
        + label('Today','14')
        + vrow('', f'“sold {mark("2 rice")} {mark("5k")}”', '12:58 · Ada', 'Recorded')
        + vrow('', f'“{mark("Ada")} said she will pay on {mark("Friday")}”', '12:57 · Ada', 'Kept as a note')
        + vrow('', f'“sold three {mark("Indomie")}, uh, for…”', '12:52 · Ada', 'Asked: how much? · ₦1,500, recorded')
        + vrow('', f'“how much came in today?”', '12:10 · Ada', 'Answered: ₦38,000')
        + vrow('', f'“sold {mark("1 jollof")} {mark("2,500")}”', '11:40 · Ada', 'Undone')
        + vrow('', f'“invoice {mark("Kemi")} {mark("18,500")}”', '11:31 · Ada', 'Asking: send it?', T['green'])
        + vrow('', f'“okay, okay, I go call you back”', '11:02 · Ada', 'Kept, nothing to do', last=True), bar=None)
def b_first():
    sheet=(f'<div style="position:absolute;inset:0;background:{T["scrim"]}"></div>'
           f'<div style="position:absolute;left:0;right:0;bottom:0;background:{T["sheet"]};border-radius:22px 22px 0 0;padding:14px 20px 26px">'
           f'<div style="width:36px;height:4px;border-radius:2px;background:{T["line"]};margin:0 auto 18px"></div>'
           f'<div style="width:52px;height:52px;border-radius:50%;background:{T["greenSoft"]};display:flex;align-items:center;justify-content:center">{ic("mic",T["green"],26,2)}</div>'
           f'<div style="font:600 20px Inter;margin-top:14px">I’m listening</div>'
           f'<div style="font:15px/1.5 Inter;color:{T["muted"]};margin-top:6px">Tell me your sales, stock and payments, or anything you want to remember, and keep going. I record what I can, keep your notes, and ask you when I’m not sure.</div>'
           + ''.join(f'<div style="display:flex;gap:12px;margin-top:14px">{ic(i,T["icon"],20,2)}<div style="font:14.5px/1.45 Inter">{t}</div></div>' for i,t in [
               ('note','Say “note” or just say it: what isn’t a sale or a payment, I keep as a note for you.'),
               ('q','I wait for your answer as long as it takes. Paying and messages always wait for you.'),
               ('lock','Your recordings are kept 90 days; you can delete them. They are put in words by a speech service and not used to train it.')])
           + f'<div style="margin-top:22px;height:50px;border-radius:999px;background:{T["btn"]};color:{T["btnText"]};font:600 16px Inter;display:flex;align-items:center;justify-content:center">Start talking</div>'
           f'<div style="text-align:center;margin-top:14px">{textbtn("Not now")}</div></div>')
    return phone(b_today_body(), bar='Today', over=sheet)

# ---------- V2 (§27): several things, questions answered, numbers, names ----------
def part(n, of): return f'<span style="font:500 12.5px Inter;color:{T["muted"]};padding:1px 7px;border-radius:999px;background:{T["soft"]};margin-left:6px">{n} of {of}</span>'
def thing(icon, title, sub, state, sc=None, act='', last=False, taps=None):
    t = pills(taps, '10px 0 0') if taps else ''
    return (f'<div style="display:flex;gap:20px;padding:0 16px 0 20px"><span style="display:flex;padding-top:14px">{ic(icon,None,22,1.8)}</span>'
            f'<div style="flex:1;min-width:0;padding:12px 0;border-bottom:{"0" if last else "1px solid "+T["line"]}">'
            f'<div style="display:flex;gap:10px;align-items:flex-start"><div style="flex:1;min-width:0"><div style="font:16.5px/1.4 Inter">{title}</div>'
            f'<div style="font:14px Inter;color:{T["muted"]};margin-top:2px">{sub} · <span style="color:{sc or T["muted"]};font-weight:{600 if sc else 400}">{state}</span></div></div>'
            f'<div style="padding-top:2px">{textbtn(act) if act else ""}</div></div>{t}</div></div>')
def v2_lines():
    over=(f'<div style="position:absolute;left:0;right:0;bottom:100px">'
          + f'<div style="margin:0 16px 2px;font:500 12.5px Inter;color:{T["muted"]}">From one voice note</div>'
          + toast([('Recorded: 2 rice, 1 beans, ₦6,500','Undo'),('Recorded: Ada paid ₦5,000 cash','Undo'),('One question about the gas','Answer')])
          + '</div>')
    body=(head('Today',back=False)+label('Needs you')+row('q','Taskiem has 1 question','About the gas',last=True)
          +label('Today')+row('cart','Sales','17 today · 12 by voice','₦56,500')+row('stock','Stock','2 running low',last=True))
    return phone(body, bar='Today', over=over)
def v2_note():
    return phone(head('Voice note', hb('more'), sub='Today 12:58 · Ada · 0:09')
        + player('0:09', 0, 12, '8px 16px 0')
        + f'<div style="padding:12px 16px 0">{heard("sold "+mark("two rice")+" and "+mark("one beans")+" "+mark("six thousand five hundred")+", "+mark("Ada")+" paid "+mark("5k")+" cash, and I bought gas")}</div>'
        + label('3 things in it')
        + thing('cart','Sale: 2 rice, 1 beans','₦6,500 cash','Recorded',None,'Undo')
        + thing('cash','Ada Obi paid you','₦5,000 cash · owes nothing now','Recorded',None,'Undo')
        + thing('q','How much was the gas?','“I bought gas”','A question',T['green'],'',True,['₦6,000','₦12,000','Just keep it'])
        + f'<div style="padding:18px 16px 0;font:13.5px Inter;color:{T["muted"]};text-align:center">Each is its own: undo one, the others stay.</div>'
        + label('')
        + row('edit','Change the words','Read again, all 3')
        + row('trash','Delete the recording','What it made and its words stay',last=True), bar=None)
def v2_everything():
    return phone(head('Voice', hb('search')+hb('more'))+chips(['Questions · 1','Notes','Everything'],2)
        + label('Today','16')
        + vrow('', f'“…and I bought {mark("gas")}”{part(3,3)}', '12:58 · Ada', 'Asked: how much?', T['green'])
        + vrow('', f'“{mark("Ada")} paid {mark("5k")} cash”{part(2,3)}', '12:58 · Ada', 'Recorded')
        + vrow('', f'“sold {mark("two rice")} and {mark("one beans")}…”{part(1,3)}', '12:58 · Ada', 'Recorded')
        + vrow('', f'“{mark("twenty")} cartons of {mark("Peak milk")} came in”', '12:20 · Tunde', 'Recorded')
        + vrow('', f'“how much came in today?”', '12:10 · Ada', 'Answered: ₦38,000')
        + vrow('', f'“okay, okay, I go call you back”', '11:02 · Ada', 'Kept, nothing to do', last=True), bar=None)
def v2_answer_line():
    over=(f'<div style="position:absolute;left:0;right:0;bottom:100px">'
          + toast([('₦38,000 came in today, 14 sales','See')])
          + '</div>')
    return phone(b_today_body(), bar='Today', over=over)
def v2_answer():
    big=lambda t,sub: f'<div style="padding:18px 16px 0"><div style="font:700 28px Inter">{t}</div><div style="font:14px Inter;color:{T["muted"]};margin-top:3px">{sub}</div></div>'
    return phone(head('You asked', hb('more'), sub='Today 13:10 · Ada · 0:03')
        + player('0:03', 0, 6, '8px 16px 0')
        + f'<div style="padding:12px 16px 0">{heard("how much came in today?")}</div>'
        + big('₦38,000','came in today, by 13:10')
        + label('In it')
        + row('cart','14 sales','9 by voice','₦33,000')
        + row('cash','2 payments','Ada Obi, Mama Nkechi','₦5,000',last=True)
        + cta('See today’s money')
        + f'<div style="padding:16px 16px 0;font:13.5px Inter;color:{T["muted"]};text-align:center">Only shown: nothing is recorded when you ask.</div>', bar=None)
def v2_not_yours():
    over=(f'<div style="position:absolute;left:0;right:0;bottom:100px">'
          + toast([('You can’t see the business’s money: ask Ada','OK'),('Rice (bag): 12 left','See')])
          + '</div>')
    body=(head('Today',back=False,sub='Tunde · staff at Ada’s Kitchen')+label('Today')+row('cart','Your sales','6 today','₦9,000')+row('box','Orders','2 to get ready',last=True))
    return phone(body, bar='Today', over=over)
def v2_names():
    chip=lambda t: f'<span style="padding:6px 12px;border-radius:999px;font:14px Inter;background:{T["soft"]}">{t}</span>'
    wrap=lambda ts: f'<div style="display:flex;flex-wrap:wrap;gap:7px;padding:4px 16px 0">'+''.join(chip(t) for t in ts)+'</div>'
    return phone(head('Names I listen for', hb('more'))
        + f'<div style="padding:4px 16px 0;font:14.5px/1.5 Inter;color:{T["muted"]}">Sent with each recording so I hear them right.</div>'
        + label('Your products','42')
        + wrap(['Rice (bag)','Indomie','Peak milk','Jollof rice','Beans','Garri','Ofada','Zobo','+34'])
        + label('Staff and riders, first names only','5')
        + wrap(['Tunde','Kunle','Bisola','Emeka','Ngozi'])
        + label('Never sent')
        + row('lock','Customers’ and suppliers’ names','Matched here, after the words come back, one letter off as when you type',last=True)
        + label('Numbers')
        + row('hash','Said as you say them','“forty-five thousand”, “five k”, “one point two million”, “double five”')
        + row('gauge','Account numbers are never guessed','Nine or eleven digits heard: I ask',last=True), bar=None)
def v2_settings():
    tog=lambda on: f'<span style="width:44px;height:26px;border-radius:999px;background:{T["green"] if on else T["soft"]};display:inline-flex;align-items:center;padding:3px;box-sizing:border-box;justify-content:{"flex-end" if on else "flex-start"}"><span style="width:20px;height:20px;border-radius:50%;background:{"#0b0d0c" if (on and D) else "#fff"}"></span></span>'
    chev=ic('chev',T['icon'],18,2)
    return phone(head('Voice', hb('more'))
        + label('Voice')
        + row('mic','Use your voice','The microphone in the bar, for everyone in the business',tog(True))
        + row('bolt','Record at once','Sales, stock, payments and orders without a tap. Paying always asks.',tog(True))
        + row('note','Bring notes back on their day','',tog(True),last=True)
        + label('Hearing')
        + row('user','Names I listen for','42 products · 5 staff and riders',chev)
        + row('globe','Languages','English, Pidgin ready · 3 in beta',chev,last=True)
        + label('Recordings')
        + row('clock','Keep recordings','The words stay with the record','90 days')
        + row('gauge','A big figure waits','Ten times your usual · now ₦25,000 for a sale','Learnt',last=True), bar=None)

# ---------- V4 (§29): schools ----------
def face(ini, tint):
    return f'<span style="width:40px;height:40px;border-radius:50%;background:{tint};color:{T["pine"] if not D else T["text"]};font:600 14px Inter;display:flex;align-items:center;justify-content:center;flex:none">{ini}</span>'
TINTS = ['#f6dfd3','#cdeee8','#fde3d8','#d6f0ee','#e7e0f8','#dff3d6'] if not D else ['#3a2c25','#1f3a36','#3b2a24','#1f3633','#2e2840','#263822']
def srow(ini, ti, name, sub, right='', rc=None, last=False, hi=False):
    bg = f'background:{T["greenSoft"]};' if hi else ''
    return (f'<div style="display:flex;align-items:center;gap:14px;padding:0 16px;{bg}">{face(ini,TINTS[ti])}'
            f'<div style="flex:1;min-width:0;padding:10px 0;border-bottom:{"0" if last else "1px solid "+T["line"]};display:flex;align-items:center">'
            f'<div style="flex:1;min-width:0"><div style="font:16.5px Inter">{name}</div><div style="font:14px Inter;color:{T["muted"]};margin-top:2px">{sub}</div></div>'
            f'<div style="font:600 16px Inter;color:{rc or T["text"]};margin-left:10px;text-align:right">{right}</div></div></div>')
def big(t, sub, eyebrow=''):
    e = f'<div style="font:500 13.5px Inter;color:{T["muted"]}">{eyebrow}</div>' if eyebrow else ''
    return f'<div style="padding:14px 16px 0">{e}<div style="font:700 28px Inter;margin-top:2px">{t}</div><div style="font:14px Inter;color:{T["muted"]};margin-top:3px">{sub}</div></div>'
def lines(over_bottom, items, cap=''):
    c = f'<div style="margin:0 16px 2px;font:500 12.5px Inter;color:{T["muted"]}">{cap}</div>' if cap else ''
    return f'<div style="position:absolute;left:0;right:0;bottom:{over_bottom}px">{c}{toast(items)}</div>'
def links(*ts): return '<div style="display:flex;gap:22px;padding:16px 16px 0">'+''.join(textbtn(t) for t in ts)+'</div>'
def note(t): return f'<div style="padding:16px 16px 0;font:13.5px Inter;color:{T["muted"]};text-align:center">{t}</div>'

# The bursar
def s_school():
    LAST[0]=('school','School')
    over = lines(100, [('Cash ₦120,000 from Ada Obi: waits for Mrs Bello to approve','See'),
                       ('Reminder to the Okafors ready, not sent','Send')], 'From one voice note')
    body = (head('School', hb('school'), back=False, sub='First term · 2026/2027')
        + big('₦18,420,000','of ₦25,940,000 · 412 of 418 invoiced','Collected')
        + label('Needs you')
        + row('cash','1 cash payment waiting','Ada Obi, ₦120,000 · Mrs Bello approves it', '')
        + row('send','1 reminder not sent','The Okafors · 2 children','',last=True)
        + label('This term')
        + row('clock','This week','collected since Monday','₦2,310,000')
        + row('bell','Owed','₦3,180,000 overdue','₦7,520,000',T['red'],last=True))
    out = phone(body, bar='School', over=over); LAST[0]=('box','Orders'); return out
def s_cash():
    return phone(head('Voice note', hb('more'), sub='Today 10:12 · Mr Adebayo, bursar · 0:07')
        + player('0:07', 0, 21, '8px 16px 0')
        + f'<div style="padding:12px 16px 0">{heard(mark("Ada Obi")+" paid "+mark("120 thousand")+" cash for "+mark("school fees")+", and send a reminder to the "+mark("Okafors"))}</div>'
        + label('2 things in it')
        + thing('cash','Cash ₦120,000 for Ada Obi','JSS 2A · school fees, first term','Waits for a second person',T['amber'],'Undo')
        + thing('send','Reminder to the Okafors','Tolu and Dayo · ₦184,500 owed','Not sent yet',T['amber'],'Send',True)
        + label('As any cash')
        + row('shield','Mrs Bello approves it','Cash is counted by a second person, as when it is typed; she has been told')
        + row('doc','The receipt goes when it is approved','To Ada’s guardian, by WhatsApp',last=True), bar=None)
def s_owes():
    return phone(head('You asked', hb('more'), sub='Today 10:20 · Mr Adebayo · 0:03')
        + player('0:03', 0, 8, '8px 16px 0')
        + f'<div style="padding:12px 16px 0">{heard("who still owes in "+mark("JSS2")+"?")}</div>'
        + big('₦1,240,000','owed in JSS 2 by 9 students · 4 overdue')
        + label('Owing the most')
        + srow('TA',0,'Tolu Adeyemi','JSS 2A · 41 days late','₦184,500')
        + srow('DO',1,'Dayo Okafor','JSS 2B · promised by Fri 11 Dec','₦160,000')
        + srow('NE',2,'Ngozi Eze','JSS 2A · 12 days late','₦96,000',last=True)
        + cta('See all 9 in Debtors')
        + note('Only shown: nothing is sent when you ask.'), bar=None)
def s_remind():
    msg = (f'<div style="margin:10px 16px 0;padding:12px 14px;border-radius:14px;background:{T["panel"]};font:15px/1.5 Inter">'
           'Good morning. This is Bright Future School. Tolu (JSS 2A) and Dayo (JSS 2B) owe ₦184,500 for first term fees. '
           'Pay into 0123456789 (Wema) or see the family page: brightfuture.taskiem.ng/f/okafor</div>')
    return phone(head('Reminder', hb('more'), sub='From your voice note · 10:12')
        + label('To the Okafors')
        + row('user','Mrs Okafor','by WhatsApp · the family’s guardian')
        + row('school','2 children','Tolu JSS 2A · Dayo JSS 2B', '₦184,500', last=True)
        + label('The message')
        + msg
        + cta('Send')
        + links('Don’t send', 'Change it')
        + note('Reminders by voice wait for Send, as every message does.'), bar=None)

# A teacher's scores
def regrow(ini, ti, name, val, state='', sc=None, last=False, hi=False):
    return srow(ini, ti, name, state, val, sc, last, hi)
def t_subject():
    return phone(head('SS 1 Science', hb('more'), sub='First term 2026/2027 · Mathematics')
        + label('Scores in')
        + row('tick','CA1','4 of 4 · from a sheet, 1 Dec','out of 10')
        + row('doc','CA2','none yet','out of 10')
        + row('doc','CA3','none yet','out of 10')
        + row('doc','Exam','none yet','out of 70',last=True)
        + label('Read CA2 aloud')
        + f'<div style="padding:0 16px;font:14.5px/1.5 Inter;color:{T["muted"]}">Down the register: a name, then a score. “Absent” for one who missed it.</div>'
        + cta('Read the scores')
        + links('Upload a sheet','Download template')
        + label('Students','4')
        + regrow('AY',0,'Amina Yusuf','','CA1 8')
        + regrow('BA',1,'Bola Ade','','CA1 9')
        + regrow('CO',2,'Chidinma Okafor','','CA1 10',last=True), bar=None)
def t_reading():
    sheet = (f'<div style="position:absolute;left:0;right:0;bottom:0;background:{T["sheet"]};border-radius:18px 18px 0 0;box-shadow:0 -4px 18px rgba(0,0,0,.15);padding:14px 16px 26px">'
             f'<div style="display:flex;align-items:center;gap:12px">{wave(30,9,30,26)}<span style="font:500 14px Inter;color:{T["muted"]}">0:14</span></div>'
             f'<div style="font:15px Inter;margin-top:10px">“…Chidinma Okafor <b style="color:{T["green"]}">seven</b>…”</div>'
             f'<div style="display:flex;justify-content:space-between;align-items:center;margin-top:14px"><span style="font:600 15px Inter;color:{T["green"]}">Pause</span>'
             f'<div style="height:46px;padding:0 22px;border-radius:999px;background:{T["btn"]};color:{T["btnText"]};font:600 15.5px Inter;display:flex;align-items:center;gap:8px">{ic("tick",T["btnText"],18,2.4)}Done</div></div></div>')
    return phone(head('CA2 · Mathematics', '', sub='SS 1 Science · out of 10 · listening')
        + label('The register','3 of 4')
        + regrow('AY',0,'Amina Yusuf','8','heard “eight”')
        + regrow('BA',1,'Bola Ade','9','heard “nine”')
        + regrow('CO',2,'Chidinma Okafor','7','heard “seven”',hi=True)
        + regrow('KU',3,'Kelechi Umeh','','next',last=True)
        + note('Saved as you speak: nothing is lost if you stop.'), bar=None, over=sheet)
def t_check():
    return phone(head('CA2 · Mathematics', hb('more'), sub='SS 1 Science · out of 10 · draft, saved 10:41')
        + label('Look at these','2')
        + thing('warn','Bola Ade: 12?','CA2 is out of 10 · heard “twelve”','Change it',T['amber'],'',False,['1.2','10','Type it'])
        + thing('q','“Chinedu”: not in SS 1 Science','heard last · 6 · the one not said is Kelechi Umeh','Who is it?',T['amber'],'',True,['Kelechi Umeh','Not in this class'])
        + label('The register','4')
        + regrow('AY',0,'Amina Yusuf','8')
        + regrow('BA',1,'Bola Ade','12?','heard “twelve”',T['amber'])
        + regrow('CO',2,'Chidinma Okafor','7')
        + regrow('KU',3,'Kelechi Umeh','6?','heard “Chinedu”',T['amber'],last=True)
        + cta('Submit 4 scores')
        + links('Read on from a name','Play it')
        + note('Submit waits until both are settled. Only Submit puts them in, as an uploaded sheet; until then it is your draft.'), bar=None)
def t_after():
    over = lines(30, [('CA2 in: 4 scores, read aloud','Undo')])
    return phone(head('SS 1 Science', hb('more'), sub='First term 2026/2027 · Mathematics')
        + label('Scores in')
        + row('tick','CA1','4 of 4 · from a sheet, 1 Dec','out of 10')
        + row('tick','CA2','4 of 4 · read aloud, today 10:44','out of 10')
        + row('doc','CA3','none yet','out of 10')
        + row('doc','Exam','none yet','out of 70',last=True)
        + label('Uploads')
        + row('mic','CA2, read aloud','Mr Okon · today 10:44 · 0:38 · Play','')
        + row('doc','SS1 Maths.xlsx','Mr Okon · 1 Dec · CA1','',last=True)
        + label('Students','4')
        + regrow('AY',0,'Amina Yusuf','','CA1 8 · CA2 8')
        + regrow('BA',1,'Bola Ade','','CA1 9 · CA2 10')
        + regrow('CO',2,'Chidinma Okafor','','CA1 10 · CA2 7',last=True), bar=None, over=over)

# The head
def h_approve():
    callout_ = (f'<div style="margin:12px 16px 0;padding:12px 14px;border-radius:14px;background:{T["greenSoft"]};display:flex;gap:12px">{ic("mic",T["green"],20,2)}'
                f'<div><div style="font:500 15px Inter">You said “approve JSS 1 results”</div><div style="font:14px Inter;color:{T["muted"]};margin-top:2px">Here is JSS 1A to check. Approve it with the button when you are happy.</div></div></div>')
    return phone(head('JSS 1A', hb('more'), sub='First term 2026/2027 · 32 students · Ready to check')
        + callout_
        + big('61.4 class average','All 9 subjects in · 27 passed every subject')
        + label('What stands out')
        + row('warn','Basic Science','14 of 32 failed · class average 41.0','Most failed',T['amber'])
        + row('q','Kelechi Umeh','Missed the Mathematics exam · marked ABS')
        + row('doc','Head’s comments','1 of 32 written · the others take your templates','Write',T['green'],last=True)
        + cta('Approve JSS 1A')
        + links('Send back','Next class')
        + note('Approving and publishing are never done by voice alone.'), bar=None)
def h_which():
    over = lines(100, [('“approve JSS 1 results”: 2 classes to check first','Check')])
    sheet = ''
    body = (head('Results', hb('more'), back=False, sub='First term 2026/2027 · 3 of 18 published')
        + chips(['All','To check · 2','Collecting','Done'],1)
        + label('Ready to check')
        + row('school','JSS 1A','32 students · all 9 subjects in','Check',T['green'])
        + row('school','JSS 1B','30 students · all 9 subjects in','Check',T['green'],last=True)
        + label('Approved, not published')
        + row('tick','JSS 2A','31 students · approved by you, 4 Dec')
        + row('tick','JSS 2B','29 students · approved by you, 4 Dec',last=True)
        + cta('Publish 2 approved classes'))
    LAST[0]=('school','School'); out = phone(body, bar='School', over=over); LAST[0]=('box','Orders'); return out
def h_names():
    chip=lambda t: f'<span style="padding:6px 12px;border-radius:999px;font:14px Inter;background:{T["soft"]}">{t}</span>'
    wrap=lambda ts: f'<div style="display:flex;flex-wrap:wrap;gap:7px;padding:4px 16px 0">'+''.join(chip(t) for t in ts)+'</div>'
    return phone(head('Names I listen for', hb('more'))
        + label('School words','sent')
        + wrap(['CA1','CA2','CA3','Exam','JSS 1A','JSS 2B','SS 1 Science','school fees','bus fees','+12'])
        + label('Students’ and families’ names')
        + row('lock','Never sent','Matched here, after the words come back: to the class register for scores, to the school’s students for fees')
        + row('user','One I can’t place is asked','“Chinedu”: not in SS 1 Science · Who is it?',last=True)
        + label('Scores')
        + row('hash','Said as you say them','“eight”, “seven and a half”, “ten over ten”, “absent”')
        + row('gauge','Over the column’s top mark is asked','12 for a CA out of 10: 1.2, 10, or type it',last=True), bar=None)

# V5: typing by voice in long boxes (§31)
def field(lbl, body, count='', state='', mic=True, rec=None, err=False, hint=''):
    bd = T['red'] if err else (T['green'] if rec else T['line'])
    m = (f'<span style="position:absolute;right:8px;bottom:8px;width:36px;height:36px;border-radius:50%;background:{T["soft"]};display:flex;align-items:center;justify-content:center">{ic("mic",T["icon"],19,2)}</span>' if mic and not rec else '')
    r = ''
    if rec:
        r = (f'<div style="display:flex;align-items:center;gap:10px;margin-top:10px;padding-top:10px;border-top:1px solid {T["line"]}">'
             f'<span style="width:9px;height:9px;border-radius:50%;background:{T["red"]}"></span>{wave(26,rec,26,20)}'
             f'<span style="font:500 13.5px Inter;color:{T["muted"]}">0:21 / 5:00</span>'
             f'<span style="height:36px;padding:0 14px;border-radius:999px;background:{T["btn"]};color:{T["btnText"]};font:600 14.5px Inter;display:flex;align-items:center;gap:6px">{ic("tick",T["btnText"],16,2.4)}Done</span></div>')
    c = f'<span style="color:{T["red"] if err else T["muted"]}">{count}</span>' if count else ''
    return (f'<div style="padding:14px 16px 0"><div style="display:flex;justify-content:space-between;font:500 13.5px Inter;color:{T["muted"]};padding-bottom:6px"><span>{lbl}</span>{c}</div>'
            f'<div style="position:relative;border:1.5px solid {bd};border-radius:12px;padding:11px 12px {50 if mic and not rec else 11}px;font:15.5px/1.45 Inter;min-height:{90 if mic else 46}px;box-sizing:border-box">{body}{m}{r}</div>'
            + (f'<div style="font:13.5px Inter;color:{T["red"] if err else T["muted"]};padding-top:6px">{hint}</div>' if hint else '') + '</div>')
def caret(): return f'<span style="display:inline-block;width:2px;height:19px;background:{T["green"]};vertical-align:-4px;margin:0 1px"></span>'
def typed(t): return f'<span style="background:{T["greenSoft"]};border-radius:4px">{t}</span>'
def gray(t): return f'<span style="color:{T["muted"]}">{t}</span>'
def form(title, crumb, x, action, second='Save', over=''):
    return phone(f'<div style="padding:44px 8px 0 6px;display:flex;align-items:center;gap:4px">{hb("x")}<div style="flex:1"><div style="font:600 20px Inter">{title}</div><div style="font:13.5px Inter;color:{T["muted"]}">{crumb}</div></div></div>'
        + x + f'<div style="position:absolute;left:0;right:0;bottom:0;padding:12px 16px 26px;border-top:1px solid {T["line"]};background:{T["bg"]};display:flex;gap:12px;align-items:center">'
        f'<span style="flex:1;text-align:center">{textbtn(second)}</span><div style="flex:2;height:48px;border-radius:999px;background:{T["btn"]};color:{T["btnText"]};font:600 15.5px Inter;display:flex;align-items:center;justify-content:center">{action}</div></div>{over}', bar=None)
def days(): return field('Days present (of 62)','58',mic=False)
def c_box():
    return form('Amina Yusuf','JSS 1A · comments, attendance, ratings', days()
        + field('Class teacher’s comment', caret(), '0 / 500')
        + note('Tap the microphone and say it. “Full stop”, “comma” and “new line” are made the marks.'),
        'Save and next: Bola')
def c_listen():
    return form('Amina Yusuf','JSS 1A · comments, attendance, ratings', days()
        + field('Class teacher’s comment', gray('Listening… the words go in when you finish.'), '0 / 500', rec=5)
        + note('Up to five minutes. Nothing is kept but the words.'),
        'Save and next: Bola')
def c_in():
    words = typed('Amina is a careful and hardworking pupil. She takes part in class and helps others.<br>She should read more at home over the holiday.')
    over = lines(92, [('Typed by voice','Take it out')])
    return form('Amina Yusuf','JSS 1A · comments, attendance, ratings', days()
        + field('Class teacher’s comment', words + caret(), '147 / 500')
        + note('The words go where the cursor is. Change them as you would typed ones.'),
        'Save and next: Bola', over=over)
def c_long():
    w = 'Amina is a careful and hardworking pupil who takes part in every lesson, asks good questions and helps the others in her group… '
    return form('Amina Yusuf','JSS 1A · comments, attendance, ratings', days()
        + field('Class teacher’s comment', typed(w) + gray('(538 characters)'), '538 / 500', err=True, hint='38 over: shorten it to save, as you would a typed one.'),
        'Save and next: Bola')
def c_head():
    def hrow(ini, ti, name, avg, text, last=False, on=False):
        return srow(ini, ti, name, text if text else gray('from the template when you approve'), avg, None, last, on)
    return phone(head('Head’s comments', '', sub='JSS 1A · 32 students')
        + hrow('AY',0,'Amina Yusuf','74.2','A good term. Keep it up, Amina.')
        + f'<div style="padding:0 16px">' + field('Bola Ade · 61.4', caret(), '0 / 500').replace('padding:14px 16px 0','padding:8px 0 0') + '</div>'
        + f'<div style="display:flex;justify-content:space-between;padding:12px 16px 4px">{textbtn("Use the template")}{textbtn("Next: Chidinma")}</div>'
        + hrow('CO',2,'Chidinma Okafor','58.0','')
        + hrow('KU',3,'Kelechi Umeh','49.6','',last=True)
        + cta('Save comments'), bar=None)
def l_product():
    return phone(head('New product', '')
        + field('Name', 'Ankara fabric, 6 yards', mic=False)
        + field('Price', '₦18,500', mic=False)
        + field('Description', 'Bright wax print, cotton. Six yards, enough for a wrapper and blouse.' + caret(), '71 / 1,000')
        + label('Long boxes with the microphone')
        + row('doc','Comments and notes','report cards, a student, an order, a customer')
        + row('note','Descriptions','a product, a service, the business')
        + row('send','Reasons and messages','send back, decline, a reminder’s words, a broadcast',last=True)
        + note('Short boxes (a name, an amount, a phone number) keep only the keyboard.'), bar=None)
def l_chat():
    bub = lambda t, me=False: f'<div style="display:flex;justify-content:{"flex-end" if me else "flex-start"};padding:3px 12px"><div style="max-width:75%;padding:8px 11px;border-radius:12px;background:{T["chipOn"] if me else T["soft"]};font:15px Inter">{t}</div></div>'
    comp = (f'<div style="position:absolute;left:0;right:0;bottom:0;padding:8px 8px 26px;display:flex;gap:8px;align-items:center;background:{T["bg"]}">'
            f'<div style="flex:1;min-height:44px;border-radius:22px;background:{T["soft"]};display:flex;align-items:center;padding:0 14px;font:15.5px Inter;color:{T["muted"]}">Message</div>'
            f'<div style="width:46px;height:46px;border-radius:50%;background:{T["btn"]};display:flex;align-items:center;justify-content:center">{ic("mic",T["btnText"],22,2)}</div></div>')
    return phone(head('Mrs Okafor', hb('more')) + bub('Good morning, is the uniform ready?') + bub('Yes ma, you can pick it up today.', True)
        + f'<div style="margin:18px 16px 0">' + callout('mic','Chats keep the voice note','Hold the microphone to send your voice; they see its words under it. Typing by voice is for the long boxes.').replace('margin:12px 16px 0','margin:0') + '</div>', bar=None, over=comp)
def l_off():
    return form('Amina Yusuf','JSS 1A · comments, attendance, ratings', days()
        + field('Class teacher’s comment', caret(), '0 / 500')
        + callout('cloud','No network','Typing by voice needs it. Your keyboard’s own microphone works without it, in English.'),
        'Save and next: Bola')
def l_settings():
    return phone(head('Voice', '')
        + label('Typing by voice')
        + row('mic','In long boxes','On · comments, notes, descriptions, reasons','On',T['green'])
        + row('globe','Language','As the app: English · Pidgin, Yorùbá, Hausa, Igbo in beta')
        + row('lock','Kept','Only the words you keep in the box. The recording is not kept.')
        + row('gauge','Counted','In this month’s voice minutes · 41 of 300 used',last=True)
        + note('Voice off for the business turns this off too.'), bar=None)

# V6: riders by voice (§33)
I['bike']='<circle cx="6" cy="16" r="3.2"/><circle cx="18" cy="16" r="3.2"/><path d="M6 16l4-7h5l3 7M10 9l-1.5-3H6M15 9l1.5-3H19"/>'
I['pin']='<path d="M12 21s-6.5-6-6.5-11a6.5 6.5 0 0 1 13 0c0 5-6.5 11-6.5 11z"/><circle cx="12" cy="10" r="2.3"/>'
I['phone']='<path d="M5 4h4l1.5 4-2.2 1.5a11 11 0 0 0 6.2 6.2L16 13.5l4 1.5v4a2 2 0 0 1-2 2A16 16 0 0 1 3 6a2 2 0 0 1 2-2z"/>'
I['camera']='<path d="M4 8h3l2-2.5h6L17 8h3v11H4z"/><circle cx="12" cy="13" r="3.5"/>'
def steps(done, labels=('Accepted','Picked up','At the door','Delivered')):
    out=''
    for i,l in enumerate(labels):
        on=i<done; cur=i==done
        dot=(f'<span style="width:14px;height:14px;border-radius:50%;background:{T["green"] if on else T["bg"]};border:2px solid {T["green"] if on or cur else T["muted"]};box-sizing:border-box"></span>')
        out+=f'<div style="flex:1;display:flex;flex-direction:column;align-items:center;gap:5px">{dot}<span style="font:{600 if cur else 500} 12.5px Inter;color:{T["text"] if on or cur else T["muted"]}">{l}</span></div>'
    return f'<div style="position:relative;display:flex;padding:14px 8px 4px"><div style="position:absolute;left:12%;right:12%;top:21px;height:2px;background:{T["line"]}"></div>{out}</div>'
def r_list():
    over = lines(100, [('TK-A1B2C3 delivered · Ngozi told','')], cap='')
    LAST[0]=('bike','Deliveries')
    body = (head('Deliveries', hb('more'), back=False, sub='Swift Dispatch · Free · 2 held')
        + chips(['Held · 2','Offered','Done today · 5'],0)
        + label('Held')
        + row('bike','TK-Q7R8 · Mama Put','to Yaba · at the door 11:40 · cash ₦18,500','At the door',T['amber'])
        + row('bike','TK-L4M5 · Ada Stores','to Lekki · picked up 11:52','Picked up',last=True)
        + label('Done today')
        + row('tick','TK-A1B2C3 · Ada Stores','to Ajah · delivered 11:44 · said by voice','₦1,500')
        + row('tick','TK-Z9X8 · Ada Stores','to Lekki · delivered 10:20','₦1,500',last=True)
        + note('Say what happened: “delivered”, “I’m at the door”, “picked up TK-L4M5”, “customer not home”.'))
    out = phone(body, bar='Deliveries', over=over); LAST[0]=('box','Orders'); return out
def r_one():
    return phone(head('TK-Q7R8', hb('more'), sub='Mama Put · fee ₦1,000')
        + steps(2)
        + label('Pick up')
        + row('pin','Mama Put, 12 Herbert Macaulay Way','picked up 11:20')
        + label('Drop')
        + row('user','Ngozi','08031234567 · 4 Akoka Road, Yaba · by the blue gate','Call',T['green'])
        + row('cash','Cash at the door','₦18,500 to collect',last=True)
        + label('Said')
        + row('mic','“I’m at the door”','11:40 · Ngozi told you are there','',last=True)
        + cta('Delivered')
        + links('Customer not home','Can’t deliver'), bar=None)
def r_photo():
    sheet = (f'<div style="position:absolute;left:0;right:0;bottom:0;background:{T["sheet"]};border-radius:18px 18px 0 0;box-shadow:0 -4px 18px rgba(0,0,0,.15);padding:18px 0 26px">'
             f'<div style="padding:0 16px;font:600 18px Inter">Delivered needs a photo</div>'
             f'<div style="padding:6px 16px 0;font:14.5px Inter;color:{T["muted"]}">Mama Put asks for one on every delivery. You said “delivered”: take the photo and it is done.</div>'
             + cta('Take the photo') + links('Not yet') + '</div>')
    return phone(head('TK-Q7R8', hb('more'), sub='Mama Put · fee ₦1,000') + steps(2)
        + label('Drop') + row('user','Ngozi','4 Akoka Road, Yaba','Call',T['green'],last=True), bar=None, over=f'<div style="position:absolute;inset:0;background:{T["scrim"]}"></div>'+sheet)
def r_which():
    over = lines(30, [('“delivered”: two are at the door','Which?')])
    return phone(head('Deliveries', hb('more'), back=False, sub='Swift Dispatch · Free · 2 held')
        + f'<div style="padding:4px 0 0">' + thing('q','Which one did you deliver?','“delivered” · both are at the door','Asked',T['amber'],'',True,['TK-Q7R8 · Yaba','TK-L4M5 · Lekki','Neither']) + '</div>'
        + label('Held')
        + row('bike','TK-Q7R8 · Mama Put','to Yaba · at the door 11:40','At the door',T['amber'])
        + row('bike','TK-L4M5 · Ada Stores','to Lekki · at the door 11:58','At the door',T['amber'],last=True)
        + note('Nothing is done until you tap. Say the reference to skip this: “delivered Q7R8”.'), bar=None)
def r_nothome():
    over = lines(30, [('TK-L4M5: Ngozi told you’re at the door · Ada Stores told','')])
    return phone(head('TK-L4M5', hb('more'), sub='Ada Stores · fee ₦1,500') + steps(2)
        + callout('warn','Customer not home, 12:04','You said it. Ngozi was sent: “Your rider is at your door and could not reach you.” Ada Stores was told.',T['amber'])
        + label('Drop') + row('user','Ngozi','4 Akoka Road, Lekki','Call',T['green'],last=True)
        + cta('Delivered') + links('Can’t deliver'), bar=None, over=over)
def r_cash():
    return phone(head('TK-Q7R8', hb('more'), sub='Mama Put · fee ₦1,000') + steps(2)
        + thing('cash','₦15,000 cash?','you said “delivered, collected fifteen thousand cash” · ₦18,500 is due','Asked',T['amber'],'',True,['₦18,500, all of it','₦15,000, short','Type it'])
        + label('Drop') + row('user','Ngozi','4 Akoka Road, Yaba','Call',T['green'])
        + row('cash','Cash at the door','₦18,500 to collect',last=True)
        + note('Cash said as what is due is recorded at once. A different figure is asked: the business sees what you hold.'), bar=None)
def r_whatsapp():
    bub = lambda t, me=False: f'<div style="display:flex;justify-content:{"flex-end" if me else "flex-start"};padding:3px 12px"><div style="max-width:78%;padding:8px 11px;border-radius:12px;background:{T["chipOn"] if me else T["soft"]};font:15px/1.4 Inter">{t}</div></div>'
    vn = f'<div style="display:flex;align-items:center;gap:8px;width:230px">{ic("play",T["text"],18,0)}{wave(22,4,0,20)}<span style="font:12.5px Inter;color:{T["muted"]}">0:04</span></div>'
    return phone(head('Ada Stores', hb('more'), sub='on WhatsApp · Bayo, a rider without the app')
        + bub('Delivery TK-L4M5 to Lekki · ₦1,500 · Accept or Can’t')
        + bub('Accept', True)
        + bub(vn + f'<div style="font:13.5px Inter;color:{T["muted"]};margin-top:4px">“I don pick am, I dey go Lekki now”</div>', True)
        + bub('Picked up TK-L4M5 · Ngozi told it is on its way.')
        + bub(vn.replace('0:04','0:03') + f'<div style="font:13.5px Inter;color:{T["muted"]};margin-top:4px">“I don deliver am”</div>', True)
        + bub('Delivered TK-L4M5 · Ngozi told. Wrong one? Reply WRONG and Ada Stores is told.'), bar=None)
def r_business():
    return phone(head('Order OR-5K2Q', hb('more'), sub='Delivered · ₦6,500 · paid')
        + steps(4, ('Ordered','Accepted','With rider','Delivered'))
        + row('bike','Bayo · delivered 11:44','said by voice · fee ₦1,500','Confirm',T['green'])
        + player('0:03',0,7,'4px 16px 0')
        + label('The rider said')
        + row('mic','“picked up”','11:20 · by voice')
        + row('mic','“I’m at the door”','11:40 · by voice')
        + row('mic','“delivered”','11:44 · by voice · Ngozi told',last=True)
        + note('A rider’s word goes through at once, as their tap does. Their voice is kept to play here for the keeping time.'), bar=None)
def r_names():
    chip=lambda t: f'<span style="padding:6px 12px;border-radius:999px;font:14px Inter;background:{T["soft"]}">{t}</span>'
    wrap=lambda ts: f'<div style="display:flex;flex-wrap:wrap;gap:7px;padding:4px 16px 0">'+''.join(chip(t) for t in ts)+'</div>'
    return phone(head('Names I listen for', hb('more'))
        + label('For a rider','sent')
        + wrap(['Ada Stores','Mama Put','TK-Q7R8','TK-L4M5','Yaba','Lekki','picked up','at the door','delivered'])
        + label('Customers’ names')
        + row('lock','Never sent','Matched here, after the words come back, to the deliveries you hold')
        + row('hash','References said as you say them','“Q7R8”, “Q-seven-R-eight”, “the Yaba one”',last=True), bar=None)

# V7: customers and parents by voice (§35)
def bubble(t, me=False, w='78%'):
    return f'<div style="display:flex;justify-content:{"flex-end" if me else "flex-start"};padding:3px 12px"><div style="max-width:{w};padding:8px 11px;border-radius:12px;background:{T["chipOn"] if me else T["soft"]};font:15px/1.4 Inter">{t}</div></div>'
def vnote(secs, words, seed=4):
    return (f'<div style="display:flex;align-items:center;gap:8px;width:230px">{ic("play",T["text"],18,0)}{wave(22,seed,0,20)}<span style="font:12.5px Inter;color:{T["muted"]}">{secs}</span></div>'
            f'<div style="font:13.5px Inter;color:{T["muted"]};margin-top:4px">“{words}”</div>')
def byline(t): return f'<div style="font:12.5px Inter;color:{T["muted"]};margin-top:5px">{t}</div>'
def card(title, rows, act):
    r=''.join(f'<div style="display:flex;justify-content:space-between;font:14.5px Inter;padding:3px 0"><span style="color:{T["muted"]}">{a}</span><span>{b}</span></div>' for a,b in rows)
    return (f'<div style="font:600 15.5px Inter">{title}</div><div style="margin-top:6px">{r}</div>'
            f'<div style="margin-top:8px;padding-top:8px;border-top:1px solid {T["line"]};text-align:center">{textbtn(act)}</div>')
def composer():
    return (f'<div style="position:absolute;left:0;right:0;bottom:0;padding:8px 8px 26px;display:flex;gap:8px;align-items:center;background:{T["bg"]}">'
            f'<div style="flex:1;min-height:44px;border-radius:22px;background:{T["soft"]};display:flex;align-items:center;padding:0 14px;font:15.5px Inter;color:{T["muted"]}">Message</div>'
            f'<div style="width:46px;height:46px;border-radius:50%;background:{T["btn"]};display:flex;align-items:center;justify-content:center">{ic("mic",T["btnText"],22,2)}</div></div>')
def c_ready():
    return phone(head('Mama Put', hb('more'), sub='Usually answers in an hour')
        + f'<div style="text-align:center;padding:6px 0;font:12.5px Inter;color:{T["muted"]}">Voice notes you send are kept 30 days so Mama Put can play them back.</div>'
        + bubble(vnote('0:03','Is my order ready?'), True)
        + bubble(card('OR-5K2Q · on its way', [('With','Bayo, picked up 11:20'),('To','Akoka, Yaba'),('Total','₦6,500 · paid')], 'Track it') + byline('Answered at once, from your order'))
        + bubble('Thank you', True, '40%'), bar=None, over=composer())
def c_owe():
    return phone(head('Ada Stores', hb('more'), sub='Usually answers in a day')
        + bubble(vnote('0:02','How much I owe una?',6), True)
        + bubble(card('You owe Ada Stores ₦12,500', [('INV-0042 · 2 Dec','₦8,000'),('INV-0047 · 5 Dec','₦4,500')], 'Pay ₦12,500') + byline('Answered at once, from your invoices'))
        + bubble(vnote('0:05','Abeg I go pay Friday',2), True)
        + bubble('Sent to Ada Stores: they answer this one themselves.' + byline('Not a question about your orders or invoices')), bar=None, over=composer())
def c_staff():
    return phone(head('Ngozi', hb('more'), sub='customer · WhatsApp')
        + bubble(vnote('0:06','Send me two jollof and one chapman to Akoka',9) + byline('Voice note · kept to 6 Jan'))
        + f'<div style="margin:8px 16px 0;padding:12px 14px;border-radius:14px;background:{T["panel"]}">'
          f'<div style="font:500 15px Inter">An order in her words</div><div style="font:14px Inter;color:{T["muted"]};margin-top:2px">2 × Jollof rice · 1 × Chapman · delivery to Akoka · ₦6,500</div>'
          f'<div style="display:flex;gap:22px;margin-top:10px">{textbtn("Make the order")}{textbtn("Change it")}</div></div>'
        + bubble(vnote('0:03','Is my order ready?',4) + byline('Answered at once: on its way with Bayo'))
        + note('Nothing a customer says is recorded at once: their order waits for you, as a typed one does.'), bar=None)
def c_settings():
    return phone(head('Customers’ voice notes', '')
        + label('Kept')
        + row('clock','Kept to play back','30 days, as your own voice notes · in the customer’s thread','30 days')
        + row('send','Customers are told','Once, the first time: “Voice notes you send are kept 30 days so we can play them back.”',last=True)
        + label('Answered at once')
        + row('tick','Their own questions','What they owe, is my order ready, where is my delivery: from their own records','On',T['green'])
        + row('user','Everything else','Comes to you, in words, with Play',last=True)
        + label('Counted')
        + row('gauge','In this month’s voice minutes','Over them, a voice note is kept but not put in words',last=True), bar=None)
# parents
def fam_head(sub):
    return (f'<div style="padding:44px 16px 10px;display:flex;align-items:center;gap:12px"><span style="width:40px;height:40px;border-radius:10px;background:{T["greenSoft"]};display:flex;align-items:center;justify-content:center">{ic("school",T["green"],22,2)}</span>'
            f'<div><div style="font:600 18px Inter">Greenfield College</div><div style="font:13.5px Inter;color:{T["muted"]}">{sub}</div></div></div>')
def askbar(t='Ask by voice'):
    return (f'<div style="margin:12px 16px 0;height:50px;border-radius:999px;border:1.5px solid {T["line"]};display:flex;align-items:center;gap:10px;padding:0 6px 0 16px">'
            f'<span style="flex:1;font:15px Inter;color:{T["muted"]}">{t}</span>'
            f'<span style="width:40px;height:40px;border-radius:50%;background:{T["btn"]};display:flex;align-items:center;justify-content:center">{ic("mic",T["btnText"],20,2)}</span></div>')
def answer(said, big_, sub, act=''):
    return (f'<div style="margin:12px 16px 0;padding:14px;border-radius:14px;background:{T["greenSoft"]}">'
            f'<div style="font:13.5px Inter;color:{T["muted"]}">You asked “{said}”</div>'
            f'<div style="font:600 22px Inter;margin-top:6px">{big_}</div><div style="font:14.5px Inter;color:{T["muted"]};margin-top:4px">{sub}</div>'
            + (f'<div style="margin-top:10px">{textbtn(act)}</div>' if act else '') + '</div>')
def p_owe():
    return phone(fam_head('The Okafor family · Ada, JSS 2A')
        + chips(['Ada','Tolu'],0)
        + askbar()
        + answer('how much I still owe for Ada','₦45,000 still to pay','Ada · first term · due 15 Dec','Pay into Ada’s account')
        + label('First term fees')
        + row('doc','Tuition','₦120,000') + row('doc','Bus','₦30,000') + row('tick','Paid','3 Nov · transfer','−₦105,000',T['green'],last=True), bar=None)
def p_result():
    return phone(fam_head('The Okafor family · Ada, JSS 2A')
        + chips(['Ada','Tolu'],0)
        + askbar()
        + answer('has Ada result come out','Yes: first term is out','Published 5 Dec · 74.2% average · 3rd of 31','See Ada’s report card')
        + note('Only Ada’s and Tolu’s: never another child’s.'), bar=None)
def p_other():
    return phone(fam_head('The Okafor family · Ada, JSS 2A')
        + askbar()
        + f'<div style="margin:12px 16px 0;padding:14px;border-radius:14px;background:{T["panel"]}">'
          f'<div style="font:13.5px Inter;color:{T["muted"]}">You asked “how much does Chinedu Bello owe”</div>'
          f'<div style="font:600 18px Inter;margin-top:6px">I can answer about Ada and Tolu</div>'
          f'<div style="font:14.5px Inter;color:{T["muted"]};margin-top:4px">For anything else, ask the school.</div><div style="margin-top:10px">{textbtn("Message the school")}</div></div>'
        + label('What you can ask')
        + row('cash','What you owe','“how much I still owe for Ada”')
        + row('doc','The result','“has the result come out?”')
        + row('clock','When fees are due','“when do I pay?”',last=True)
        + note('Your voice is put in words and not kept.'), bar=None)
def p_whatsapp():
    return phone(head('Greenfield College', hb('more'), sub='on WhatsApp · school fees')
        + bubble(vnote('0:04','Good morning, how much I still owe for Ada?',5), True)
        + bubble('Ada still owes ₦45,000 for first term, due 15 Dec.<br>Pay into Ada’s account 0123456789 (Wema), or see it all: greenfield.taskiem.ng/s/…' + byline('Answered at once from Ada’s fees'))
        + bubble(vnote('0:06','I go pay half Friday, the rest next week',8), True)
        + bubble('Sent to the bursar: they will answer about a plan.'), bar=None)
def p_bursar():
    return phone(head('Mrs Okafor', hb('more'), sub='parent of Ada and Tolu · WhatsApp')
        + bubble(vnote('0:04','Good morning, how much I still owe for Ada?',5) + byline('Answered at once: ₦45,000, due 15 Dec'))
        + bubble(vnote('0:06','I go pay half Friday, the rest next week',8) + byline('Voice note · kept to 6 Jan'))
        + f'<div style="margin:8px 16px 0;padding:12px 14px;border-radius:14px;background:{T["panel"]}">'
          f'<div style="font:500 15px Inter">A promise to pay, in her words</div><div style="font:14px Inter;color:{T["muted"]};margin-top:2px">₦22,500 on Fri 12 Dec · ₦22,500 the week after</div>'
          f'<div style="display:flex;gap:22px;margin-top:10px">{textbtn("Record the promise")}{textbtn("Reply")}</div></div>', bar=None)

def cap(t, x): return f'<div style="display:flex;flex-direction:column;gap:10px"><div style="font:600 15px Inter;color:{T["text"]}">{t}</div>{x}</div>'
parts = {
 '1': [('1 · Today: the microphone in the bar', today()), ('2 · Listening (2 still being read)', listening()), ('3 · Results arrive as quiet lines', results()), ('4 · First time', firsttime())],
 '2': [('5 · Voice notes: To sort', tosort()), ('6 · Voice notes: All', allv()), ('7 · Waiting to send (no network)', waiting())],
 '3': [('8 · Sorting one not understood', sortone()), ('9 · A held message', held()), ('10 · A sale by voice, with Play', sale()), ('11 · Settings › Voice', settings())],
 '4': [('1 · The moment’s lines, in its words', b_lines()), ('2 · Today: questions, a note back on its day', b_today()), ('3 · Questions', b_questions())],
 '5': [('4 · One question', b_question()), ('5 · Notes', b_notes()), ('6 · One note', b_note())],
 '6': [('7 · Notes on a customer', b_customer()), ('8 · Asking about notes', b_ask()), ('9 · Everything', b_everything()), ('10 · The first time', b_first())],
 '7': [('1 · Several things said at once: a line each', v2_lines()), ('2 · The voice note and the things in it', v2_note()), ('3 · Everything: each thing its own row', v2_everything())],
 '9': [('1 · School: the microphone, a bursar’s lines', s_school()), ('2 · Cash and a reminder in one note', s_cash()), ('3 · “Who still owes in JSS2?”', s_owes()), ('4 · The reminder, held for Send', s_remind())],
 '10': [('5 · A subject: Read the scores', t_subject()), ('6 · Reading down the register', t_reading()), ('7 · Look at these, then Submit', t_check()), ('8 · In, kept as an upload', t_after())],
 '11': [('9 · The head: “approve JSS 1 results”', h_which()), ('10 · Opens the class to check', h_approve()), ('11 · Names: students never sent', h_names())],
 '12': [('1 · A report card comment: the microphone in the box', c_box()), ('2 · Listening in the box', c_listen()), ('3 · The words go in at the cursor', c_in()), ('4 · Over the limit', c_long())],
 '13': [('5 · Head’s comments down the class', c_head()), ('6 · Every long box', l_product()), ('7 · Chats keep the voice note', l_chat()), ('8 · No network', l_off()), ('9 · Settings › Voice', l_settings())],
 '14': [('1 · A rider’s Deliveries: the microphone', r_list()), ('2 · One delivery, what was said', r_one()), ('3 · “delivered” when a photo is needed', r_photo()), ('4 · “delivered”: which one?', r_which())],
 '15': [('5 · “customer not home”', r_nothome()), ('6 · Cash said that is not what is due', r_cash()), ('7 · On WhatsApp, without the app', r_whatsapp()), ('8 · The business’s order', r_business()), ('9 · Names for a rider', r_names())],
 '16': [('1 · “Is my order ready?”, answered at once', c_ready()), ('2 · “How much I owe?”, and one for the business', c_owe()), ('3 · The business: an order in her words', c_staff()), ('4 · Settings › Customers’ voice notes', c_settings())],
 '17': [('5 · The family page: ask by voice', p_owe()), ('6 · “Has the result come out?”', p_result()), ('7 · Never another child’s', p_other()), ('8 · A parent on WhatsApp', p_whatsapp()), ('9 · The bursar: a promise in her words', p_bursar())],
 '8': [('4 · A question: the answer in the line', v2_answer_line()), ('5 · The answer, its own page', v2_answer()), ('6 · Asked what you can’t see', v2_not_yours()), ('7 · Names I listen for', v2_names()), ('8 · Settings › Voice', v2_settings())],
}
css = f'<style>@font-face {{ font-family: Inter; src: url(file://{FONTS}/Inter-latin.ttf); }} @font-face {{ font-family: Inter; src: url(file://{FONTS}/Inter-latin-ext.ttf); unicode-range: U+0100-024F, U+20A6; }} body {{ margin:0; padding:24px; display:flex; gap:28px; background:{"#050606" if D else "#eceff1"}; align-items:flex-start; width:max-content }}</style>'
open(OUT,'w').write(f'<html><head><meta charset="utf-8">{css}</head><body>'+''.join(cap(t,x) for t,x in parts[PART])+'</body></html>')
