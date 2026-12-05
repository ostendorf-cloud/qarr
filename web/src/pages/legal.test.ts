// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { createGovueI18n } from '@ostendorf-cloud/govue'
import { render, screen, within } from '@testing-library/vue'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'

import { clearOperatorMeta, fixtureOperator, setOperatorMeta } from '../operatorFixture'
import ImprintPage from './ImprintPage.vue'
import PrivacyPage from './PrivacyPage.vue'

// The operator comes from the deployment. Every test starts with the fixture operator in the
// head, the way the server writes it, and the ones about a missing value set their own.
beforeEach(() => {
  setOperatorMeta(JSON.stringify(fixtureOperator))
})
afterEach(clearOperatorMeta)

// The texts follow the ostendorf.tech texts and differ where qarr does something else. These
// tests pin the sections in their order and the claims the adaptation rests on, so a later edit
// cannot drop a section or bring back one this site has no basis for. Each clause is a whole
// sentence, so a changed figure or a flipped negation fails it.

type Locale = 'de' | 'en'

function show(page: typeof ImprintPage, locale: Locale) {
  return render(page, { global: { plugins: [createGovueI18n({ locale })] } })
}

function mainText(): string {
  return (screen.getByRole('main').textContent ?? '').replace(/\s+/g, ' ').trim()
}

function headings(levels: readonly number[]): string[] {
  return within(screen.getByRole('main'))
    .getAllByRole('heading')
    .filter((heading) => levels.includes(Number(heading.tagName.slice(1))))
    .map((heading) => (heading.textContent ?? '').replace(/\s+/g, ' ').trim())
}

const locales: Locale[] = ['de', 'en']

// What no text of this site may carry.
const DISPUTE_RESOLUTION =
  /Verbraucherstreitbeilegung|Verbraucherschlichtung|Streitbeilegung|dispute resolution|arbitration/i

const IMPRINT_HEADINGS = {
  de: ['Kontakt', 'Umsatzsteuer-ID', 'Redaktionell verantwortlich nach § 18 Abs. 2 MStV'],
  en: [
    'Contact',
    'VAT ID',
    'Editorially responsible under Section 18(2) of the German Interstate Media Treaty (MStV)',
  ],
} as const

