// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

/**
 * The one place that reads the operator of the imprint and the privacy page.
 * The pages hold no operator fact. The deployment supplies them as OPERATOR_*
 * variables, the Go server reads them through govue/operator and writes them
 * into the content attribute of the tag below in every page it serves
 * (internal/webapp).
 */

/** The <meta> tag index.html carries a placeholder for. */
export const META_NAME = 'qarr-operator'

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

/**
 * addressLines is the postal address, one line each: the street, the postal
 * code with the city, and the country where one is set.
 */
export function addressLines(operator: Operator): string[] {
  const lines = [operator.street, `${operator.postalCode} ${operator.city}`]
  if (operator.country) {
    lines.push(operator.country)
  }
  return lines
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
