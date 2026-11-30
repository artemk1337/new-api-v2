/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.
*/
import assert from 'node:assert/strict'
import { describe, test } from 'node:test'

import { SORT_OPTIONS } from '../constants'
import type { PricingModel } from '../types'
import { filterAndSortModels, filterBySearch, sortModels } from './filters'

function model(
  model_name: string,
  enable_groups: string[],
  group_ratio: Record<string, number>
): PricingModel {
  return {
    id: model_name.length,
    model_name,
    quota_type: 0,
    model_ratio: 1,
    completion_ratio: 1,
    enable_groups,
    group_ratio,
  }
}

const noFilters = {
  search: '',
  vendor: 'all',
  group: 'all',
  quotaType: 'all',
  modelType: 'all',
  tag: 'all',
}

describe('filterAndSortModels benefit sorting', () => {
  test('sorts by descending benefit and uses the selected group ratio', () => {
    const models = [
      model('minimum-group', ['standard', 'sale'], { standard: 1, sale: 0.5 }),
      model('selected-group', ['standard', 'sale'], {
        standard: 0.2,
        sale: 0.9,
      }),
    ]

    const sorted = filterAndSortModels(models, {
      ...noFilters,
      group: 'standard',
      sortBy: SORT_OPTIONS.BENEFIT,
    })

    assert.deepEqual(
      sorted.map((item) => item.model_name),
      ['selected-group', 'minimum-group']
    )
  })

  test('uses the minimum enabled group ratio and model name as a tie-breaker', () => {
    const models = [
      model('zeta', ['standard', 'sale'], { standard: 1, sale: 0.4 }),
      model('alpha', ['standard', 'sale'], { standard: 0.6, sale: 1 }),
      model('surcharge', ['standard'], { standard: 1.2 }),
    ]

    const sorted = filterAndSortModels(models, {
      ...noFilters,
      sortBy: SORT_OPTIONS.BENEFIT,
    })

    assert.deepEqual(
      sorted.map((item) => item.model_name),
      ['zeta', 'alpha', 'surcharge']
    )
  })
})

describe('price sorting', () => {
  test('sorts tiered models by first tier input price and group ratio', () => {
    const tiered = (
      model_name: string,
      billing_expr: string,
      group_ratio: Record<string, number>,
      model_ratio?: number
    ): PricingModel => ({
      ...model(model_name, Object.keys(group_ratio), group_ratio),
      model_ratio,
      billing_mode: 'tiered_expr',
      billing_expr,
    })
    const models = [
      tiered(
        'grouped',
        'len <= 100 ? tier("base", p * 2 + c * 3) : tier("long", p * 10)',
        { standard: 0.5 },
        0.01
      ),
      tiered('cheaper', 'tier("base", p * 0.5 + c * 3)', { standard: 1 }, 100),
      tiered('free', 'tier("base", p * 0 + c * 3)', { standard: 1 }),
      tiered('unpriced', 'tier("base", c * 3)', { standard: 0.1 }),
      { ...model('ratio', ['standard'], { standard: 0.5 }), model_ratio: 0.75 },
    ]

    assert.deepEqual(
      sortModels(models, SORT_OPTIONS.PRICE_LOW, 'standard').map(
        (item) => item.model_name
      ),
      ['free', 'cheaper', 'ratio', 'grouped', 'unpriced']
    )
    assert.deepEqual(
      sortModels(models, SORT_OPTIONS.PRICE_HIGH, 'standard').map(
        (item) => item.model_name
      ),
      ['grouped', 'ratio', 'cheaper', 'free', 'unpriced']
    )
  })

  test('preserves zero legacy prices', () => {
    const zero = { ...model('zero', [], {}), model_ratio: 0 }
    const positive = { ...model('positive', [], {}), model_ratio: 1 }
    assert.deepEqual(
      sortModels([positive, zero], SORT_OPTIONS.PRICE_LOW).map(
        (item) => item.model_name
      ),
      ['zero', 'positive']
    )
  })
})

test('finds the canonical pricing entry by an alias without duplicating it', () => {
  const canonical = {
    ...model('claude-opus', ['default'], { default: 1 }),
    aliases: ['cursor-opus', 'opus-latest'],
  }
  const unrelated = model('other', ['default'], { default: 1 })
  assert.deepEqual(filterBySearch([canonical, unrelated], 'CURSOR-OPUS'), [
    canonical,
  ])
  assert.deepEqual(filterBySearch([canonical, unrelated], 'opus'), [canonical])
})