describe.each(locales)('the imprint in %s', (locale) => {
  it('has the sections of the ostendorf.tech imprint in their order', () => {
    show(ImprintPage, locale)

    expect(headings([2])).toEqual(IMPRINT_HEADINGS[locale])
  })

  it('names the operator, the contact and the VAT ID from the injected values', () => {
    show(ImprintPage, locale)
    const main = screen.getByRole('main')

    expect(main).toHaveTextContent(fixtureOperator.name)
    expect(main).toHaveTextContent(fixtureOperator.street)
    expect(main).toHaveTextContent(`${fixtureOperator.postalCode} ${fixtureOperator.city}`)
    expect(main).toHaveTextContent(fixtureOperator.country)
    expect(within(main).getByRole('link', { name: fixtureOperator.phone })).toHaveAttribute(
      'href',
      'tel:+49301234567',
    )
    expect(within(main).getByRole('link', { name: fixtureOperator.email })).toHaveAttribute(
      'href',
      `mailto:${fixtureOperator.email}`,
    )
    expect(main).toHaveTextContent(fixtureOperator.vatId)
    expect(main).toHaveTextContent(fixtureOperator.representative)
    expect(main).toHaveTextContent(fixtureOperator.register)
  })

  it('names the content responsible person the deployment sets', () => {
    show(ImprintPage, locale)

    expect(mainText()).toContain(fixtureOperator.contentResponsible)
    expect(mainText().split(fixtureOperator.street)).toHaveLength(2)
  })

  it('names the operator again as the editorially responsible person when none is set', () => {
    setOperatorMeta(JSON.stringify({ ...fixtureOperator, contentResponsible: undefined }))
    show(ImprintPage, locale)

    expect(mainText().split(fixtureOperator.street)).toHaveLength(3)
  })

  it('leaves out the lines and sections of the optional values that are not set', () => {
    setOperatorMeta(
      JSON.stringify({
        name: fixtureOperator.name,
        street: fixtureOperator.street,
        postalCode: fixtureOperator.postalCode,
        city: fixtureOperator.city,
        email: fixtureOperator.email,
      }),
    )
    show(ImprintPage, locale)
    const main = screen.getByRole('main')

    expect(headings([2])).toEqual([IMPRINT_HEADINGS[locale][0], IMPRINT_HEADINGS[locale][2]])
    expect(within(main).queryByRole('link', { name: /^\+/ })).toBeNull()
    expect(main.querySelector('a[href^="tel:"]')).toBeNull()
    expect(mainText()).not.toMatch(/Vertreten durch|Represented by|Registereintrag|Register entry/)
    expect(mainText()).not.toContain(fixtureOperator.country)
  })

  it('shows markup in a value as text', () => {
    setOperatorMeta(JSON.stringify({ ...fixtureOperator, name: '<b>Erika</b> & "Sohn"' }))
    show(ImprintPage, locale)

    expect(screen.getByRole('main').querySelector('b')).toBeNull()
    expect(mainText()).toContain('<b>Erika</b> & "Sohn"')
  })

  it.each([
    ['no tag', undefined],
    ['the unsubstituted placeholder', '__QARR_OPERATOR__'],
    ['an operator without a name', JSON.stringify({ ...fixtureOperator, name: '' })],
  ])('names nobody and still renders with %s', (_name, content) => {
    if (content === undefined) {
      clearOperatorMeta()
    } else {
      setOperatorMeta(content)
    }
    show(ImprintPage, locale)

    expect(screen.getAllByRole('heading', { level: 1 })).toHaveLength(1)
    expect(headings([2])).toEqual([])
    expect(mainText()).not.toContain(fixtureOperator.street)
  })

  it('has one h1 and no dispute resolution section', () => {
    show(ImprintPage, locale)

    expect(screen.getAllByRole('heading', { level: 1 })).toHaveLength(1)
    expect(document.body.textContent).not.toMatch(DISPUTE_RESOLUTION)
  })

  it('links the imprint and the privacy page of its language in the footer', () => {
    show(ImprintPage, locale)
    const footer = screen.getByRole('contentinfo')

    expect(footer.querySelector(`a[href="/${locale}/imprint"]`)).not.toBeNull()
    expect(footer.querySelector(`a[href="/${locale}/privacy"]`)).not.toBeNull()
    expect(footer.querySelector('a[href$="/terms"]')).toBeNull()
  })
})

