import json,os,subprocess
W=os.environ['W']
def con(id,name,c,a,**k): return {"id":id,"type":"connector","name":name,"connector":c,"action":a,"input":k.pop('input',{}),**k}
def save(id,name,t,**k): return con(id,name,"xenibase@1","insert_rows",input={"table":t,"row":{}},connection="data_tables",**k)
def find(id,name,t,**k): return con(id,name,"xenibase@1","read_rows",input={"table":t},connection="data_tables",**k)
def tell(id,name,**k): return con(id,name,"notify@1","tell",input={"message":"Hello"},**k)
def wa(id,name,**k): return con(id,name,"whatsapp@1","send_text",input={},**k)
def ap(id,name,role="owner"): return {"id":id,"type":"approval","name":name,"config":{"role":role,"count":1,"timeout":"72h","subject":{}}}
def iff(id,name,yes,no=None,**k):
    c={"paths":[{"name":"yes","when":"=true","steps":yes}]}
    if no: c["default"]={"steps":no}
    return {"id":id,"type":"branch","name":name,"config":c,**k}
def wait(id,name,d,**k): return {"id":id,"type":"wait","name":name,"config":{"duration":d},**k}
ai=lambda id,name,**k:{"id":id,"type":"ai","name":name,"config":{},**k}
F={
"restock":("Restock",{"type":"manual"},[find("look","Look at the stock","stock"),iff("low","Is it running low?",[ap("ask","Ask the owner"),wa("send","Send the order to the supplier",needs=["ask"])],needs=["look"]),tell("tell","Tell the store keeper",needs=["low"])]),
"damage":("Damage",{"type":"manual"},[save("save","Save it in Damages","damages"),iff("big","Is it over ₦20,000?",[ap("ask","Ask the manager","manager")],[tell("tell","Tell the owner")],needs=["save"])]),
"visit":("Visit",{"type":"manual"},[save("save","Save the visit","visits"),wait("wait","Wait 2 days","48h",needs=["save"]),wa("thank","Thank the customer",needs=["wait"])]),
"pay":("Payment received",{"type":"capability_event","config":{"events":["payment.received"]}},[find("find","Find whose it is","customers"),wa("receipt","Send the receipt",needs=["find"]),tell("tell","Tell the shop",needs=["receipt"])]),
"order":("New order",{"type":"storefront","config":{"action":"order"}},[iff("in","Is it in stock?",[wa("yes","Tell them it is coming")],[ap("ask","Ask the manager","manager")]),tell("rider","Tell the rider",needs=["in"])]),
"form":("Job request",{"type":"form","config":{"title":"Job request"}},[save("save","Save it in Jobs","jobs"),wa("reply","Reply with a price",needs=["save"])]),
"monday":("Monday report",{"type":"schedule","config":{"cron":"0 9 * * 1","timezone":"Africa/Lagos"}},[find("week","Read last week's sales","sales"),tell("tell","Send the owner the summary",needs=["week"])]),
}
ids={}
for k,(n,t,s) in F.items():
    d={"schema":"wd/v1","id":"wf_"+k,"version":1,"name":n,"trigger":t,"steps":s}
    if t["type"]=="form": d["inputs"]={"schema":{"type":"object","properties":{"name":{"type":"string","title":"Name"}}}}
    open(W+'/m.json','w').write(json.dumps({"name":n,"definition":d}))
    r=json.loads(subprocess.run(['bash',W+'/api.sh','POST','/v1/workflows','@'+W+'/m.json'],capture_output=True,text=True).stdout)
    ids[k]=r.get('id'); print(k,r.get('id'),r.get('error'),[p.get('plain') for p in r.get('problems') or []][:3])
json.dump(ids,open(W+'/many.json','w'))
