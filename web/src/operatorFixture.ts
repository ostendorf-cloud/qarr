// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

/**
 * A fixture operator for tests. Every value is invented and uses the reserved
 * example.test domain. No test names a real operator.
 */

import { META_NAME, type Operator } from './operator'

export const fixtureOperator: Required<Operator> = {
  name: 'Erika Mustermann',
  street: 'Musterstrasse 12',
  postalCode: '10115',
  city: 'Berlin',
  email: 'operator@example.test',
  country: 'Germany',
  phone: '+49 30 1234567',
  representative: 'Max Beispiel',
  register: 'Amtsgericht Berlin, HRB 000000',
  vatId: 'DE000000000',
  contentResponsible: 'Johanna Beispiel, Musterweg 3, 10115 Berlin',
  dataProtection: 'datenschutz@example.test',
}

/** setOperatorMeta puts the tag the server writes into the document head. */
export function setOperatorMeta(content: string): void {
  clearOperatorMeta()
  const meta = document.createElement('meta')
  meta.setAttribute('name', META_NAME)
  meta.setAttribute('content', content)
  document.head.appendChild(meta)
}

/** clearOperatorMeta removes the tag again. */
export function clearOperatorMeta(): void {
  document.head.querySelector(`meta[name="${META_NAME}"]`)?.remove()
}
