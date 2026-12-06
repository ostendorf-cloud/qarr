// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

/**
 * The one place that reads the operator of the imprint and the privacy page.
 * The pages hold no operator fact. The deployment supplies them as OPERATOR_*
 * variables, the Go server reads them through govue/operator and writes them
 * into the content attribute of the tag below in every page it serves
 * (internal/webapp).
 */

import { inject, type InjectionKey } from 'vue'

/** The <meta> tag index.html carries a placeholder for. */
export const META_NAME = 'qarr-operator'

/**
 * The prerender provides true under this key. A page then writes the tokens
 * of govue's operator.Fill in place of every operator value, and the server
 * fills them when it starts, so a visitor without JavaScript reads the
 * operator. The browser provides nothing: a page renders the values of the
 * tag, which the client mount swaps in for the filled markup.
 */
export const operatorTokensKey: InjectionKey<boolean> = Symbol('qarr-operator-tokens')

/** useOperatorTokens reports whether the page renders tokens. */
export function useOperatorTokens(): boolean {
  return inject(operatorTokensKey, false)
}

const TOKEN_PREFIX = '__GOVUE_OPERATOR_'

/** upperSnake turns a JSON name such as vatId into VAT_ID, as Fill names it. */
function upperSnake(name: string): string {
  return name.replace(/[A-Z]/g, (c) => `_${c}`).toUpperCase()
}

/** fieldToken is the token Fill replaces with the escaped value of a field. */
export function fieldToken(name: keyof Operator): string {
  return `${TOKEN_PREFIX}${upperSnake(name)}__`
}

/** beginToken opens the line of an optional field, which Fill drops when it is empty. */
export function beginToken(name: OptionalField): string {
  return `${TOKEN_PREFIX}BEGIN_${upperSnake(name)}__`
}

/** endToken closes the line beginToken opened. */
export function endToken(name: OptionalField): string {
  return `${TOKEN_PREFIX}END_${upperSnake(name)}__`
}

/**
 * Operator is who the imprint names and the privacy page names as the
 * controller. The field names are the JSON tags of govue's operator.Operator.
 * The five required fields are always set on a page the server serves,
 * because it refuses to start without them.
 */
export interface Operator {
  name: string
  street: string
  postalCode: string
  city: string
  email: string
  country?: string
  phone?: string
  representative?: string
  register?: string
  vatId?: string
  contentResponsible?: string
  dataProtection?: string
}

const requiredFields = ['name', 'street', 'postalCode', 'city', 'email'] as const
const optionalFields = [
  'country',
  'phone',
  'representative',
  'register',
  'vatId',
  'contentResponsible',
  'dataProtection',
] as const

/** The optional fields, each of which has a line of its own for Fill. */
export type OptionalField = (typeof optionalFields)[number]

/** tokenOperator is the operator with every field replaced by its token. */
export function tokenOperator(): Operator {
  const operator: Partial<Record<keyof Operator, string>> = {}
  for (const field of [...requiredFields, ...optionalFields]) {
    operator[field] = fieldToken(field)
  }
  return operator as Operator
}

/**
 * useOperator is the operator a page renders. The prerender gets the tokens.
 * The browser gets the values of the tag, or undefined when there are none,
 * and the page then names nobody.
 */
export function useOperator(): Operator | undefined {
  return useOperatorTokens() ? tokenOperator() : readOperator()
}

/**
 * phoneHref is the tel: link of a phone number as written. It keeps the plus
 * sign and the digits and drops the spaces and the separators.
 */
export function phoneHref(phone: string): string {
  return `tel:${phone.replace(/[^+\d]/g, '')}`
}

/**
 * readOperator reads the operator out of the tag. It returns undefined when
 * there is no document (the prerender), the tag is missing, it still holds
 * the unsubstituted placeholder (the Vite dev server serves index.html as it
 * is), it is not JSON, or it lacks a required field. A page then leaves the
 * operator out instead of printing a blank name. An optional field that is
 * empty or not a string is left out.
 */
export function readOperator(doc?: Document): Operator | undefined {
  const source = doc ?? (typeof document === 'undefined' ? undefined : document)
  const content = source?.querySelector(`meta[name="${META_NAME}"]`)?.getAttribute('content')
  if (!content) {
    return undefined
  }

  let parsed: unknown
  try {
    parsed = JSON.parse(content)
  } catch {
    return undefined
  }
  if (typeof parsed !== 'object' || parsed === null || Array.isArray(parsed)) {
    return undefined
  }
  const record = parsed as Record<string, unknown>

  const operator: Partial<Operator> = {}
  for (const field of requiredFields) {
    const value = record[field]
    if (typeof value !== 'string' || value.trim() === '') {
      return undefined
    }
    operator[field] = value.trim()
  }
  for (const field of optionalFields) {
    const value = record[field]
    if (typeof value === 'string' && value.trim() !== '') {
      operator[field] = value.trim()
    }
  }

  return operator as Operator
}
