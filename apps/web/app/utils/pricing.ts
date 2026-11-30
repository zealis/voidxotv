export type AccessMode = 'free' | 'cash' | 'coins'

export interface NormalizedPricing {
  access_mode: AccessMode
  amount: number
}

export function normalizePricing(mode: AccessMode, raw: string): NormalizedPricing {
  const value = raw.trim()
  if (mode === 'free') return { access_mode: 'free', amount: 0 }
  if (mode === 'coins') {
    if (!/^\d+$/.test(value)) throw new Error('请输入正整数站内币')
    const amount = Number(value)
    if (!Number.isSafeInteger(amount) || amount <= 0) throw new Error('站内币价格无效')
    return { access_mode: 'coins', amount }
  }
  if (!/^\d+(?:\.\d{1,2})?$/.test(value)) throw new Error('现金币价格最多保留两位小数')
  const [yuan, fraction = ''] = value.split('.')
  const amount = Number(yuan) * 100 + Number(fraction.padEnd(2, '0'))
  if (!Number.isSafeInteger(amount) || amount <= 0) throw new Error('现金币价格无效')
  return { access_mode: 'cash', amount }
}

export function formatPrice(currency: string, amount: number): string {
  if (currency === 'cash') return `¥${(amount / 100).toFixed(2)}`
  if (currency === 'coins') return `${amount} 站内币`
  return '免费'
}

export function priceInput(currency: string, amount: number): string {
  if (currency === 'cash') return (amount / 100).toFixed(2)
  if (currency === 'coins') return String(amount)
  return ''
}
