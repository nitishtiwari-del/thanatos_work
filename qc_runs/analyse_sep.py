import json,os,re
CORPUS="/home/ec2-user/nitish_trj/qcinprogress"; RUNS="/home/ec2-user/nitish_trj/qc_runs"
def meta(uuid):
    txt=open(os.path.join(CORPUS,uuid,"tests","judge.toml"),encoding="utf-8",errors="replace").read()
    out={}
    for b in re.split(r'^\[\[criterion\]\]\s*$',txt,flags=re.M)[1:]:
        g=lambda k:(re.search(r'\b%s\s*=\s*"([^"]*)"'%k,b) or [None,None])[1]
        out[g("id") or g("name")]={"dim":g("dimension"),"ev":g("evidence")}
    return out
def load(uuid,arm):
    p=os.path.join(RUNS,uuid,"judge-probe-%s.json"%arm)
    return {c["id"]:c for c in json.load(open(p))["criteria"]} if os.path.exists(p) else None
print(f"{'uuid':9} {'NP':>3} {'goldYES':>7} {'nopYES':>6} {'sep':>5}   nop-yes non-process ids")
rows=[]
for uuid in sorted(os.listdir(CORPUS)):
    m=meta(uuid); g=load(uuid,"gold"); n=load(uuid,"nop")
    if not g or not n: continue
    np_ids=[k for k,v in m.items() if not(v["dim"]=="process" or v["ev"]=="trajectory")]
    gy=[k for k in np_ids if g.get(k,{}).get("verdict")=="yes"]
    ny=[k for k in np_ids if n.get(k,{}).get("verdict")=="yes"]
    rows.append((uuid,len(np_ids),len(gy),len(ny),ny,m))
    print(f"{uuid[:8]:9} {len(np_ids):>3} {len(gy):>7} {len(ny):>6} {len(gy)-len(ny):>5}   {','.join(sorted(ny))}")
tn=sum(r[3] for r in rows); tg=sum(r[2] for r in rows); tnp=sum(r[1] for r in rows)
print(f"\nTOTAL non-process={tnp} goldYES={tg} nopYES={tn}")
print("\n--- nop-yes rationales (reward floor for a do-nothing submission) ---")
for uuid,npn,gy,nyc,ny,m in rows:
    if not ny: continue
    n=load(uuid,"nop")
    print("="*70); print(uuid[:8], f"nop judge fraction={nyc}/{npn} -> judge reward {0.2*nyc/npn:.4f}")
    for k in sorted(ny):
        print(f"  {k} [{m[k]['dim']}]: {n[k]['evidence'][:200]}")