const PRIVACY_HEADINGS = {
  de: [
    '1. Datenschutz auf einen Blick',
    'Allgemeine Hinweise',
    'Datenerfassung auf dieser Website',
    'Analyse-Tools und Tools von Drittanbietern',
    '2. Hosting',
    'Hosting auf eigener Hardware',
    '3. Allgemeine Hinweise und Pflichtinformationen',
    'Datenschutz',
    'Hinweis zur verantwortlichen Stelle',
    'Speicherdauer',
    'Allgemeine Hinweise zu den Rechtsgrundlagen der Datenverarbeitung auf dieser Website',
    'Empfänger von personenbezogenen Daten',
    'Widerruf Ihrer Einwilligung zur Datenverarbeitung',
    'Widerspruchsrecht gegen die Datenerhebung in besonderen Fällen sowie gegen Direktwerbung (Art. 21 DSGVO)',
    'Beschwerderecht bei der zuständigen Aufsichtsbehörde',
    'Recht auf Datenübertragbarkeit',
    'Auskunft, Berichtigung und Löschung',
    'Recht auf Einschränkung der Verarbeitung',
    'SSL- bzw. TLS-Verschlüsselung',
    'Widerspruch gegen Werbe-E-Mails',
    '4. Datenerfassung auf dieser Website',
    'Eingaben im QR-Code-Generator',
    'Cookies',
    'Lokaler Speicher (Sprache und Vorlagen)',
    'Server-Log-Dateien',
    'Besucherstatistik mit Umami',
    'Anfrage per E-Mail oder Telefon',
  ],
  en: [
    '1. Data protection at a glance',
    'General notes',
    'Data collection on this website',
    'Analytics tools and third-party tools',
    '2. Hosting',
    'Hosting on our own hardware',
    '3. General notes and mandatory information',
    'Data protection',
    'Information about the controller',
    'Storage period',
    'General notes on the legal grounds for data processing on this website',
    'Recipients of personal data',
    'Withdrawing your consent to data processing',
    'Right to object to the collection of data in special cases, and to direct marketing (Art. 21 GDPR)',
    'Right to lodge a complaint with the competent supervisory authority',
    'Right to data portability',
    'Access, rectification and erasure',
    'Right to restriction of processing',
    'SSL or TLS encryption',
    'Objection to promotional emails',
    '4. Data collection on this website',
    'Entries in the QR code generator',
    'Cookies',
    'Local storage (language and templates)',
    'Server log files',
    'Visitor statistics with Umami',
    'Enquiry by email or phone',
  ],
} as const

