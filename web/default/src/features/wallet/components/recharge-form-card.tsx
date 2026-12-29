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
import { ChevronDown, ChevronUp, ExternalLink, Loader2 } from 'lucide-react'
import { Fragment, useState, useEffect, useMemo, useRef } from 'react'
import { useTranslation } from 'react-i18next'

import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Skeleton } from '@/components/ui/skeleton'
import {
  backendAmountToWalletDisplay,
  getCurrencyDisplay,
  getCurrencyLabel,
} from '@/lib/currency'
import { cn } from '@/lib/utils'

import {
  getPaymentIcon,
  getMinTopupAmount,
  getPaymentMethodMinimumAmount,
  isPaymentMethodAmountEligible,
  getEffectiveCashbackTiers,
  getCashbackTierSummary,
} from '../lib'
import type { CashbackTierSummary } from '../lib/payment'
import {
  canSelectPaymentMethod,
  formatPaymentQuoteAmount,
  formatWalletInputAmount,
  getAvailableWaffoMethods,
  getCashbackDisplayAmount,
  getCashbackTierDisplayThresholds,
  getCashbackTierRangeLabel,
  getMethodCommissionLabel,
  getPaymentMethodDisplayLabel,
  getPaymentQuoteDisplay,
  getRechargeStep,
  getRenderableCashbackTiers,
  getTopupAmountErrorMessage,
  getWaffoPaymentMethod,
  hasPaymentMethodDisplayConfig,
  hasPositiveCashbackTier,
  isLegacyCustomMethod,
  isTopupAmountValidationActive,
  parseTopupAmount,
  sanitizeTopupAmount,
  shouldShowPaymentMethodQuote,
  type RechargeValidationTarget,
} from '../lib/recharge-form'
import { getBackendTopupAmount } from '../lib/topup-input'
import type {
  CashbackThreshold,
  PaymentMethod,
  TopupInfo,
  WaffoPayMethod,
  UserWalletData,
  AffiliateStatus,
} from '../types'
import { AffiliateRewardsCard } from './affiliate-rewards-card'

interface RechargeFormCardProps {
  topupInfo: TopupInfo | null
  topupAmount: number
  onTopupAmountChange: (amount: number) => void
  onPaymentMethodSelect: (method: PaymentMethod) => void
  selectedPaymentMethod?: PaymentMethod
  selectedWaffoMethodIndex?: number
  redemptionCode: string
  onRedemptionCodeChange: (code: string) => void
  onRedeem: () => void
  redeeming: boolean
  topupLink?: string
  loading?: boolean
  enableWaffoTopup?: boolean
  waffoPayMethods?: WaffoPayMethod[]
  waffoMinTopup?: number
  onWaffoMethodSelect?: (method: WaffoPayMethod, index: number) => void
  enableWaffoPancakeTopup?: boolean
  affiliateUser: UserWalletData | null
  affiliateLink: string
  onTransferAffiliate: () => void
  affiliateLoading?: boolean
  affiliateStatus?: AffiliateStatus | null
  affiliateComplianceConfirmed?: boolean
  validationTarget?: RechargeValidationTarget | null
  onValidationRequest?: () => void
}

function isSafeManualTransferURL(value: string | undefined): value is string {
  try {
    const url = new URL(value?.trim() ?? '')
    return (
      url.protocol === 'https:' &&
      !url.username &&
      !url.password &&
      !url.port &&
      url.pathname !== '/' &&
      [
        't.me',
        'telegram.me',
        'wa.me',
        'api.whatsapp.com',
        'm.me',
        'discord.com',
        'discord.gg',
        'vk.me',
      ].includes(url.hostname.toLowerCase())
    )
  } catch {
    return false
  }
}

