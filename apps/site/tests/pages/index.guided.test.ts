// SPDX-License-Identifier: Apache-2.0

import { mountSuspended } from '@nuxt/test-utils/runtime'
import { fireEvent, screen, waitFor } from '@testing-library/vue'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import Page from '~/pages/index.vue'
import { defaultStyle } from '~/utils/qr/style'
import { decodeFragment, encodeFragment } from '~/utils/url/fragment'

const mounted: { unmount: () => void }[] = []

/** The page as a visitor of the English or the German address sees it. */
async function openPage(locale: 'en-US' | 'de-DE' = 'en-US') {
  const wrapper = await mountSuspended(Page, { route: `/${locale}/`, attachTo: document.body })
  mounted.push(wrapper)
  return wrapper
}

async function chooseKind(name: string, label = 'What the code says') {
  const select = await screen.findByLabelText(label)
  const option = Array.from(select.querySelectorAll('option')).find(
    (item) => item.textContent?.trim() === name,
  )
  if (!option) throw new Error(`no kind named ${name}`)
  await fireEvent.update(select, option.value)
}

beforeEach(() => {
  history.replaceState(null, '', '/')
  vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue({
    putImageData: vi.fn(),
  } as unknown as CanvasRenderingContext2D)
})

afterEach(() => {
  mounted.splice(0).forEach((wrapper) => wrapper.unmount())
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
  vi.useRealTimers()
  delete (navigator as { sendBeacon?: unknown }).sendBeacon
})