// What the site collects and keeps. Retention, hosting and the legal basis equal ostendorf.tech.
// The code and the chart set none of them, they are the owner's promise.
const CLAIMS = {
  de: [
    // the summary and the hosting
    'Diese Website setzt kein Cookie und zeigt deshalb kein Cookie-Banner.',
    'Was Sie in einen QR-Code eingeben, berechnet Ihr Browser selbst. Es wird nicht an unseren Server gesendet.',
    'Die Website wird auf eigener Hardware in Deutschland betrieben.',
    'Einen Hosting-Anbieter und einen Auftragsverarbeiter für das Hosting gibt es nicht',
    'Der Betrieb erfolgt auf Grundlage von Art. 6 Abs. 1 lit. f DSGVO.',
    // the input stays in the browser
    'Der Inhalt eines QR-Codes wird in Ihrem Browser berechnet und gezeichnet. Er wird nicht an den Server gesendet.',
    'Diese Anfragen enthalten weder Ihren Text noch Ihre Farben oder ein Logo von Ihnen. Ein Logo von Ihrem Gerät wird nie gesendet.',
    'Ein Browser sendet diesen Teil nie an einen Server.',
    'Ein Logo, das Sie hinzufügen, bleibt in diesem Browser und steht nie in der Adresse.',
    'Was Sie dort eingeben, etwa ein WLAN-Passwort oder eine IBAN, wird im Browser zu dem Text des Codes zusammengesetzt. Es wird nicht an den Server gesendet.',
    'Die Angaben sind Teil der Adresse, im Klartext nach dem #. Eine kopierte Adresse und der Verlauf des Browsers enthalten sie daher.',
    'Die Datei wird dort gelesen, nicht an den Server gesendet und nirgends gespeichert.',
    // cookies and local storage
    'Diese Website setzt kein Cookie. Ihr Browser sendet bei Anfragen an diese Website nur ein Cookie mit, das er schon hat.',
    'Der Server speichert davon nichts und setzt dieses Cookie nie.',
    'unter dem Schlüssel govue-language.',
    'Diese Seiten lesen den Wert nicht aus.',
    'Die Sprache ergibt sich aus der Adresse.',
    'Der Sprachcode wird nicht an den Server gesendet.',
    'unter den Schlüsseln qarr.templates und qarr.template-logo.* den Namen, die Farben, die Form und ein Logo der Vorlage ab.',
    'höchstens 256 mal 256 Pixel groß.',
    'Vorlagen werden nie an den Server gesendet und verlassen den Browser nicht.',
    'Die Schaltfläche Vorlagen exportieren schreibt eine Datei auf Ihr Gerät.',
    'Sie löschen eine Vorlage mit der Schaltfläche Löschen in der Seite, alle Vorlagen mit dem Löschen der Website-Daten in den Einstellungen Ihres Browsers.',
    'Darüber hinaus speichern wir keine weiteren Informationen in Ihrem Endgerät',
    // the application log and the ingress log
    'Unsere Anwendung (unser Webserver) schreibt kein Zugriffsprotokoll. Sie protokolliert weder Anfragen noch IP-Adressen noch Pfade.',
    'Die Zeile zu einem Fehler bei einer Anfrage trägt eine zufällige, von unserem Server vergebene Anfrage-Kennung.',
    'hinter dem vorgeschalteten Ingress ist das die Adresse des Ingress.',
    'Die Zeile zu einem Fehler beim Ausliefern eines Logos nennt den Namen dieses Logos.',
    'Der Teil der Adresse nach dem # gehört nicht zur Anfragezeile. Ihr Browser sendet ihn nie, deshalb steht er in keinem Protokoll.',
    'Die Erfassung dieser Daten erfolgt auf Grundlage von Art. 6 Abs. 1 lit. f DSGVO.',
    'werden nur für einen begrenzten Zeitraum aufbewahrt und spätestens nach 30 Tagen automatisch gelöscht. Die einzige Ausnahme von diesen 30 Tagen:',
    // the server side counting
    'Umami läuft nicht in Ihrem Browser: Es wird kein Skript geladen, kein Cookie gesetzt und nichts auf Ihrem Endgerät gespeichert oder ausgelesen.',
    'IP-Adresse, gekürzt auf das Netz /24 (IPv4) bzw. /48 (IPv6); die vollständige IP-Adresse erhält Umami nicht',
    'Was Sie in einen QR-Code eingeben, gehört nie dazu: Die Seite meldet nur ihr festes Routenmuster, zum Beispiel /de/privacy.',
    'Gezählt wird, nachdem eine HTML-Seite erfolgreich ausgeliefert wurde.',
    'Weiterleitungen, Fehlerseiten, die Sitemap, die Logo-Anfragen und Dateien wie Skripte und Bilder werden nicht gezählt.',
    'Aufrufe, die Ihr Browser nur vorab lädt,',
    'Aufrufe durch Bots und Anfragen aus privaten Adressbereichen.',
    'Die Statistikdaten werden nach 14 Monaten automatisch gelöscht. In den Sicherungskopien der Datenbank bleiben sie danach noch bis zu 15 Tage erhalten.',
    'Die Verarbeitung erfolgt auf Grundlage von Art. 6 Abs. 1 lit. f DSGVO.',
  ],
  en: [
    'this website sets no cookie and therefore shows no cookie banner.',
    'Your browser itself computes what you enter into a QR code. It is not sent to our server.',
    'The website is operated on our own hardware in Germany.',
    'There is no hosting provider and no processor for hosting',
    'This is carried out on the basis of Art. 6(1)(f) GDPR.',
    'The content of a QR code is computed and drawn in your browser. It is not sent to the server.',
    'Those requests carry neither your text nor your colours nor a logo of yours. A logo from your device is never sent.',
    'A browser never sends that part to a server.',
    'A logo you add stays in this browser and never appears in the address.',
    'What you enter there, such as a WiFi password or an IBAN, is put together into the text of the code in your browser. It is not sent to the server.',
    'The entries are part of the address, in plain text after the #. A copied address and the browser history therefore keep them.',
    'The file is read there, not sent to the server and not stored anywhere.',
    'This website sets no cookie. Your browser sends with requests to this website only a cookie it already has.',
    'The server stores nothing of this and never sets that cookie.',
    'under the key govue-language.',
    'These pages do not read the value.',
    'The language comes from the address.',
    'The language code is not sent to the server.',
    'under the keys qarr.templates and qarr.template-logo.*.',
    'at most 256 by 256 pixels.',
    'Templates are never sent to the server and do not leave your browser.',
    'The Export templates button writes a file to your device.',
    'You delete one template with the Delete button on the page, and all of them by clearing the site data in your browser settings.',
    'Beyond this, we do not store any further information on your device',
    'Our application (our web server) writes no access log. It does not log requests, IP addresses or paths.',
    'The line for an error during a request carries a random request id that our server assigns.',
    'behind the ingress in front of the application, that is the address of the ingress.',
    'The line for an error while serving a logo names that logo.',
    'The part of the address after the # is not part of the request line. Your browser never sends it, so it appears in no log.',
    'This data is collected on the basis of Art. 6(1)(f) GDPR.',
    'are retained for a limited period only and are automatically deleted after 30 days at the latest. The only exception to these 30 days:',
    'Umami does not run in your browser: no script is loaded, no cookie is set, and nothing is stored on or read from your device.',
    'IP address, shortened to the /24 network (IPv4) or the /48 network (IPv6); Umami does not receive the full IP address',
    'What you enter into a QR code is never part of it: the page reports only its fixed route pattern, for example /en/privacy.',
    'A view is counted after an HTML page was served successfully.',
    'Redirects, error pages, the sitemap, the logo requests and files such as scripts and images are not counted.',
    'requests your browser merely preloads,',
    'requests by bots and requests from private address ranges.',
    'The statistics data is automatically deleted after 14 months. In the backup copies of the database, it remains for up to a further 15 days afterwards.',
    'This processing is carried out on the basis of Art. 6(1)(f) GDPR.',
  ],
} as const