export function RechargeFormCard({
  topupInfo,
  topupAmount,
  onTopupAmountChange,
  onPaymentMethodSelect,
  selectedPaymentMethod,
  selectedWaffoMethodIndex,
  redemptionCode,
  onRedemptionCodeChange,
  onRedeem,
  redeeming,
  topupLink,
  loading,
  enableWaffoTopup,
  waffoPayMethods,
  onWaffoMethodSelect,
  enableWaffoPancakeTopup,
  affiliateUser,
  affiliateLink,
  onTransferAffiliate,
  affiliateLoading,
  affiliateStatus,
  affiliateComplianceConfirmed = true,
  validationTarget,
  onValidationRequest,
}: RechargeFormCardProps) {
  const { t } = useTranslation()
  const amountInputRef = useRef<HTMLInputElement>(null)
  const lastInputBackendAmountRef = useRef<number | null>(null)
  const [localAmount, setLocalAmount] = useState(() =>
    formatWalletInputAmount(topupAmount)
  )
  const [cryptoExpanded, setCryptoExpanded] = useState(false)
  const standardPaymentMethods = useMemo(
    () =>
      topupInfo?.pay_methods?.filter(
        (method) => !isLegacyCustomMethod(method)
      ) ?? [],
    [topupInfo?.pay_methods]
  )
  const isCryptoExpanded =
    cryptoExpanded && selectedPaymentMethod?.type === 'crypto_direct'

  useEffect(() => {
    if (lastInputBackendAmountRef.current === topupAmount) {
      lastInputBackendAmountRef.current = null
      return
    }
    setLocalAmount(formatWalletInputAmount(topupAmount))
  }, [topupAmount])

  useEffect(() => {
    if (validationTarget === 'amount') {
      amountInputRef.current?.focus()
    }
  }, [validationTarget])

  useEffect(() => {
    if (selectedPaymentMethod?.type !== 'crypto_direct') {
      setCryptoExpanded(false)
    }
  }, [selectedPaymentMethod?.type])

  const handleAmountChange = (value: string) => {
    const sanitizedAmount = sanitizeTopupAmount(value)
    setLocalAmount(sanitizedAmount)
    const backendAmount = getBackendTopupAmount(
      parseTopupAmount(sanitizedAmount)
    )
    lastInputBackendAmountRef.current = backendAmount
    onTopupAmountChange(backendAmount)
  }

  const hasConfigurableTopup =
    topupInfo?.enable_online_topup ||
    topupInfo?.enable_stripe_topup ||
    topupInfo?.enable_yookassa_topup ||
    topupInfo?.enable_nowpayments_topup ||
    enableWaffoTopup ||
    enableWaffoPancakeTopup ||
    standardPaymentMethods.some((method) =>
      [
        'crypto_direct',
        'usdt_trc20_direct',
        'usdt_ton_direct',
        'usdt_solana_direct',
        'manual_transfer',
      ].includes(method.type)
    )
  const hasAnyTopup = hasConfigurableTopup
  const hasStandardPaymentMethods = standardPaymentMethods.length > 0
  const availableWaffoMethods = getAvailableWaffoMethods(waffoPayMethods)
  const hasWaffoPaymentMethods = availableWaffoMethods.length > 0
  const minTopup = getMinTopupAmount(topupInfo, selectedPaymentMethod)
  const globalMinTopup = getMinTopupAmount(topupInfo)
  const amountValidationActive = isTopupAmountValidationActive(
    topupAmount,
    globalMinTopup,
    validationTarget
  )
  const redemptionEnabled = topupInfo?.enable_redemption !== false
  const cashbackTiers = getRenderableCashbackTiers(topupInfo?.cashback)
  const effectiveCashbackTiers = getEffectiveCashbackTiers(
    cashbackTiers,
    topupInfo?.is_referral_cashback
  )
  const hasCashback = hasPositiveCashbackTier(effectiveCashbackTiers)
  const cashbackSummary = getCashbackTierSummary(
    getCashbackDisplayAmount(
      topupAmount,
      selectedPaymentMethod,
      effectiveCashbackTiers
    ),
    effectiveCashbackTiers
  )
  const currencyLabel = getCurrencyLabel()
  const currencyDisplay = getCurrencyDisplay()
  const currencySymbol =
    currencyDisplay.meta.kind === 'tokens' ? '' : currencyDisplay.meta.symbol
  const currentStep = getRechargeStep(
    topupAmount,
    minTopup,
    Boolean(selectedPaymentMethod)
  )

  if (loading) {
    return (
      <Card data-card-hover='false' className='overflow-hidden py-0'>
        <CardContent className='space-y-5 p-3 sm:space-y-6 sm:p-5'>
          <div className='space-y-4 sm:space-y-6'>
            <div className='space-y-3'>
              <Skeleton className='h-5 w-48' />
              <Skeleton className='h-[42px] w-full' />
            </div>
            <div className='space-y-3'>
              <Skeleton className='h-3 w-32' />
              <div className='space-y-2'>
                {['one', 'two', 'three'].map((key) => (
                  <Skeleton key={key} className='h-14 w-full rounded-lg' />
                ))}
              </div>
            </div>
          </div>
          <div className='space-y-3 border-t pt-8'>
            <Skeleton className='h-3 w-24' />
            <div className='flex gap-2'>
              <Skeleton className='h-10 flex-1' />
              <Skeleton className='h-10 w-20' />
            </div>
          </div>
        </CardContent>
      </Card>
    )
  }

  return (
    <Card data-card-hover='false' className='overflow-hidden py-0'>
      <CardContent className='space-y-4 p-3 sm:space-y-6 sm:p-5'>
        <div className='space-y-3'>
          <div className='text-muted-foreground flex items-center gap-2 overflow-x-auto text-xs font-medium whitespace-nowrap'>
            <StepIndicator
              number={1}
              label={t('Amount')}
              active={currentStep === 1}
              complete={currentStep > 1}
            />
            <span aria-hidden='true'>→</span>
            <StepIndicator
              number={2}
              label={t('Payment Method')}
              active={currentStep === 2}
              complete={currentStep > 2}
            />
            <span aria-hidden='true'>→</span>
            <StepIndicator
              number={3}
              label={t('Payment step')}
              active={currentStep === 3}
              complete={currentStep === 3}
            />
          </div>
          <div className='flex items-center justify-between gap-3'>
            <h3 className='text-base leading-6 font-semibold'>
              {t('Top-up amount')}
            </h3>
          </div>
        </div>

        {/* Online Topup Section */}
        {hasAnyTopup ? (
          <div className='space-y-4 sm:space-y-6'>
            {hasConfigurableTopup && (
              <>
                <div className='space-y-2.5 sm:space-y-3'>
                  <div className='grid gap-2 sm:grid-cols-[minmax(0,5fr)_minmax(0,1fr)]'>
                    <Input
                      ref={amountInputRef}
                      id='topup-amount'
                      type='text'
                      inputMode='decimal'
                      value={localAmount}
                      onChange={(e) => handleAmountChange(e.target.value)}
                      min={minTopup}
                      step='any'
                      aria-describedby={
                        amountValidationActive
                          ? 'topup-amount-error'
                          : undefined
                      }
                      aria-invalid={amountValidationActive}
                      placeholder={t('Wallet minimum: {{amount}}', {
                        amount: formatWalletInputAmount(minTopup),
                      })}
                      className={cn(
                        'h-11 text-base font-semibold sm:text-lg',
                        amountValidationActive &&
                          'border-destructive focus-visible:ring-destructive/30'
                      )}
                    />
                    <div
                      aria-label={t('Currency')}
                      className='border-input bg-background text-foreground flex h-11 items-center justify-between rounded-md border px-3 text-sm'
                    >
                      <span className='text-muted-foreground text-xs'>
                        {t('Currency')}
                      </span>
                      <span className='flex items-center gap-1 font-medium'>
                        {currencyLabel}
                        <ChevronDown
                          aria-hidden='true'
                          className='text-muted-foreground size-3.5'
                        />
                      </span>
                    </div>
                  </div>
                  {amountValidationActive && (
                    <p
                      id='topup-amount-error'
                      role='status'
                      aria-live='polite'
                      className='text-destructive text-xs'
                    >
                      {getTopupAmountErrorMessage(
                        topupAmount,
                        globalMinTopup,
                        currencyLabel,
                        t
                      ) ?? t('Enter an amount')}
                    </p>
                  )}
                </div>

                {hasCashback && (
                  <CashbackTierPanel
                    amount={topupAmount}
                    currencyLabel={currencySymbol}
                    summary={cashbackSummary}
                    tiers={effectiveCashbackTiers}
                    regularTiers={cashbackTiers}
                    isReferralCashback={topupInfo?.is_referral_cashback}
                    baseAmountMultiplier={
                      selectedPaymentMethod?.base_amount_multiplier
                    }
                  />
                )}

                <div
                  aria-describedby={
                    validationTarget === 'payment-method'
                      ? 'payment-method-error'
                      : undefined
                  }
                  aria-invalid={validationTarget === 'payment-method'}
                  className='space-y-2.5 rounded-lg sm:space-y-3'
                  role='group'
                >
                  <div className='flex flex-wrap items-center justify-between gap-2'>
                    <Label className='text-base leading-6 font-semibold'>
                      {t('Payment method')}
                    </Label>
                  </div>
                  {validationTarget === 'payment-method' && (
                    <p
                      id='payment-method-error'
                      role='status'
                      aria-live='polite'
                      className='text-destructive text-xs'
                    >
                      {t('Choose a payment method')}
                    </p>
                  )}
                  {hasStandardPaymentMethods && (
                    <div className='space-y-2'>
                      {standardPaymentMethods.map((method) => {
                        // method.min_topup is denominated in the provider's
                        // settlement currency (for example RUB), while
                        // topupAmount is the wallet amount in USD. Do not
                        // compare them locally; the server quote enforces
                        // the exact provider minimum.
                        const hasDisplayConfig =
                          hasPaymentMethodDisplayConfig(method)
                        const methodMinimum =
                          getPaymentMethodMinimumAmount(method)
                        const unavailable =
                          !hasDisplayConfig ||
                          !isPaymentMethodAmountEligible(topupAmount, method)
                        const quote = getPaymentQuoteDisplay(
                          method,
                          topupAmount,
                          cashbackTiers
                        )
                        let indicator
                        if (method.type === 'manual_transfer') {
                          indicator = (
                            <ExternalLink className='size-4 shrink-0' />
                          )
                        } else if (method.type === 'crypto_direct') {
                          const Chevron = isCryptoExpanded
                            ? ChevronUp
                            : ChevronDown
                          indicator = <Chevron className='size-4 shrink-0' />
                        } else {
                          indicator = (
                            <span
                              className={cn(
                                'size-4 shrink-0 rounded-full border',
                                selectedPaymentMethod?.type === method.type &&
                                  'border-primary border-[5px]'
                              )}
                            />
                          )
                        }
                        return (
                          <Fragment key={method.type}>
                            <Button
                              variant='outline'
                              onClick={() => {
                                if (unavailable) {
                                  if (!hasDisplayConfig) return
                                  if (topupAmount < globalMinTopup) {
                                    onValidationRequest?.()
                                  }
                                  return
                                }
                                if (method.type === 'manual_transfer') {
                                  if (
                                    isSafeManualTransferURL(method.contact_url)
                                  ) {
                                    window.open(
                                      method.contact_url,
                                      '_blank',
                                      'noopener,noreferrer'
                                    )
                                  }
                                  return
                                }
                                if (method.type === 'crypto_direct') {
                                  const selected =
                                    selectedPaymentMethod?.type ===
                                    'crypto_direct'
                                  if (!selected) onPaymentMethodSelect(method)
                                  setCryptoExpanded(
                                    !selected || !isCryptoExpanded
                                  )
                                  return
                                }
                                onPaymentMethodSelect(method)
                              }}
                              aria-disabled={unavailable}
                              aria-expanded={
                                method.type === 'crypto_direct'
                                  ? isCryptoExpanded
                                  : undefined
                              }
                              aria-controls={
                                method.type === 'crypto_direct'
                                  ? `crypto-networks-${method.type}`
                                  : undefined
                              }
                              className={cn(
                                'border-input h-auto min-h-[68px] w-full min-w-0 justify-start gap-2.5 rounded-lg px-3 py-2 text-left wrap-anywhere whitespace-normal',
                                unavailable && 'cursor-not-allowed opacity-50',
                                validationTarget === 'payment-method' &&
                                  'border-destructive ring-1 ring-destructive/50'
                              )}
                            >
                              {indicator}
                              {method.type !== 'manual_transfer' &&
                                getPaymentIcon(
                                  method.type,
                                  'h-4 w-4',
                                  method.icon,
                                  method.name
                                )}
                              <span className='flex min-w-0 flex-1 flex-wrap items-center gap-x-3 gap-y-1'>
                                <span className='min-w-0 grow basis-48'>
                                  <span className='block font-medium'>
                                    {getPaymentMethodDisplayLabel(method)}
                                  </span>
                                  {method.description?.trim() && (
                                    <span className='text-muted-foreground block text-xs leading-4'>
                                      {method.description}
                                    </span>
                                  )}
                                </span>
                                <span className='ml-auto flex min-w-0 flex-col items-end text-right'>
                                  {shouldShowPaymentMethodQuote(
                                    unavailable,
                                    quote
                                  ) && (
                                    <span className='text-foreground text-base font-semibold tracking-tight tabular-nums sm:text-lg'>
                                      {formatPaymentQuoteAmount(quote)}
                                    </span>
                                  )}
                                  <span className='text-muted-foreground text-xs leading-4'>
                                    {hasDisplayConfig
                                      ? getMethodCommissionLabel(
                                          method.topup_ratio,
                                          t
                                        )
                                      : t('Payment method is unavailable')}
                                  </span>
                                  {methodMinimum !== null &&
                                    topupAmount < methodMinimum && (
                                      <span className='text-muted-foreground text-xs leading-4'>
                                        {t('Wallet minimum: {{amount}}', {
                                          amount:
                                            formatWalletInputAmount(
                                              methodMinimum
                                            ),
                                        })}
                                      </span>
                                    )}
                                </span>
                              </span>
                            </Button>
                            {method.type === 'crypto_direct' &&
                              selectedPaymentMethod?.type === 'crypto_direct' &&
                              isCryptoExpanded && (
                                <div
                                  id={`crypto-networks-${method.type}`}
                                  role='radiogroup'
                                  className='ml-8 grid gap-2'
                                >
                                  {(method.crypto_networks ?? []).map(
                                    (network) => (
                                      <Button
                                        key={network}
                                        type='button'
                                        variant={
                                          selectedPaymentMethod.crypto_network ===
                                          network
                                            ? 'default'
                                            : 'secondary'
                                        }
                                        role='radio'
                                        aria-checked={
                                          selectedPaymentMethod.crypto_network ===
                                          network
                                        }
                                        className='justify-start'
                                        onClick={() =>
                                          onPaymentMethodSelect({
                                            ...method,
                                            crypto_network: network,
                                          })
                                        }
                                      >
                                        <span
                                          className={cn(
                                            'size-4 rounded-full border',
                                            selectedPaymentMethod.crypto_network ===
                                              network &&
                                              'border-primary-foreground border-[5px]'
                                          )}
                                        />
                                        {network === 'SOLANA'
                                          ? 'Solana'
                                          : network}
                                      </Button>
                                    )
                                  )}
                                </div>
                              )}
                          </Fragment>
                        )
                      })}
                    </div>
                  )}
                  {!hasStandardPaymentMethods && !hasWaffoPaymentMethods && (
                    <Alert>
                      <AlertDescription>
                        {t(
                          'No payment methods available. Please contact administrator.'
                        )}
                      </AlertDescription>
                    </Alert>
                  )}
                </div>

                {enableWaffoTopup &&
                  hasWaffoPaymentMethods &&
                  onWaffoMethodSelect && (
                    <div className='space-y-2.5 sm:space-y-3'>
                      <Label className='text-muted-foreground text-xs font-medium tracking-wider uppercase'>
                        {t('Waffo Payment')}
                      </Label>
                      <div className='space-y-1.5'>
                        {availableWaffoMethods.map(({ method, index }) => {
                          // Waffo's minimum is in its configured settlement
                          // currency. Let the server quote validate it
                          // instead of comparing it to the USD wallet input.
                          const paymentMethod = getWaffoPaymentMethod(method)
                          const hasDisplayConfig =
                            hasPaymentMethodDisplayConfig(paymentMethod)
                          const unavailable =
                            !canSelectPaymentMethod(topupAmount) ||
                            !hasDisplayConfig
                          const quote = getPaymentQuoteDisplay(
                            paymentMethod,
                            topupAmount,
                            cashbackTiers
                          )
                          const methodKey = `${method.name}-${method.payMethodType || method.payMethodName || 'default'}`
                          let methodIcon = getPaymentIcon('waffo')
                          if (method.icon) {
                            methodIcon = (
                              <img
                                src={method.icon}
                                alt={method.name}
                                className='h-4 w-4 object-contain'
                              />
                            )
                          }

                          return (
                            <Button
                              key={methodKey}
                              variant='outline'
                              onClick={() => {
                                if (unavailable) {
                                  if (!hasDisplayConfig) return
                                  onValidationRequest?.()
                                  return
                                }
                                onWaffoMethodSelect(method, index)
                              }}
                              aria-disabled={unavailable}
                              aria-label={method.name}
                              className={cn(
                                'min-h-[68px] w-full min-w-0 justify-start gap-2.5 rounded-lg px-3 py-2 text-left',
                                unavailable && 'cursor-not-allowed opacity-50',
                                validationTarget === 'payment-method' &&
                                  'border-destructive ring-1 ring-destructive/50'
                              )}
                            >
                              <span
                                className={cn(
                                  'size-4 shrink-0 rounded-full border',
                                  selectedWaffoMethodIndex === index &&
                                    'border-primary border-[5px]'
                                )}
                              />
                              {methodIcon}
                              <span className='flex min-w-0 flex-1 items-center gap-3'>
                                <span className='min-w-0 flex-1'>
                                  <span className='block truncate font-medium'>
                                    {method.name}
                                  </span>
                                </span>
                                <span className='flex shrink-0 flex-col items-end text-right'>
                                  {shouldShowPaymentMethodQuote(
                                    unavailable,
                                    quote
                                  ) && (
                                    <span className='text-foreground text-base font-semibold tracking-tight tabular-nums sm:text-lg'>
                                      {formatPaymentQuoteAmount(
                                        quote,
                                        method.currency_symbol
                                      )}
                                    </span>
                                  )}
                                  <span className='text-muted-foreground text-xs leading-4'>
                                    {hasDisplayConfig
                                      ? getMethodCommissionLabel(
                                          method.topup_ratio,
                                          t
                                        )
                                      : t('Payment method is unavailable')}
                                  </span>
                                </span>
                              </span>
                            </Button>
                          )
                        })}
                      </div>
                    </div>
                  )}
              </>
            )}
          </div>
        ) : (
          <Alert>
            <AlertDescription>
              {t(
                'Online topup is not enabled. Please use redemption code or contact administrator.'
              )}
            </AlertDescription>
          </Alert>
        )}

        {/* Redemption Code Section */}
        {redemptionEnabled ? (
          <div className='space-y-2.5 border-t pt-3 sm:space-y-3 sm:pt-4'>
            <Label
              htmlFor='redemption-code'
              className='text-muted-foreground text-xs font-medium tracking-wider uppercase'
            >
              {t('Promo / bonus code')}
            </Label>
            <div className='grid grid-cols-[minmax(0,1fr)_auto] gap-2'>
              <Input
                id='redemption-code'
                value={redemptionCode}
                onChange={(e) => onRedemptionCodeChange(e.target.value)}
                placeholder={t('Enter a promo or bonus code')}
                className='h-9 min-w-0'
              />
              <Button
                onClick={onRedeem}
                disabled={redeeming}
                variant='outline'
                className='h-9 px-4'
              >
                {redeeming && <Loader2 className='mr-2 h-4 w-4 animate-spin' />}
                {t('Apply')}
              </Button>
            </div>
            <p className='text-muted-foreground text-xs'>
              {t('The bonus will be added after verification.')}
            </p>
            {topupLink && (
              <p className='text-muted-foreground text-xs'>
                {t('Need a redemption code?')}{' '}
                <a
                  href={topupLink}
                  target='_blank'
                  rel='noopener noreferrer'
                  className='inline-flex items-center gap-1 underline-offset-4 hover:underline'
                >
                  {t('Get one here')}
                  <ExternalLink className='h-3 w-3' />
                </a>
              </p>
            )}
          </div>
        ) : (
          <Alert className='border-t'>
            <AlertDescription>
              {t(
                'Redemption codes are disabled until the administrator confirms compliance terms.'
              )}
            </AlertDescription>
          </Alert>
        )}

        <AffiliateRewardsCard
          user={affiliateUser}
          affiliateLink={affiliateLink}
          onTransfer={onTransferAffiliate}
          complianceConfirmed={affiliateComplianceConfirmed}
          loading={affiliateLoading}
          status={affiliateStatus}
          embedded
        />
      </CardContent>
    </Card>
  )
}

