import { describe, expect, it } from 'vitest'
import { formatPrice, normalizePricing, priceInput } from '../app/utils/pricing'

describe('pricing', () => {
  it('normalizes free pricing', () => {
    expect(normalizePricing('free', 'anything')).toEqual({ access_mode: 'free', amount: 0 })
  })

  it('converts cash yuan to integer cents', () => {
    expect(normalizePricing('cash', '12.34')).toEqual({ access_mode: 'cash', amount: 1234 })
    expect(normalizePricing('cash', '0.01')).toEqual({ access_mode: 'cash', amount: 1 })
  })

  it('rejects invalid cash amounts', () => {
    for (const value of ['0', '0.001', '-1', 'abc', '90071992547409.92']) {
      expect(() => normalizePricing('cash', value)).toThrow()
    }
  })

  it('accepts only positive integer coins', () => {
    expect(normalizePricing('coins', '25')).toEqual({ access_mode: 'coins', amount: 25 })
    for (const value of ['0', '-1', '1.5', 'abc']) {
      expect(() => normalizePricing('coins', value)).toThrow()
    }
  })

  it('formats prices and restores editor input', () => {
    expect(formatPrice('cash', 1234)).toBe('¥12.34')
    expect(formatPrice('coins', 25)).toBe('25 站内币')
    expect(priceInput('cash', 1234)).toBe('12.34')
    expect(priceInput('coins', 25)).toBe('25')
  })
})
