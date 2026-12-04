import { describe, it } from 'node:test'
import assert from 'node:assert/strict'
import { ENVIRONMENTS } from '../src/composables/useEnvironment.ts'

describe('SettingsPanel Logic', () => {
  describe('Environment Options', () => {
    it('should have Production and Development environment options available', () => {
      assert.equal(ENVIRONMENTS.length, 2)
      const envIds = ENVIRONMENTS.map((env) => env.id)
      assert.ok(envIds.includes('production'))
      assert.ok(envIds.includes('development'))
    })

    it('should have correct names for environment options', () => {
      const production = ENVIRONMENTS.find((env) => env.id === 'production')
      const development = ENVIRONMENTS.find((env) => env.id === 'development')
      assert.equal(production?.name, 'Production')
      assert.equal(development?.name, 'Development')
    })

    it('should have correct URLs for environment options', () => {
      const production = ENVIRONMENTS.find((env) => env.id === 'production')
      const development = ENVIRONMENTS.find((env) => env.id === 'development')
      assert.equal(production?.url, 'https://ggvault.giraffa-skilift.ts.net')
      assert.equal(development?.url, 'http://aidas-macbook-pro.giraffa-skilift.ts.net:3003')
    })
  })
})