function StepIndicator(props: {
  number: number
  label: string
  active: boolean
  complete: boolean
}) {
  return (
    <span
      className={cn(
        'flex shrink-0 items-center gap-2',
        props.active && 'text-foreground'
      )}
    >
      <span
        className={cn(
          'flex size-7 items-center justify-center rounded-full border text-sm',
          props.active && 'border-primary bg-primary text-primary-foreground',
          props.complete && !props.active && 'border-primary/60 text-primary'
        )}
      >
        {props.number}
      </span>
      <span>{props.label}</span>
    </span>
  )
}

function CashbackTierPanel(props: {
  amount: number
  currencyLabel: string
  summary: CashbackTierSummary
  tiers: CashbackThreshold[]
  regularTiers?: CashbackThreshold[]
  isReferralCashback?: boolean
  baseAmountMultiplier?: number
}) {
  const { t } = useTranslation()
  const { currencyLabel, summary, tiers, baseAmountMultiplier } = props

  if (!summary.current && !summary.next) {
    return (
      <div className='border-muted bg-muted/20 space-y-1 rounded-lg border px-3 py-3 sm:px-4'>
        <div className='text-base leading-6 font-semibold'>
          {t(
            props.isReferralCashback
              ? 'Referral program cashback'
              : 'Top-up cashback'
          )}
        </div>
        <p className='text-muted-foreground text-xs'>
          {t('Cashback is not configured yet')}
        </p>
      </div>
    )
  }

  const activeTierIndex = summary.current
    ? tiers.findIndex(
        (tier) =>
          tier.min_amount === summary.current?.min_amount &&
          tier.cashback_percent === summary.current?.cashback_percent
      )
    : -1
  const displayTiers = getCashbackTierDisplayThresholds(
    tiers,
    baseAmountMultiplier
  ).map((tier) => ({
    ...tier,
    min_amount: backendAmountToWalletDisplay(tier.min_amount),
  }))

  return (
    <div className='space-y-3'>
      <div className='text-base leading-6 font-semibold'>
        {t(
          props.isReferralCashback
            ? 'Referral program cashback'
            : 'Top-up cashback'
        )}
      </div>
      <div className='overflow-x-auto pb-1'>
        <div
          aria-label={t('Cashback progress')}
          className='bg-muted/70 flex min-w-[360px] overflow-hidden rounded-full'
          role='progressbar'
          aria-valuemin={0}
          aria-valuemax={tiers.length}
          aria-valuenow={activeTierIndex >= 0 ? activeTierIndex + 1 : 0}
        >
          {tiers.map((tier, index) => {
            const displayTier = displayTiers[index]
            const nextTier = displayTiers[index + 1]
            const isActive =
              summary.current?.min_amount === tier.min_amount &&
              summary.current?.cashback_percent === tier.cashback_percent

            return (
              <div
                key={`range-${tier.min_amount}-${tier.cashback_percent}`}
                className={cn(
                  'flex min-h-10 min-w-0 flex-1 items-center justify-center px-3 text-center text-[11px] font-medium leading-tight whitespace-nowrap transition-colors',
                  index > 0 && 'border-l border-background/30',
                  isActive
                    ? 'bg-primary/75 text-primary-foreground shadow-[inset_0_0_0_1px_hsl(var(--primary)/0.35)]'
                    : 'text-muted-foreground hover:bg-muted'
                )}
              >
                {getCashbackTierRangeLabel(
                  displayTier,
                  nextTier,
                  currencyLabel,
                  t
                )}{' '}
                ·{' '}
                {props.isReferralCashback ? (
                  <>
                    <span className='line-through opacity-70'>
                      {getCashbackTierSummary(
                        tier.min_amount,
                        props.regularTiers ?? []
                      ).current?.cashback_percent ?? 0}
                      %
                    </span>{' '}
                    <span>{tier.cashback_percent}%</span>
                  </>
                ) : (
                  `${tier.cashback_percent}%`
                )}
              </div>
            )
          })}
        </div>
      </div>
    </div>
  )
}
