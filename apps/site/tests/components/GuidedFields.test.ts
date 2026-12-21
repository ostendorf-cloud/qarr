// SPDX-License-Identifier: Apache-2.0

import { readFileSync } from 'node:fs'
import { join } from 'node:path'

import { mountSuspended } from '@nuxt/test-utils/runtime'
import { fireEvent, screen } from '@testing-library/vue'
import { afterEach, describe, expect, it } from 'vitest'

import GuidedFields from '~/components/GuidedFields.vue'
import { GUIDED_KINDS, SPECS, type Errors, type Fields, type GuidedKind } from '~/utils/qr/guided'
import type { ErrorCode } from '~/utils/qr/guided/shared'

const CODES: ErrorCode[] = [
  'required',
  'nameRequired',
  'control',
  'tooLong',
  'tooLongBytes',
  'tooShort',
  'format',
  'ibanChecksum',
  'amountRange',
  'endBeforeStart',
  'payloadTooBig',
]

type Tree = { [key: string]: string | Tree }

// Read as files: the i18n build step turns an imported JSON file into compiled messages.
function load(name: string): { form: Tree } {
  return JSON.parse(readFileSync(join(process.cwd(), 'i18n', 'locales', `${name}.json`), 'utf8'))
}
const de = load('de-DE')
const en = load('en-US')

function at(tree: Tree, path: string[]): unknown {
  return path.reduce<unknown>((node, part) => (node as Tree | undefined)?.[part], tree)
}

// Mounted on the document so the queries of Testing Library find them; removed after each test.
const mounted: { unmount: () => void }[] = []
afterEach(() => mounted.splice(0).forEach((wrapper) => wrapper.unmount()))

async function mountFields(kind: GuidedKind, fields: Fields = {}, errors: Errors = {}) {
  const wrapper = await mountSuspended(GuidedFields, {
    props: { kind, modelValue: fields, errors },
    attachTo: document.body,
  })
  mounted.push(wrapper)
  return wrapper
}

describe('the texts of the guided forms', () => {
  for (const [name, messages] of [
    ['de-DE', de],
    ['en-US', en],
  ] as const) {
    it(`has a label for every field of every kind in ${name}`, () => {
      for (const kind of GUIDED_KINDS) {
        for (const spec of SPECS[kind]) {
          expect(at(messages.form as Tree, ['field', kind, spec.key]), `${kind}.${spec.key}`).toEqual(
            expect.any(String),
          )
        }
        for (const spec of SPECS[kind]) {
          for (const option of spec.options ?? []) {
            expect(at(messages.form as Tree, ['option', option])).toEqual(expect.any(String))
          }
        }
      }
    })

    it(`has a message for every error code in ${name}`, () => {
      for (const code of CODES) {
        expect(at(messages.form as Tree, ['error', code]), code).toEqual(expect.any(String))
      }
    })
  }
})

describe('GuidedFields', () => {
  it('labels every control of a kind', async () => {
    const wrapper = await mountFields('vcard')
    const labels = wrapper.findAll('label').map((label) => label.text())
    expect(labels).toEqual(
      expect.arrayContaining(['Vorname', 'Nachname', 'Telefon', 'E-Mail-Adresse', 'Notiz']),
    )
    expect(wrapper.findAll('input, textarea, select').length).toBe(SPECS.vcard.length)
    expect(wrapper.find('input[type="tel"]').attributes('autocomplete')).toBeUndefined()
    expect(wrapper.find('input[type="tel"]').attributes('placeholder')).toBe('+49 151 1234567')
  })

  it('says nothing about a field nobody has visited', async () => {
    await mountFields('sepa', {}, { name: { code: 'required' }, iban: { code: 'ibanChecksum' } })
    expect(screen.queryByRole('alert')).toBeNull()
  })

  it('shows an error after the field was left, tied to the field', async () => {
    await mountFields('sepa', { iban: 'x' }, { name: { code: 'required' }, iban: { code: 'ibanChecksum' } })
    const iban = screen.getByLabelText(/IBAN/)
    await fireEvent.focusOut(iban)

    const alert = await screen.findByRole('alert')
    expect(alert).toHaveTextContent('Prüfziffern')
    expect(iban).toHaveAttribute('aria-invalid', 'true')
    expect(iban).toHaveAccessibleDescription(/Prüfziffern/)
    // The recipient was not visited.
    expect(screen.getAllByRole('alert')).toHaveLength(1)
    expect(screen.getByLabelText(/Name des Empfängers/)).not.toHaveAttribute('aria-invalid')
  })

  it('fills the numbers of a message', async () => {
    await mountFields(
      'wifi',
      { ssid: 'x', security: 'WPA', password: 'abc' },
      { password: { code: 'tooShort', min: 8 } },
    )
    await fireEvent.focusOut(screen.getByLabelText(/Passwort/))
    expect(await screen.findByRole('alert')).toHaveTextContent('Mindestens 8 Zeichen.')
  })

  it('requires the WiFi password unless the network is open', async () => {
    const wrapper = await mountFields('wifi', { security: 'WPA' })
    expect(screen.getByLabelText(/Passwort/)).toBeRequired()
    await wrapper.setProps({ modelValue: { security: 'nopass' } })
    expect(screen.getByLabelText(/Passwort/)).not.toBeRequired()
  })

  it('replaces the whole object when a field changes', async () => {
    const wrapper = await mountFields('wifi', { security: 'WPA' })
    await wrapper.find('input[type="text"]').setValue('Home')
    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([{ security: 'WPA', ssid: 'Home' }])
  })

  it('requires the start of an appointment and not the end', async () => {
    await mountFields('event')
    expect(screen.getByLabelText(/Beginn/)).toBeRequired()
    expect(screen.getByLabelText(/Ende/)).not.toBeRequired()
  })

  it('switches the date inputs with all day and keeps the day already picked', async () => {
    const wrapper = await mountFields('event', { start: '2026-05-01T14:00', end: '2026-05-02T09:30' })
    expect(screen.getByLabelText(/Beginn/)).toHaveAttribute('type', 'datetime-local')

    await fireEvent.click(screen.getByRole('checkbox', { name: 'Ganztägig' }))
    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([
      { allDay: 'true', start: '2026-05-01', end: '2026-05-02' },
    ])
    await wrapper.setProps({ modelValue: { allDay: 'true', start: '2026-05-01', end: '2026-05-02' } })
    expect(screen.getByLabelText(/Beginn/)).toHaveAttribute('type', 'date')

    await fireEvent.click(screen.getByRole('checkbox', { name: 'Ganztägig' }))
    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([
      { allDay: '', start: '2026-05-01T00:00', end: '2026-05-02T00:00' },
    ])
  })

  it('warns at the WiFi password and the IBAN that the link keeps them in plain text', async () => {
    const wifi = await mountFields('wifi', { security: 'WPA' })
    expect(screen.getByLabelText(/Passwort/)).toHaveAccessibleDescription(/im Klartext/)
    wifi.unmount()
    await mountFields('sepa')
    expect(screen.getByLabelText(/IBAN/)).toHaveAccessibleDescription(/im Klartext/)
  })
})