// Parts of ostendorf.tech that qarr has no basis for, and claims the code contradicts.
const DROPPED = {
  de: [
    'Kontaktformular',
    'Proof of Work',
    'Ratenbegrenzung',
    'Soziale Medien',
    'Instagram',
    'Facebook',
    'WhatsApp',
    'LinkedIn',
    'Telefax',
    'Allgemeine Geschäftsbedingungen',
    'Download der Kontaktdatei',
    'Farbdarstellung',
    'Links zu anderen Anbietern',
    'nicht geändert',
    'Cookie-Einwilligung',
  ],
  en: [
    'contact form',
    'proof of work',
    'Rate limiting',
    'Social media',
    'Instagram',
    'Facebook',
    'WhatsApp',
    'LinkedIn',
    'fax',
    'Terms and Conditions',
    'Download of the contact file',
    'colour scheme',
    'Links to other providers',
    'not modified',
    'cookie consent',
  ],
} as const

describe.each(locales)('the privacy page in %s', (locale) => {
  it('has the sections of the ostendorf.tech policy in their order', () => {
    show(PrivacyPage, locale)

    expect(headings([2, 3])).toEqual(PRIVACY_HEADINGS[locale])
  })

  it('names the controller and the contact from the injected values', () => {
    show(PrivacyPage, locale)
    const main = screen.getByRole('main')

    expect(main).toHaveTextContent(fixtureOperator.name)
    expect(main).toHaveTextContent(fixtureOperator.street)
    expect(main).toHaveTextContent(`${fixtureOperator.postalCode} ${fixtureOperator.city}`)
    expect(within(main).getByRole('link', { name: fixtureOperator.phone })).toHaveAttribute(
      'href',
      'tel:+49301234567',
    )
    expect(within(main).getByRole('link', { name: fixtureOperator.email })).toHaveAttribute(
      'href',
      `mailto:${fixtureOperator.email}`,
    )
    expect(main).toHaveTextContent(fixtureOperator.dataProtection)
  })

  it('leaves out the lines of the optional values that are not set', () => {
    setOperatorMeta(
      JSON.stringify({
        name: fixtureOperator.name,
        street: fixtureOperator.street,
        postalCode: fixtureOperator.postalCode,
        city: fixtureOperator.city,
        email: fixtureOperator.email,
      }),
    )
    show(PrivacyPage, locale)
    const main = screen.getByRole('main')

    expect(main).toHaveTextContent(fixtureOperator.email)
    expect(main.querySelector('a[href^="tel:"]')).toBeNull()
    expect(mainText()).not.toContain(fixtureOperator.dataProtection)
    expect(mainText()).not.toMatch(/Datenschutz: |Data protection: /)
  })

  it('still renders the whole statement with no operator', () => {
    clearOperatorMeta()
    show(PrivacyPage, locale)

    expect(headings([2, 3])).toEqual(PRIVACY_HEADINGS[locale])
    expect(mainText()).not.toContain(fixtureOperator.street)
  })

  it('pins the claims about what the site collects and keeps', () => {
    show(PrivacyPage, locale)
    const text = mainText()

    expect(CLAIMS[locale].filter((clause) => !text.includes(clause))).toEqual([])
  })

  it('lists the fields of the ingress log and of the counting', () => {
    show(PrivacyPage, locale)
    const items = Array.from(screen.getByRole('main').querySelectorAll('li')).map((li) =>
      (li.textContent ?? '').replace(/\s+/g, ' ').trim(),
    )

    // four restriction cases, six ingress log fields, six counted fields
    expect(items).toHaveLength(16)
    expect(items.some((item) => /IPv4/.test(item) && /IPv6/.test(item))).toBe(true)
    expect(items.filter((item) => /User-?[Aa]gent|user agent/.test(item))).toHaveLength(2)
  })

  it('drops what this site has no basis for', () => {
    show(PrivacyPage, locale)
    const text = mainText()

    expect(DROPPED[locale].filter((phrase) => text.includes(phrase))).toEqual([])
    expect(text).not.toMatch(/TODO|TBD|placeholder|Platzhalter/i)
  })

  it('has one h1 and no dispute resolution text', () => {
    show(PrivacyPage, locale)

    expect(screen.getAllByRole('heading', { level: 1 })).toHaveLength(1)
    expect(document.body.textContent).not.toMatch(DISPUTE_RESOLUTION)
  })

  it('links the imprint and the privacy page of its language in the footer', () => {
    show(PrivacyPage, locale)
    const footer = screen.getByRole('contentinfo')

    expect(footer.querySelector(`a[href="/${locale}/imprint"]`)).not.toBeNull()
    expect(footer.querySelector(`a[href="/${locale}/privacy"]`)).not.toBeNull()
    expect(footer.querySelector('a[href$="/terms"]')).toBeNull()
  })
})

