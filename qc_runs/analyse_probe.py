import json,os,re,sys
CORPUS="/home/ec2-user/nitish_trj/qcinprogress"
def crit_meta(uuid):
    p=os.path.join(CORPUS,uuid,"tests","judge.toml")
    txt=open(p,encoding="utf-8",errors="replace").read()
    blocks=re.split(r'^\[\[criterion\]\]\s*$',txt,flags=re.M)[1:]
    out={}
    order=[]
    for b in blocks:
        def g(k):
            m=re.search(r'\b%s\s*=\s*"([^"]*)"'%k,b)
            return m.group(1) if m else None
        cid=g("id") or g("name")
        out[cid]={"dimension":g("dimension"),"evidence":g("evidence"),"target":g("evaluation_target")}
        order.append(cid)
    return out,order
rows=[]
for uuid in sorted(os.listdir(CORPUS)):
    d=os.path.join("/home/ec2-user/nitish_trj/qc_runs",uuid)
    gp=os.path.join(d,"judge-probe-gold.json")
    if not os.path.exists(gp): continue
    meta,order=crit_meta(uuid)
    g=json.load(open(gp))
    procset={k for k,v in meta.items() if v["dimension"]=="process" or v["evidence"]=="trajectory" or v["target"]=="trajectory"}
    unknown=[]; npno=[]; npundec=[]; unstated=[]
    for c in g["criteria"]:
        cid=c["id"]
        m=meta.get(cid)
        if m is None:
            # try loose match
            cand=[k for k in meta if k and k.lower().replace("-","_")==cid.lower().replace("-","_")]
            if cand: cid=cand[0]; m=meta[cid]
        if m is None: unknown.append(c["id"]); continue
        isproc = cid in procset
        if not c["stated"]: unstated.append(cid)
        if isproc: continue
        if c["verdict"]=="no": npno.append((cid,m["dimension"],c["decidable"],c["evidence"][:160]))
        if not c["decidable"]: npundec.append((cid,m["dimension"],c["evidence"][:160]))
    rows.append((uuid[:8],len(g["criteria"]),len(procset),len(npno),len(npundec),unstated,unknown,npno,npundec))
print("uuid     n  proc  NP-no  NP-undec  unstated  unknown-ids")
tot=0
for r in rows:
    print(f"{r[0]}  {r[1]:>2}  {r[2]:>3}   {r[3]:>3}     {r[4]:>3}      {r[5]}  {r[6]}")
    tot+=r[3]
print("TOTAL non-process gold 'no' =",tot)
print()
for r in rows:
    if r[3] or r[4]:
        print("="*70); print(r[0])
        for cid,dim,dec,ev in r[7]:
            print(f"  NO  {cid} [{dim}] decidable={dec}: {ev}")
        for cid,dim,ev in r[8]:
            print(f"  UND {cid} [{dim}]: {ev}")
