/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
import { backendAmountToWalletDisplay } from '@/lib/currency'
import { formatNumber } from '@/lib/format'

import type { CashbackThreshold, PaymentMethod, WaffoPayMethod } from '../types'
import { formatCurrency, getPaymentCurrencyLabel } from './format'
import {
  getDirectUSDTNetwork,
  getPaymentMethodDisplayQuote,
  normalizeCashbackTiers,
} from './payment'

export type RechargeValidationTarget = 'amount' | 'payment-method'

export function parseTopupAmount(value: string): number | null {
  const normalized = value.trim().replace(',', '.')
  if (!normalized || normalized.endsWith('.')) {
    return null
  }

  const amount = Number(normalized)
  return Number.isFinite(amount) && amount >= 0 ? amount : null
}

export function formatWalletInputAmount(amount: number): string {
  if (!Number.isFinite(amount) || amount <= 0) return ''
  return backendAmountToWalletDisplay(amount)
    .toFixed(8)
    .replace(/\.0+$/, '')
    .replace(/(\.[0-9]*?)0+$/, '$1')
}

export function sanitizeTopupAmount(value: string): string {
  let sanitized = ''
  let hasDecimalSeparator = false

  for (const character of value) {
    if (character >= '0' && character <= '9') {
      sanitized += character
      continue
    }
    if ((character === '.' || character === ',') && !hasDecimalSeparator) {
      sanitized += '.'
      hasDecimalSeparator = true
    }
  }

  return sanitized
}

export function getRenderableCashbackTiers(
  cashback: CashbackThreshold[] | null | undefined
): CashbackThreshold[] {
  return normalizeCashbackTiers(cashback)
}

export function hasPositiveCashbackTier(
  tiers: CashbackThreshold[] | null | undefined
): boolean {
  return normalizeCashbackTiers(tiers).some((tier) => tier.cashback_percent > 0)
}

export function getRechargeStep(
  amount: number,
  minimum: number,
  hasPaymentMethod: boolean
): 1 | 2 | 3 {
  if (amount <= 0 || amount < minimum) return 1
  return hasPaymentMethod ? 3 : 2
}

export function getPaymentMethodDisplayLabel(method: PaymentMethod): string {
  const methodName = method.name || 'Crypto'
  if (method.type === 'crypto_direct') {
    const network = method.crypto_network
    return network
      ? `${methodName} · ${network === 'SOLANA' ? 'Solana' : network}`
      : methodName
  }
  const network = getDirectUSDTNetwork(method.type)
  if (network) {
    return `${methodName} · ${network === 'SOLANA' ? 'Solana' : network}`
  }
  return methodName
}

/**
 * Provider minimums are expressed in each gateway's settlement currency.
 * They must be validated by the server quote, not compared with the wallet's
 * USD input in the browser.
 */
export function canSelectPaymentMethod(topupAmount: number): boolean {
  return Number.isFinite(topupAmount) && topupAmount > 0
}

export function getRechargeValidationTarget(
  topupAmount: number,
  minimum: number,
  hasPaymentMethod: boolean
): RechargeValidationTarget | null {
  if (
    !Number.isFinite(topupAmount) ||
    topupAmount <= 0 ||
    topupAmount < minimum
  ) {
    return 'amount'
  }
  return hasPaymentMethod ? null : 'payment-method'
}

export function getTopupAmountErrorMessage(
  topupAmount: number,
  minimum: number,
  currencyLabel: string,
  t: (key: string, options?: Record<string, unknown>) => string
): string | null {
  if (
    Number.isFinite(topupAmount) &&
    topupAmount > 0 &&
    Number.isFinite(minimum) &&
    minimum > 0 &&
    topupAmount < minimum
  ) {
    return t('Minimum topup amount: {{amount}}', {
      amount: `${minimum < 1 ? formatWalletInputAmount(minimum) : formatCurrency(minimum)} ${currencyLabel}`,
    })
  }
  return null
}

export function isTopupAmountValidationActive(
  topupAmount: number,
  globalMinimum: number,
  validationTarget: RechargeValidationTarget | null | undefined
): boolean {
  const amountBelowGlobalMinimum =
    Number.isFinite(topupAmount) &&
    topupAmount > 0 &&
    Number.isFinite(globalMinimum) &&
    globalMinimum > 0 &&
    topupAmount < globalMinimum
  return (
    amountBelowGlobalMinimum ||
    (validationTarget === 'amount' && topupAmount <= 0)
  )
}

type PaymentQuoteDisplay = {
  charged_amount: number
  charged_amount_usd: number
  currency: string
  rate_to_usd: number
  rounding_decimals: number
}