describe('the German and the English privacy page', () => {
  function shape(locale: Locale) {
    const { unmount } = show(PrivacyPage, locale)
    const main = screen.getByRole('main')
    const result = {
      sections: main.querySelectorAll('section').length,
      headings: main.querySelectorAll('h2, h3, h4').length,
      paragraphs: main.querySelectorAll('p').length,
      items: main.querySelectorAll('li').length,
      // the English page links the binding German version, the German page has no such link
      links: main.querySelectorAll('a:not([hreflang])').length,
      figures: ((main.textContent ?? '').match(/\d+/g) ?? []).sort(),
    }
    unmount()
    return result
  }

  it('have the same structure and the same figures', () => {
    expect(shape('en')).toEqual(shape('de'))
  })
})

describe.each([
  ['imprint', ImprintPage],
  ['privacy', PrivacyPage],
] as const)('the %s page', (page, component) => {
  it('says in German that the German version is binding', () => {
    show(component, 'de')

    expect(screen.getByRole('main')).toHaveTextContent(
      'Rechtlich verbindlich ist die deutsche Fassung.',
    )
  })

  it('says in English that the German version is binding and links it', () => {
    show(component, 'en')

    expect(screen.getByRole('main')).toHaveTextContent(
      'This English text is a convenience translation. The German version is the legally binding one.',
    )
    expect(screen.getByRole('link', { name: 'View the German version' })).toHaveAttribute(
      'href',
      `/de/${page}`,
    )
  })
})
