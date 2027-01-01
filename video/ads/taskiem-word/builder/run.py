import json,os,subprocess,time
W=os.environ['W']; log={}
def api(jar,m,p,b=None):
    if b is not None: open(W+'/m.json','w').write(json.dumps(b))
    r=subprocess.run(['bash',W+'/api.sh',m,p]+(['@'+W+'/m.json'] if b is not None else []),capture_output=True,text=True,env={**os.environ,'C':jar}).stdout
    return json.loads(r) if r.strip() else None
K,D=W+'/c',W+'/c2'
api(D,'POST','/v1/auth/login',{"email":"tunde@demo.test","password":"correct horse battery"})
log['tools']=api(D,'GET','/v1/tools')
for n,i in (('small',{"what":"Diesel","amount":4500}),('big',{"what":"Generator repair","amount":85000})):
    s=api(D,'POST','/v1/tools/my-expense/start',{"input":i}); k=api(D,'POST','/v1/tools/my-expense/confirm',{"confirm":s['confirm'],"input":i}); time.sleep(5)
    a=api(D,'GET',f"/v1/runs/{k['run_id']}/answer"); log[n]={"start":s,"confirm":k,"answer":a}
al=[a for a in api(K,'GET','/v1/chat-alerts')['alerts'] if a.get('id')==log['big']['confirm']['run_id']]; log['alert']=al
log['approve']=api(K,'POST',f"/v1/approvals/{log['big']['confirm']['run_id']}/ask",{"decision":"approved"}); time.sleep(6)
log['big']['after']=api(D,'GET',f"/v1/runs/{log['big']['confirm']['run_id']}/answer")
log['tell']=api(K,'GET','/v1/runs/'+log['small']['confirm']['run_id'])
json.dump(log,open(W+'/word-answers.json','w'),ensure_ascii=False,indent=1); print(json.dumps({k:v for k,v in log.items() if k!='tell'},ensure_ascii=False)[:4500]); print(json.dumps(log['tell'])[:1500])