export function getPaymentQuoteDisplay(
  method: PaymentMethod,
  topupAmount: number,
  cashback: CashbackThreshold[] = []
): PaymentQuoteDisplay | null {
  const quote = getPaymentMethodDisplayQuote(topupAmount, method, cashback)
  if (!quote) return null
  return {
    charged_amount: quote.chargedAmount,
    charged_amount_usd: quote.chargedAmountUSD,
    currency: quote.currency,
    rate_to_usd: Number(method.rate_to_usd),
    rounding_decimals: Number(method.rounding_decimals),
  }
}

export function shouldShowPaymentMethodQuote(
  unavailable: boolean,
  quote: PaymentQuoteDisplay | null
): quote is PaymentQuoteDisplay {
  return !unavailable && quote !== null
}

export function hasPaymentMethodDisplayConfig(method: PaymentMethod): boolean {
  return getPaymentMethodDisplayQuote(1, method) !== null
}

export function getWaffoPaymentMethod(method: WaffoPayMethod): PaymentMethod {
  return {
    name: method.name,
    type: 'waffo',
    icon: method.icon,
    currency: method.currency,
    rate_to_usd: method.rate_to_usd,
    base_amount_multiplier: method.base_amount_multiplier,
    topup_ratio: method.topup_ratio,
    rounding_decimals: method.rounding_decimals,
    currency_symbol: method.currency_symbol,
  }
}

export function getCashbackDisplayAmount(
  topupAmount: number,
  selectedPaymentMethod: PaymentMethod | undefined,
  cashback: CashbackThreshold[]
): number {
  return (
    getPaymentMethodDisplayQuote(
      topupAmount,
      selectedPaymentMethod ?? { name: '', type: '' },
      cashback
    )?.baseAmountUSD ?? topupAmount
  )
}

export function formatPaymentQuoteAmount(
  quote: PaymentQuoteDisplay,
  currencySymbol?: string
): string {
  const amount = `${getPaymentCurrencyLabel(
    quote.currency,
    currencySymbol
  )}${formatCurrency(quote.charged_amount, quote.rounding_decimals)}`
  return quote.currency === 'USD' ? amount : `~ ${amount}`
}

export function isLegacyCustomMethod(
  method:
    | Pick<PaymentMethod, 'type' | 'name'>
    | Pick<WaffoPayMethod, 'name' | 'payMethodType' | 'payMethodName'>
): boolean {
  const values = [
    method.name,
    'type' in method ? method.type : method.payMethodType,
    'payMethodName' in method ? method.payMethodName : undefined,
  ]
  return values.some((value) => value?.trim().toLowerCase() === 'custom1')
}

export function getAvailableWaffoMethods(
  methods: WaffoPayMethod[] | undefined
): Array<{ method: WaffoPayMethod; index: number }> {
  return (methods ?? [])
    .map((method, index) => ({ method, index }))
    .filter(({ method }) => !isLegacyCustomMethod(method))
}

export function getMethodCommissionLabel(
  topupRatio: number | undefined,
  t: (key: string, options?: Record<string, unknown>) => string
): string {
  const ratio = Number(topupRatio ?? 1)
  if (!Number.isFinite(ratio) || ratio <= 1) {
    return t('Commission 0%')
  }

  return t('Commission {{percent}}%', {
    percent: formatNumber((ratio - 1) * 100),
  })
}

export function getCashbackTierPosition(
  minAmount: number,
  tierCount: number,
  firstTier: number,
  tierRange: number
): number {
  if (tierCount === 1) return 50
  return Math.min(100, Math.max(0, ((minAmount - firstTier) / tierRange) * 100))
}

export function getCashbackTierRangeLabel(
  tier: CashbackThreshold,
  nextTier: CashbackThreshold | undefined,
  currencyLabel: string,
  t: (key: string, options?: Record<string, unknown>) => string
): string {
  const start = `${currencyLabel}${formatNumber(tier.min_amount)}`
  if (!nextTier) return t('From {{amount}}', { amount: start })
  return `${start}–${currencyLabel}${formatNumber(nextTier.min_amount)}`
}

/**
 * Cashback thresholds are configured against the base amount used by the
 * payment gateway. A method multiplier changes how much of the entered
 * amount reaches that base, so expose thresholds in the same units as the
 * amount field (for example, a $10 base threshold is shown as $5 when the
 * selected method has a multiplier of 2).
 */
export function getCashbackTierDisplayThresholds(
  tiers: CashbackThreshold[],
  baseAmountMultiplier: number | undefined
): CashbackThreshold[] {
  const multiplier = Number(baseAmountMultiplier)
  const safeMultiplier =
    Number.isFinite(multiplier) && multiplier > 0 ? multiplier : 1

  return normalizeCashbackTiers(tiers).map((tier) => ({
    ...tier,
    min_amount: tier.min_amount / safeMultiplier,
  }))
}

export function getCashbackTierTranslate(
  index: number,
  tierCount: number
): string {
  if (tierCount === 1 || (index > 0 && index < tierCount - 1)) return '-50%'
  return index === 0 ? '0%' : '-100%'
}
