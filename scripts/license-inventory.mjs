// Offline, build-specific dependency inventory. This is evidence, not legal clearance.
import { readFileSync, readdirSync, lstatSync, realpathSync, existsSync, writeFileSync } from 'node:fs'
import { join, resolve, relative, dirname, isAbsolute, sep } from 'node:path'
import { spawnSync } from 'node:child_process'
import { createHash } from 'node:crypto'

const args=process.argv.slice(2)
const outputIndex=args.indexOf('--output')
let output
if(outputIndex!==-1){
  output=args[outputIndex+1]
  if(!output||output.startsWith('--'))throw Error('Missing output path')
  args.splice(outputIndex,2)
}
const frontendOnly=args[0]==='--frontend-only'
if(frontendOnly) args.shift()
if(args.length!==1) throw Error('Usage: node license-inventory.mjs [--frontend-only] [--output file] <prepared-source>')
const source=resolve(args[0]), web=join(source,'web')
const digest=bytes=>createHash('sha256').update(bytes).digest('hex')
const cmp=(a,b)=>a<b?-1:a>b?1:0
const isInside=(root,p)=>{const rel=relative(root,p);return rel===''||(!isAbsolute(rel)&&rel!=='..'&&!rel.startsWith('..'+sep))}
const noticeName=/^(?:licen[cs]e|copying|notice|copyright|patents)(?:[._ -][a-z0-9._ -]+)?$/i
const entries=[], texts=new Map(), supplementalVendor=new Set()
function readNoticeFiles(root,dir,found){
  if(!isInside(root,dir)||!existsSync(dir))return
  const physical=realpathSync(dir)
  if(!isInside(realpathSync(root),physical))throw Error('Notice directory escapes dependency root')
  for(const name of readdirSync(dir).sort(cmp)){
    if(!noticeName.test(name))continue
    const path=join(dir,name),info=lstatSync(path)
    if(!info.isFile()||info.isSymbolicLink()||info.size===0||info.size>1024*1024)continue
    const data=readFileSync(path)
    if(data.includes(0))continue
    let decoded
    try { decoded=new TextDecoder('utf-8',{fatal:true,ignoreBOM:true}).decode(data) }
    catch { continue }
    const hash=digest(data)
    texts.set(hash,decoded)
    found.add(relative(root,path).split(sep).join('/')+' sha256:'+hash)
  }
}
function go(...args){
  const res=spawnSync('go',args,{cwd:source,encoding:'utf8',maxBuffer:32*1024*1024,env:{...process.env,GOPROXY:'off'}})
  if(res.error||res.status!==0)throw Error('Go dependency enumeration failed')
  return res.stdout.trim()
}
if(!frontendOnly){
  const goRoot=go('env','GOROOT')
  const goVersion=go('env','GOVERSION')
  const target=go('env','GOOS')+'/'+go('env','GOARCH')
  const vendor=join(source,'vendor')
  if(!existsSync(join(vendor,'modules.txt')))throw Error('Prepared source has no vendor/modules.txt')
  const groups=new Map()
  const template='{{if .Module}}{{if not .Module.Main}}{{.Module.Path}}|{{.Module.Version}}|{{.Dir}}{{end}}{{else}}{{if .Standard}}stdlib||{{.Dir}}{{end}}{{end}}'
  for(const line of go('list','-mod=vendor','-deps','-tags','embed_frontend','-f',template,'.').split(/\r?\n/)){
    if(!line)continue
    const [name,version,dir]=line.split('|')
    if(!name||!dir)throw Error('Malformed Go dependency row')
    const root=name==='stdlib'?goRoot:resolve(vendor,name)
    if(name!=='stdlib'&&(!isInside(vendor,root)||!isInside(root,dir)||!isInside(realpathSync(vendor),realpathSync(root))))throw Error('Unexpected Go module path')
    const key=name+'@'+(version||goVersion)
    if(!groups.has(key))groups.set(key,{root,files:new Set(),scope:name==='stdlib'?'Go toolchain '+target:'Go runtime '+target})
    const item=groups.get(key)
    // Go module root and ancestors of every imported package, including Go's own vendored packages.
    if(!isInside(root,dir))throw Error('Unexpected Go package directory')
    for(let p=dir;;p=dirname(p)){
      readNoticeFiles(root,p,item.files)
      if(p===root)break
    }
  }
  for(const [name,item] of groups)entries.push({name,scope:item.scope,license:'see notice text; SPDX not inferred',files:item.files})
  // Preserve all previously shipped tracked vendor notices, even when the
  // module is not linked on Windows. The source is the clean pinned archive.
  // Never follow directory links or collect arbitrary source files.
  function collectVendor(dir){
    readNoticeFiles(vendor,dir,supplementalVendor)
    for(const entry of readdirSync(dir,{withFileTypes:true})){
      if(entry.isDirectory()&&!entry.isSymbolicLink())collectVendor(join(dir,entry.name))
    }
  }
  collectVendor(vendor)
}
const lock=JSON.parse(readFileSync(join(web,'package-lock.json'),'utf8'))
if(lock.lockfileVersion!==3||!lock.packages)throw Error('Expected npm lockfile v3')
const nm=join(web,'node_modules')
const nmPhysical=realpathSync(nm)
for(const [key,record] of Object.entries(lock.packages).sort(([a],[b])=>cmp(a,b))){
  if(!key)continue
  if(!key.startsWith('node_modules/')||key.split('/').includes('..')||key.includes('\\')||record.link)throw Error('Unsupported npm lock path')
  const path=resolve(web,key)
  if(!isInside(nm,path))throw Error('npm path escapes node_modules')
  const fallback=key.slice(key.lastIndexOf('node_modules/')+'node_modules/'.length)
  const id=fallback+'@'+(record.version||'unknown')
  const scope=record.dev?'npm build/dev candidate':'npm production candidate'
  if(!existsSync(join(path,'package.json'))){
    entries.push({name:id,scope,license:record.license||'unknown',files:new Set(),status:record.optional?'not-installed (optional)':'missing package; review required'})
    continue
  }
  if(!isInside(nmPhysical,realpathSync(path)))throw Error('npm package escapes dependency root')
  const metadataPath=join(path,'package.json')
  const metadataInfo=lstatSync(metadataPath)
  if(!metadataInfo.isFile()||metadataInfo.isSymbolicLink()||metadataInfo.size>1024*1024)throw Error('Unsafe npm metadata')
  const metadata=JSON.parse(readFileSync(metadataPath,'utf8'))
  if(metadata.version!==record.version)throw Error('npm version mismatch: '+id)
  const license=typeof metadata.license==='string'?metadata.license:metadata.license?.type||record.license||'unknown'
  const files=new Set()
  readNoticeFiles(path,path,files)
  entries.push({name:(metadata.name||fallback)+'@'+metadata.version,scope,license,files})
}
entries.sort((a,b)=>cmp(a.scope+'|'+a.name,b.scope+'|'+b.name))
const clean=value=>String(value).replace(/[\x00-\x1f\x7f]/g,' ')
const unresolved=entries.filter(e=>!e.status&&(!e.files.size||e.license==='unknown')||e.status?.startsWith('missing')).length
const lines=['VALENTINA third-party inventory — build evidence, not legal clearance',
  'Go: imported packages for embed_frontend on this target. npm: all lockfile entries, including build tools; not a precise bundle attribution.',
  'Only recognized notice filenames are collected. Missing text and unknown metadata require review; embedded assets and license obligations need separate review.',
  'ENTRIES='+entries.length+' REVIEW_REQUIRED='+unresolved+' UNIQUE_NOTICE_TEXTS='+texts.size,
  '', 'DEPENDENCY INDEX']
for(const e of entries){
  lines.push(clean(e.name)+' | '+clean(e.scope)+' | '+clean(e.license)+' | '+(e.status||(!e.files.size?'no notice file; review required':'notice files '+e.files.size)))
  for(const f of [...e.files].sort(cmp))lines.push('  '+clean(f))
}
if(supplementalVendor.size){
  lines.push('', 'SUPPLEMENTAL PINNED VENDOR NOTICE INDEX (includes unlinked modules)')
  for(const f of [...supplementalVendor].sort(cmp))lines.push('  vendor/'+clean(f))
}
lines.push('', 'NOTICE TEXTS (deduplicated by SHA256)')
for(const [hash,text] of [...texts].sort(([a],[b])=>cmp(a,b)))lines.push('===== sha256:'+hash+' =====',text,'')
const report=lines.join('\n')+'\n'
if(output){
  writeFileSync(resolve(output),report,'utf8')
  console.log('LICENSE_INVENTORY=PASS ENTRIES='+entries.length+' REVIEW_REQUIRED='+unresolved+' UNIQUE_NOTICE_TEXTS='+texts.size)
}else process.stdout.write(report)