describe('guided input on the page', () => {
  it('offers free text and the five guided kinds', async () => {
    await openPage()
    const select = await screen.findByLabelText('What the code says')
    expect(Array.from(select.querySelectorAll('option')).map((item) => item.textContent?.trim())).toEqual([
      'Free text',
      'WiFi',
      'Contact (vCard)',
      'Appointment',
      'Telephone number',
      'SEPA transfer',
    ])
  })

  it('draws a WiFi code from its form and keeps every entry inside the tab', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    const leaves = () => {
      throw new Error('this call would have left the tab')
    }
    const fetchSpy = vi.spyOn(globalThis, 'fetch').mockImplementation(leaves)
    const openSpy = vi.spyOn(XMLHttpRequest.prototype, 'open').mockImplementation(leaves)
    const worker = vi.fn(leaves)
    vi.stubGlobal('Worker', worker)
    const beacon = vi.fn(leaves)
    Object.defineProperty(navigator, 'sendBeacon', { value: beacon, configurable: true })
    const socket = vi.fn(leaves)
    vi.stubGlobal('WebSocket', socket)

    await openPage()
    await chooseKind('WiFi')
    await fireEvent.update(screen.getByLabelText(/Network name/), 'Caf;e')
    await fireEvent.update(screen.getByLabelText(/Password/), 'pa;ss"wo:rd,1')

    expect(await screen.findByRole('img', { name: 'The drawn code' })).toBeVisible()
    await vi.advanceTimersByTimeAsync(400)
    const restored = decodeFragment(window.location.hash.slice(1))
    expect(restored?.guided).toEqual({
      kind: 'wifi',
      fields: { security: 'WPA', ssid: 'Caf;e', password: 'pa;ss"wo:rd,1' },
    })

    expect(fetchSpy).not.toHaveBeenCalled()
    expect(openSpy).not.toHaveBeenCalled()
    expect(worker).not.toHaveBeenCalled()
    expect(beacon).not.toHaveBeenCalled()
    expect(socket).not.toHaveBeenCalled()
  })

  it('reports a wrong IBAN at that field once it was left, and nothing at a field not visited', async () => {
    await openPage()
    await chooseKind('SEPA transfer')
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()

    const iban = screen.getByLabelText(/IBAN/)
    await fireEvent.update(iban, 'DE89 3704 0044 0532 0130 01')
    await fireEvent.focusOut(iban)

    const alert = await screen.findByRole('alert')
    expect(alert).toHaveTextContent('check digits')
    expect(iban).toHaveAccessibleDescription(/check digits/)
    expect(iban).toBeInvalid()
    expect(screen.getAllByRole('alert')).toHaveLength(1)

    const name = screen.getByLabelText(/Recipient name/)
    await fireEvent.focusOut(name)
    await waitFor(() => expect(screen.getAllByRole('alert')).toHaveLength(2))
    expect(name).toHaveAccessibleDescription('This field is required.')
  })

  it('takes no logo for a SEPA transfer, and gives it back for other kinds', async () => {
    await openPage()
    expect(await screen.findByRole('button', { name: 'Add a logo' })).toBeEnabled()

    await chooseKind('SEPA transfer')
    expect(screen.getByRole('button', { name: 'Add a logo' })).toBeDisabled()
    expect(screen.getByText(/A SEPA code takes no logo/)).toBeVisible()

    await chooseKind('WiFi')
    expect(screen.getByRole('button', { name: 'Add a logo' })).toBeEnabled()
  })

  it('says what a switch of kind left behind, and keeps it for the way back', async () => {
    await openPage()
    await chooseKind('WiFi')
    await fireEvent.update(screen.getByLabelText(/Network name/), 'Home')
    await chooseKind('Telephone number')

    expect(screen.getByRole('status')).toHaveTextContent('Not carried over from WiFi: Network name (SSID)')

    await chooseKind('WiFi')
    expect(screen.getByLabelText(/Network name/)).toHaveValue('Home')
  })

  it('carries a telephone number from a contact to the number form', async () => {
    await openPage()
    await chooseKind('Contact (vCard)')
    await fireEvent.update(screen.getByLabelText('Telephone'), '+49 151 1234567')
    await chooseKind('Telephone number')

    expect(screen.getByLabelText(/Telephone number/)).toHaveValue('+49 151 1234567')
  })

  it('opens an old link of a guided kind with its form filled in, and the form stays editable', async () => {
    history.replaceState(
      null,
      '',
      `/#${encodeFragment('', defaultStyle(), { kind: 'tel', fields: { number: '+49 151 1234567' } })}`,
    )

    await openPage()

    expect(await screen.findByLabelText('What the code says')).toHaveValue('tel')
    const number = screen.getByLabelText(/Telephone number/)
    expect(number).toHaveValue('+49 151 1234567')
    await fireEvent.update(number, '+49 30 98765')
    expect(screen.getByLabelText(/Telephone number/)).toHaveValue('+49 30 98765')
  })

  it('shows German labels on the German address', async () => {
    await openPage('de-DE')
    await chooseKind('SEPA-Überweisung', 'Was der Code enthält')

    expect(screen.getByLabelText(/Name des Empfängers/)).toBeInTheDocument()
    expect(screen.getByLabelText(/Betrag in Euro/)).toBeInTheDocument()
  })

  it('warns at the password and the IBAN that the link keeps them in plain text', async () => {
    await openPage()
    await chooseKind('WiFi')
    expect(screen.getByLabelText(/Password/)).toHaveAccessibleDescription(/plain text/)
    await chooseKind('SEPA transfer')
    expect(screen.getByLabelText(/IBAN/)).toHaveAccessibleDescription(/plain text.*can read it/)
  })

  it('asks for the WiFi password unless the network is open', async () => {
    await openPage()
    await chooseKind('WiFi')
    expect(screen.getByLabelText(/Password/)).toBeRequired()
    await fireEvent.update(screen.getByLabelText('Security'), 'nopass')
    await waitFor(() => expect(screen.getByLabelText(/Password/)).not.toBeRequired())
  })

  it('warns when a guided payload makes the link long', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true })
    await openPage()
    await chooseKind('Contact (vCard)')
    await fireEvent.update(screen.getByLabelText('First name'), 'Erika')
    await fireEvent.update(screen.getByLabelText('Note'), 'long note '.repeat(80))
    await vi.advanceTimersByTimeAsync(400)

    expect(await screen.findByText(/This link has \d+ characters/)).toBeVisible()
  })

  it('turns a guided code into free text with the text it said', async () => {
    await openPage()
    await chooseKind('Telephone number')
    await fireEvent.update(screen.getByLabelText(/Telephone number/), '+49 30 1')
    await fireEvent.click(screen.getByRole('button', { name: 'Edit as free text' }))

    expect(screen.getByLabelText('What the code says')).toHaveValue('text')
    expect(screen.getByLabelText('Text')).toHaveValue('tel:+49301')
    expect(screen.queryByRole('status')).not.toBeInTheDocument()
  })
})
