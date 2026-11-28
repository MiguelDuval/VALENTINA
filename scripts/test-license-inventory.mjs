import { test } from 'node:test'
import assert from 'node:assert/strict'
import { mkdtempSync, mkdirSync, writeFileSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { spawnSync } from 'node:child_process'
import { fileURLToPath } from 'node:url'

const tool = fileURLToPath(new URL('./license-inventory.mjs', import.meta.url))
test('inventories installed lock entries, records absent optional dependencies and never copies arbitrary files', () => {
  const root = mkdtempSync(join(tmpdir(), 'valentina-license-test-'))
  try {
    const web = join(root, 'web')
    const pkg = join(web, 'node_modules', 'demo')
    mkdirSync(pkg, { recursive: true })
    writeFileSync(join(web, 'package-lock.json'), JSON.stringify({ lockfileVersion:3, packages:{
      '': { name:'fixture' },
      'node_modules/demo': { version:'1.0.0', license:'MIT' },
      'node_modules/optional': { version:'2.0.0', optional:true, license:'BSD-3-Clause' }
    }}))
    writeFileSync(join(pkg, 'package.json'), JSON.stringify({name:'demo',version:'1.0.0',license:'MIT'}))
    writeFileSync(join(pkg, 'LICENSE'), 'Synthetic MIT notice')
    writeFileSync(join(pkg, 'private.txt'), 'MUST_NOT_COPY')
    const result = spawnSync(process.execPath,[tool,'--frontend-only',root],{encoding:'utf8'})
    assert.equal(result.status,0,result.stderr)
    assert.match(result.stdout,/demo@1\.0\.0/)
    assert.match(result.stdout,/Synthetic MIT notice/)
    assert.match(result.stdout,/optional@2\.0\.0.*not-installed/)
    assert.doesNotMatch(result.stdout,/MUST_NOT_COPY/)
    assert.doesNotMatch(result.stdout,/complete legal compliance/i)
    writeFileSync(join(pkg,'package.json'),JSON.stringify({name:'demo',version:'9.0.0',license:'MIT'}))
    const mismatch=spawnSync(process.execPath,[tool,'--frontend-only',root],{encoding:'utf8'})
    assert.notEqual(mismatch.status,0)
    assert.match(mismatch.stderr,/version mismatch/i)
  } finally { rmSync(root,{recursive:true,force:true}) }
})
