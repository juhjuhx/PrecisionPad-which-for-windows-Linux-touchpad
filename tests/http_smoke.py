import os, subprocess, sys, tempfile, json, re
from pathlib import Path
from urllib.request import Request, urlopen, ProxyHandler, build_opener
from urllib.error import HTTPError
exe=Path(sys.argv[1]).resolve()
http=build_opener(ProxyHandler({}))
with tempfile.TemporaryDirectory() as tmp:
    env=dict(os.environ,XDG_CONFIG_HOME=tmp,XDG_SESSION_TYPE='x11')
    p=subprocess.Popen([str(exe),'--demo','--no-open'],stdout=subprocess.PIPE,stderr=subprocess.PIPE,text=True,env=env)
    try:
        url=p.stdout.readline().strip(); assert re.fullmatch(r'http://127\.0\.0\.1:\d+/',url),url
        html=http.open(url,timeout=4).read().decode(); token=re.search(r'name="precisionpad-token" content="([a-f0-9]+)"',html).group(1)
        assert len(token)==64 and 'PrecisionPad' in html
        def api(action,body=None,expected=200,auth=True):
            q={'action':action};q.update(body or {})
            r=Request(url+'api',data=json.dumps(q).encode(),headers={'Content-Type':'application/json','X-PrecisionPad':token if auth else ''})
            try:
                with http.open(r,timeout=6) as x: code=x.status; data=json.load(x)
            except HTTPError as x: code=x.code; data=json.load(x)
            assert code==expected,(action,code,data);return data
        assert api('status',auth=False,expected=403)
        status=api('status');assert status['demo'] and status['platform']=='linux' and len(status['devices'])==1 and status['profileOrigin']=='DEFAULTS'
        profile=status['profile'];profile['speed']=73
        api('save',{'profile':profile});s=api('status');assert s['profile']['speed']==73 and s['profileOrigin']=='SAVED'
        api('preview',{'profile':profile,'device':status['devices'][0]},expected=400)
        api('apply',{'profile':profile,'device':status['devices'][0]},expected=400)
        invalid=dict(profile,speed=999);api('save',{'profile':invalid},expected=400);assert api('status')['profile']['speed']==73
        for f in ('style.css','app.js'):
            with http.open(url+f,timeout=4) as x: assert x.status==200 and len(x.read())>100
        api('quit');assert p.wait(timeout=10)==0
        print('PASS actual Linux binary: loopback HTTP, auth rejection, demo device, profile save/readback, invalid profile rejection, system modification blocked, bundled assets, graceful quit')
    finally:
        if p.poll() is None:p.terminate();p.wait(timeout=5)
