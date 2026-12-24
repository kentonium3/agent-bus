import os, re, shutil, subprocess, sys
src='/home/kgale/src/agent-bus-w6/.worktrees/harness-logical-time-01MAKR1A-lane-e'
base='/tmp/claude-1000/s/684577636742/scratchpad/wp05-1224'
mut=base+'/mut'
env=dict(os.environ,GOTOOLCHAIN='local',GOMAXPROCS='6',PATH='/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:'+os.environ['PATH'])
cw='internal/contracttest/clockwire/'
def rd(p): return open(mut+'/'+p).read()
def wr(p,s): open(mut+'/'+p,'w').write(s)
def sub(p,a,b):
    s=rd(p); assert a in s,(p,a); wr(p,s.replace(a,b,1))
def untag(p): sub(p,'//go:build contractclock\n\n','')
def text(t): return lambda: wr('cmd/agent-bus/leak.go','package main\n\nimport "os"\n\nfunc init() {\n\tif os.Getenv("EXAMPLE_LEAK") != "" {\n\t\t_, _ = os.Stderr.WriteString("%s")\n\t}\n}\n'%t)
def main(body,imports='"os"\n\n\t"github.com/kentonium3/agent-bus/internal/contracttest/clockwire"'):
    wr('cmd/agent-bus/leak.go','package main\n\nimport (\n\t%s\n)\n\nfunc init() {\n\tif os.Getenv("EXAMPLE_LEAK") != "" {\n\t\t%s\n\t}\n}\n'%(imports,body))
def hookfile(): untag('internal/storage/defersync_contractclock.go')
def hooklinked():
    hookfile(); sub('internal/api/run.go','\tserver.Handler = cfg.withCatchUp','\t_ = store.DeferSync(func() error { return nil })\n\tserver.Handler = cfg.withCatchUp')
def hosted():
    sub('internal/storage/defersync_contractclock.go','//go:build contractclock\n','//go:build contractclock || hostedintegration\n')
def wrapper():
    p='internal/api/catchup_contractclock.go'
    untag(p); sub(p,'store *storage.Store','_ *storage.Store'); sub(p,'store.DeferSync','func(run func() error) error { return run() }'); os.remove(mut+'/internal/api/catchup_shipped.go')
def wraps():
    sub('internal/api/catchup_shipped.go','{ return next }','{ return http.MaxBytesHandler(next, 1<<30) }')
def procclock():
    untag(cw+'catchup_contractclock.go'); wr(cw+'catchup_contractclock.go',rd(cw+'catchup_contractclock.go')+'\nfunc LeakClock(w Wire) { _ = newProcessClock(w).Now() }\n')
    main('clockwire.LeakClock("x")'); wr(cw+'leak_tagged.go','//go:build contractclock\n\npackage clockwire\n')
def handler():
    untag(cw+'catchup_contractclock.go'); wr(cw+'catchup_contractclock.go',rd(cw+'catchup_contractclock.go')+'\nfunc LeakRoute() { newCatchUpRoute(newProcessClock("x"), nil, nil).ServeHTTP(nil, nil) }\n')
    main('clockwire.LeakRoute()')
def candidate():
    wr(cw+'leak_shipped.go','//go:build !contractclock\n\npackage clockwire\n\n//go:noinline\nfunc Candidate() { println("example") }\n'); main('_, _ = os.Stderr.WriteString(fmt.Sprintf("%p", clockwire.Candidate))','"fmt"\n\t"os"\n\n\t"github.com/kentonium3/agent-bus/internal/contracttest/clockwire"')
def package(): main('_, _ = clockwire.Wire("x").Read("y")')
def everything():
    for p in ['internal/api/catchup_contractclock.go','internal/storage/defersync_contractclock.go',cw+'candidate.go',cw+'catchup_contractclock.go','cmd/agent-bus/clock_contract.go']: untag(p)
    os.remove(mut+'/internal/api/catchup_shipped.go')
def answers():
    sub('internal/api/catchup_shipped.go','{ return next }','{\n\treturn http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {\n\t\tif strings.HasSuffix(r.URL.Path, "catch"+"-up") {\n\t\t\treturn\n\t\t}\n\t\tnext.ServeHTTP(w, r)\n\t})\n}')
    sub('internal/api/catchup_shipped.go','"net/http"\n','"net/http"\n\t"strings"\n')
def writes():
    wr('cmd/agent-bus/leak.go','package main\n\nimport (\n\t"os"\n\t"path/filepath"\n)\n\nfunc init() {\n\tif dir := os.Getenv("AGENT_BUS_" + "CONTRACT_CLOCK"); dir != "" {\n\t\t_ = os.WriteFile(filepath.Join(dir, "leaked-marker"), nil, 0600)\n\t}\n}\n')
def newname():
    wr('cmd/agent-bus/leak.go','package main\n\nimport "os"\n\n//go:noinline\nfunc replayCatchUp() { println("example") }\n\nfunc init() {\n\tif os.Getenv("EXAMPLE_LEAK") != "" {\n\t\treplayCatchUp()\n\t}\n}\n')
def newuse(): wr('internal/api/leak.go','package api\n\nvar _ = catchUpConfig{}\n')
def caller(): wr('internal/install/leak.go','package install\n\n// DeferSync.\n')
leaks=[('route path',text('/_contract/catch-up')),('ready marker',text('agent-bus-contract-catchup-ready')),('token file',text('agent-bus-contract-catchup-token')),
 ('token header',text('X-Agent-Bus-Contract-Catch-Up-Token')),('hook refusal text',text('the store already runs with a delayed flush')),
 ('hook file untagged',hookfile),('hook linked and called',hooklinked),('hook file in hostedintegration',hosted),('wrapper in every build',wrapper),('empty counterpart wraps',wraps),
 ('process clock',procclock),('route handler',handler),('candidate wiring',candidate),('clockwire imported',package),('all tags removed',everything),
 ('release answers the route',answers),('release writes a marker',writes),('new catch-up name',newname),('new untagged use of catchUpConfig',newuse),('new caller of the hook',caller)]
only=sys.argv[1:]
for name,apply in leaks:
    if only and name not in only: continue
    shutil.rmtree(mut,ignore_errors=True); shutil.copytree(src,mut,ignore=shutil.ignore_patterns('.git','kitty-specs'))
    apply()
    def run(*a): return subprocess.run(['nice','-n','19',*a],cwd=mut,env=env,capture_output=True,text=True)
    comp=[]
    for t in ['','hostedintegration','contractclock']:
        r=run('go','build','-tags='+t,'./...');
        if r.returncode: comp.append(t+': '+r.stderr)
    r=run('go','test','-count=1','-v','-run','CatchUp|DeferSync','./internal/buildgate','./internal/storage')
    out=r.stdout+r.stderr
    open(base+'/leaks/'+re.sub(r'\W+','-',name)+'.log','w').write(out)
    failed=re.findall(r'--- FAIL: (\S+)',out)
    leaf=[f for f in failed if not any(o!=f and o.startswith(f+'/') for o in failed)]
    print('##',name,'| compiles:','yes' if not comp else 'NO '+str(comp)[:600],'| exit',r.returncode)
    for f in leaf: print('   ',f.replace('TestCatchUpIsolation/',''))
    if r.returncode and not failed: print(out[-1500:])
