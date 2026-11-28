// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

/**
 * qarr's own texts, merged into govue's language layer under the key `qarr`
 * (main.ts, entry-prerender.ts). The guided input and the template panel are
 * here: the rest of the start page is English only, see AGENTS.md.
 *
 * vue-i18n gives "@", "|", "{" and "}" a meaning inside a message, so none of
 * them appears in a text below except as a {name} placeholder.
 */

import { inject } from 'vue'
import { languageKey, type MessageTree } from '@ostendorf-cloud/govue'

const en: MessageTree = {
  kind: {
    label: 'What the code says',
    hint: 'A guided form builds the text for you, in the format scanners expect.',
    text: 'Free text',
    wifi: 'WiFi',
    vcard: 'Contact (vCard)',
    event: 'Appointment',
    tel: 'Telephone number',
    sepa: 'SEPA transfer',
  },
  field: {
    wifi: {
      ssid: 'Network name (SSID)',
      security: 'Security',
      password: 'Password',
      hidden: 'Hidden network',
    },
    vcard: {
      given: 'First name',
      family: 'Last name',
      org: 'Organisation',
      title: 'Job title',
      phone: 'Telephone',
      email: 'Email address',
      url: 'Website',
      street: 'Street and number',
      postal: 'Postal code',
      city: 'City',
      country: 'Country',
      note: 'Note',
    },
    event: {
      title: 'Title',
      allDay: 'All day',
      start: 'Start',
      end: 'End',
      location: 'Location',
      description: 'Description',
    },
    tel: { number: 'Telephone number' },
    sepa: {
      name: 'Recipient name',
      iban: 'IBAN',
      bic: 'BIC',
      amount: 'Amount in euro',
      remittance: 'Reference',
    },
  },
  hint: {
    wifiPassword:
      'Not needed for an open network. Stays in the link in plain text. Anyone with the link can read it.',
    sepaIban: 'Stays in the link in plain text. Anyone with the link can read it.',
    sepaBic: 'Optional within the EEA, where the IBAN is enough. Required for other countries.',
    sepaAmount: 'Optional. A comma or a dot, at most two decimals.',
    telNumber: 'With country code, for example +49 151 1234567.',
    eventEnd: 'Optional.',
  },
  option: {
    WPA: 'WPA or WPA2 or WPA3',
    WEP: 'WEP',
    nopass: 'None (open network)',
  },
  error: {
    required: 'This field is required.',
    nameRequired: 'Enter a first or a last name.',
    control: 'Remove the line break or control character.',
    tooLong: 'At most {max} characters.',
    tooLongBytes: 'At most {max} bytes. Letters such as ü take two or more bytes.',
    tooShort: 'At least {min} characters.',
    format: 'This is not a valid value for this field.',
    ibanChecksum: 'The check digits of this IBAN are wrong. Check for a typing error.',
    amountRange: 'The amount must be at least 0.01.',
    endBeforeStart: 'The end is before the start.',
    payloadTooBig: 'The whole payment text may be at most {max} bytes. Shorten the text.',
  },
  logo: {
    sepaBlocked:
      'A SEPA code takes no logo. The EPC format fixes error correction level M, which a logo would raise. A logo you added is kept and drawn again for other types.',
    presets: 'Or choose one of the logos this site offers',
    presetFailed: 'That logo could not be loaded. Try again, or add a picture of your own.',
  },
  templates: {
    title: 'Templates',
    intro:
      'Save the colours, the module shape and the logo under a name and use them again. Templates are stored in this browser only and are never sent anywhere.',
    unavailable:
      'This browser does not allow storing data for this page, so templates cannot be saved. The rest of the page works.',
    nameLabel: 'Template name',
    nameHint: 'Up to {max} characters. A name that is taken gets a number.',
    save: 'Save current look',
    empty: 'No templates saved yet.',
    list: 'Saved templates',
    apply: 'Apply',
    rename: 'Rename',
    renameLabel: 'New name for {name}',
    renameSave: 'Save name',
    cancel: 'Cancel',
    remove: 'Delete',
    hasLogo: 'with logo',
    export: 'Export templates',
    import: 'Import templates',
    importLabel: 'Template file',
    importHint: 'A file made by Export. Up to {size} MB.',
    stored:
      'A logo is kept as image data in this browser, at most {side} by {side} pixels. At most {max} templates are kept. Deleting a template removes its data at once.',
    saved: 'Saved as {name}.',
    applied: 'Applied {name}.',
    renamed: 'Renamed to {name}.',
    removed: 'Deleted {name}.',
    imported: 'Imported {added} templates, skipped {skipped}.',
    importedOne: 'Imported 1 template, skipped {skipped}.',
    exported: 'Exported {count} templates.',
    exportedOne: 'Exported 1 template.',
    logoSkipped: 'The logo was not applied: a SEPA code stays free of a logo.',
    error: {
      full: 'The browser has no room left for this. Delete a template and try again.',
      limit: 'At most {max} templates are kept. Delete one first.',
      name: 'Enter a name of 1 to {max} characters without line breaks.',
      format: 'This file is not a template export.',
      logo: 'This logo is too large to be stored with a template.',
      fileTooLarge: 'The file is larger than {size} MB.',
      missing: 'That template no longer exists.',
      unavailable: 'This browser does not allow storing data for this page.',
    },
  },
  batch: {
    title: 'Many codes from a CSV file',
    intro:
      'Choose a CSV file with one row per code. The first line names the columns. The file is read in this browser and never sent anywhere. The codes use the colours, the shape and the logo set above.',
    bound:
      'A file may hold at most {max} rows and {size} KB. Past that nothing is generated. Split the file in parts, or use the API.',
    file: 'CSV file',
    fileHint: 'Comma, semicolon or tab separated, as text.',
    read: '{name}: {rows} rows, separated by {delimiter}.',
    comma: 'a comma',
    semicolon: 'a semicolon',
    tab: 'a tab',
    mappingTitle: 'Columns',
    columnText: 'Column with the text',
    columnLabel: 'Column with the label',
    labelHint: 'Printed under a code on the sheet and part of its file name in the archive.',
    noColumn: 'None',
    keep: 'The value from the form above',
    column: 'Column {number}: {name}',
    unnamed: 'no name',
    previewTitle: 'Preview',
    previewSummary: '{ready} of {rows} rows can be encoded. Nothing is generated yet.',
    previewLine: 'Line',
    previewLabel: 'Label',
    previewContent: 'Content',
    previewCaption: 'The first rows as they will be encoded',
    problemsTitle: 'Rows that cannot be encoded',
    problemLine: 'Line {line}: {problem}',
    more: 'and {count} more',
    outputTitle: 'Output',
    output: 'Format',
    archive: 'Archive of single PNG files (ZIP)',
    sheet: 'Print sheet (PDF) with cut marks',
    page: 'Page size',
    codeSize: 'Code size in millimetres',
    codeSizeHint: 'From {min} to {max}. A label adds a band under the code.',
    start: 'Generate {count} codes',
    cancel: 'Cancel',
    progress: 'Code {done} of {total}',
    cancelled: 'The batch was cancelled. Nothing was kept.',
    resultSummary: '{made} codes made, {failed} rows failed.',
    resultNone: 'No code could be made.',
    download: 'Download {name}',
    failedTitle: 'Rows that failed',
    adjustedTitle: 'Rows whose style was adjusted to stay readable',
    error: {
      fileTooLarge: 'The file is larger than {size} KB.',
      binary: 'This file is not a text file.',
      notUtf8:
        'This file is not UTF-8 text, so umlauts and other special characters would be wrong. Save it as "CSV UTF-8" in your spreadsheet program and choose it again.',
      empty: 'The file has no rows.',
      tooManyRows:
        'The file has {rows} rows and at most {max} are taken. Nothing was generated. Split the file in parts, or use the API.',
      rowTooLong: 'Line {line} is longer than {max} characters.',
      tooManyColumns: 'The file has more than {max} columns.',
      unterminatedQuote: 'The quote opened on line {line} is never closed.',
      codeSize: 'Enter a whole number from {min} to {max}.',
      outputTooLarge: 'The codes need more than {size} MiB. Use fewer rows or a smaller code size.',
      failed: 'The batch failed. Nothing was kept.',
    },
  },
  page: {
    address:
      "This page's own address carries the text, colours and shape, and what you enter in a guided form, so copying it shares exactly that part of the style; it is only as private as wherever that address is pasted. A logo you add stays in this browser and never travels in the link.",
  },
  switched: {
    dropped: 'Not carried over from {from}: {fields}. It returns if you switch back.',
  },
}

const de: MessageTree = {
  kind: {
    label: 'Was der Code enthält',
    hint: 'Ein geführtes Formular baut den Text im Format, das Scanner erwarten.',
    text: 'Freier Text',
    wifi: 'WLAN',
    vcard: 'Kontakt (vCard)',
    event: 'Termin',
    tel: 'Telefonnummer',
    sepa: 'SEPA-Überweisung',
  },
  field: {
    wifi: {
      ssid: 'Netzwerkname (SSID)',
      security: 'Verschlüsselung',
      password: 'Passwort',
      hidden: 'Verstecktes Netzwerk',
    },
    vcard: {
      given: 'Vorname',
      family: 'Nachname',
      org: 'Organisation',
      title: 'Position',
      phone: 'Telefon',
      email: 'E-Mail-Adresse',
      url: 'Website',
      street: 'Straße und Hausnummer',
      postal: 'Postleitzahl',
      city: 'Ort',
      country: 'Land',
      note: 'Notiz',
    },
    event: {
      title: 'Titel',
      allDay: 'Ganztägig',
      start: 'Beginn',
      end: 'Ende',
      location: 'Ort',
      description: 'Beschreibung',
    },
    tel: { number: 'Telefonnummer' },
    sepa: {
      name: 'Name des Empfängers',
      iban: 'IBAN',
      bic: 'BIC',
      amount: 'Betrag in Euro',
      remittance: 'Verwendungszweck',
    },
  },
  hint: {
    wifiPassword:
      'Bei einem offenen Netzwerk nicht nötig. Bleibt im Link im Klartext. Jeder mit dem Link kann es lesen.',
    sepaIban: 'Bleibt im Link im Klartext. Jeder mit dem Link kann es lesen.',
    sepaBic: 'Im EWR optional, dort genügt die IBAN. Für andere Länder erforderlich.',
    sepaAmount: 'Optional. Komma oder Punkt, höchstens zwei Nachkommastellen.',
    telNumber: 'Mit Ländervorwahl, zum Beispiel +49 151 1234567.',
    eventEnd: 'Optional.',
  },
  option: {
    WPA: 'WPA, WPA2 oder WPA3',
    WEP: 'WEP',
    nopass: 'Keine (offenes Netzwerk)',
  },
  error: {
    required: 'Dieses Feld ist erforderlich.',
    nameRequired: 'Geben Sie einen Vor- oder Nachnamen ein.',
    control: 'Entfernen Sie den Zeilenumbruch oder das Steuerzeichen.',
    tooLong: 'Höchstens {max} Zeichen.',
    tooLongBytes: 'Höchstens {max} Byte. Buchstaben wie ü belegen zwei oder mehr Byte.',
    tooShort: 'Mindestens {min} Zeichen.',
    format: 'Das ist kein gültiger Wert für dieses Feld.',
    ibanChecksum: 'Die Prüfziffern dieser IBAN stimmen nicht. Prüfen Sie auf Tippfehler.',
    amountRange: 'Der Betrag muss mindestens 0,01 betragen.',
    endBeforeStart: 'Das Ende liegt vor dem Beginn.',
    payloadTooBig:
      'Der gesamte Zahlungstext darf höchstens {max} Byte lang sein. Kürzen Sie den Text.',
  },
  logo: {
    sepaBlocked:
      'Ein SEPA-Code nimmt kein Logo auf. Das EPC-Format legt die Fehlerkorrektur auf Stufe M fest, die ein Logo anheben würde. Ein hinzugefügtes Logo bleibt erhalten und wird bei anderen Typen wieder gezeichnet.',
    presets: 'Oder wählen Sie eines der Logos dieser Seite',
    presetFailed:
      'Dieses Logo konnte nicht geladen werden. Versuchen Sie es erneut oder fügen Sie ein eigenes Bild hinzu.',
  },
  templates: {
    title: 'Vorlagen',
    intro:
      'Speichern Sie Farben, Modulform und Logo unter einem Namen und verwenden Sie sie wieder. Vorlagen liegen nur in diesem Browser und werden nirgendwohin gesendet.',
    unavailable:
      'Dieser Browser erlaubt für diese Seite kein Speichern von Daten, daher können keine Vorlagen gespeichert werden. Der Rest der Seite funktioniert.',
    nameLabel: 'Name der Vorlage',
    nameHint: 'Höchstens {max} Zeichen. Ein vergebener Name bekommt eine Nummer.',
    save: 'Aktuelles Aussehen speichern',
    empty: 'Noch keine Vorlagen gespeichert.',
    list: 'Gespeicherte Vorlagen',
    apply: 'Anwenden',
    rename: 'Umbenennen',
    renameLabel: 'Neuer Name für {name}',
    renameSave: 'Namen speichern',
    cancel: 'Abbrechen',
    remove: 'Löschen',
    hasLogo: 'mit Logo',
    export: 'Vorlagen exportieren',
    import: 'Vorlagen importieren',
    importLabel: 'Vorlagen-Datei',
    importHint: 'Eine Datei aus dem Export. Bis zu {size} MB.',
    stored:
      'Ein Logo wird als Bilddaten in diesem Browser gespeichert, höchstens {side} mal {side} Pixel. Es bleiben höchstens {max} Vorlagen. Das Löschen einer Vorlage entfernt ihre Daten sofort.',
    saved: 'Gespeichert als {name}.',
    applied: '{name} angewendet.',
    renamed: 'Umbenannt in {name}.',
    removed: '{name} gelöscht.',
    imported: '{added} Vorlagen importiert, {skipped} übersprungen.',
    importedOne: '1 Vorlage importiert, {skipped} übersprungen.',
    exported: '{count} Vorlagen exportiert.',
    exportedOne: '1 Vorlage exportiert.',
    logoSkipped: 'Das Logo wurde nicht angewendet: Ein SEPA-Code bleibt ohne Logo.',
    error: {
      full: 'Der Browser hat dafür keinen Platz mehr. Löschen Sie eine Vorlage und versuchen Sie es erneut.',
      limit: 'Es bleiben höchstens {max} Vorlagen. Löschen Sie zuerst eine.',
      name: 'Geben Sie einen Namen mit 1 bis {max} Zeichen ohne Zeilenumbruch ein.',
      format: 'Diese Datei ist kein Vorlagen-Export.',
      logo: 'Dieses Logo ist zu groß, um mit einer Vorlage gespeichert zu werden.',
      fileTooLarge: 'Die Datei ist größer als {size} MB.',
      missing: 'Diese Vorlage gibt es nicht mehr.',
      unavailable: 'Dieser Browser erlaubt für diese Seite kein Speichern von Daten.',
    },
  },
  batch: {
    title: 'Viele Codes aus einer CSV-Datei',
    intro:
      'Wählen Sie eine CSV-Datei mit einer Zeile je Code. Die erste Zeile benennt die Spalten. Die Datei wird in diesem Browser gelesen und nirgendwohin gesendet. Die Codes nutzen Farben, Form und Logo von oben.',
    bound:
      'Eine Datei darf höchstens {max} Zeilen und {size} KB haben. Darüber wird nichts erzeugt. Teilen Sie die Datei auf oder nutzen Sie die API.',
    file: 'CSV-Datei',
    fileHint: 'Durch Komma, Semikolon oder Tabulator getrennt, als Text.',
    read: '{name}: {rows} Zeilen, getrennt durch {delimiter}.',
    comma: 'ein Komma',
    semicolon: 'ein Semikolon',
    tab: 'einen Tabulator',
    mappingTitle: 'Spalten',
    columnText: 'Spalte mit dem Text',
    columnLabel: 'Spalte mit der Beschriftung',
    labelHint: 'Steht auf dem Bogen unter dem Code und im Dateinamen im Archiv.',
    noColumn: 'Keine',
    keep: 'Der Wert aus dem Formular oben',
    column: 'Spalte {number}: {name}',
    unnamed: 'ohne Namen',
    previewTitle: 'Vorschau',
    previewSummary: '{ready} von {rows} Zeilen lassen sich kodieren. Noch wird nichts erzeugt.',
    previewLine: 'Zeile',
    previewLabel: 'Beschriftung',
    previewContent: 'Inhalt',
    previewCaption: 'Die ersten Zeilen, wie sie kodiert werden',
    problemsTitle: 'Zeilen, die sich nicht kodieren lassen',
    problemLine: 'Zeile {line}: {problem}',
    more: 'und {count} weitere',
    outputTitle: 'Ausgabe',
    output: 'Format',
    archive: 'Archiv aus einzelnen PNG-Dateien (ZIP)',
    sheet: 'Druckbogen (PDF) mit Schnittmarken',
    page: 'Seitengröße',
    codeSize: 'Codegröße in Millimetern',
    codeSizeHint:
      'Von {min} bis {max}. Eine Beschriftung fügt unter dem Code einen Streifen hinzu.',
    start: '{count} Codes erzeugen',
    cancel: 'Abbrechen',
    progress: 'Code {done} von {total}',
    cancelled: 'Der Lauf wurde abgebrochen. Nichts wurde behalten.',
    resultSummary: '{made} Codes erzeugt, {failed} Zeilen fehlgeschlagen.',
    resultNone: 'Es konnte kein Code erzeugt werden.',
    download: '{name} herunterladen',
    failedTitle: 'Fehlgeschlagene Zeilen',
    adjustedTitle: 'Zeilen, deren Stil für die Lesbarkeit angepasst wurde',
    error: {
      fileTooLarge: 'Die Datei ist größer als {size} KB.',
      binary: 'Diese Datei ist keine Textdatei.',
      notUtf8:
        'Diese Datei ist kein UTF-8-Text, Umlaute und andere Sonderzeichen wären falsch. Speichern Sie sie im Tabellenprogramm als „CSV UTF-8“ und wählen Sie sie erneut.',
      empty: 'Die Datei hat keine Zeilen.',
      tooManyRows:
        'Die Datei hat {rows} Zeilen, höchstens {max} werden genommen. Es wurde nichts erzeugt. Teilen Sie die Datei auf oder nutzen Sie die API.',
      rowTooLong: 'Zeile {line} ist länger als {max} Zeichen.',
      tooManyColumns: 'Die Datei hat mehr als {max} Spalten.',
      unterminatedQuote: 'Das in Zeile {line} geöffnete Anführungszeichen wird nie geschlossen.',
      codeSize: 'Geben Sie eine ganze Zahl von {min} bis {max} ein.',
      outputTooLarge:
        'Die Codes brauchen mehr als {size} MiB. Nutzen Sie weniger Zeilen oder eine kleinere Codegröße.',
      failed: 'Der Lauf ist fehlgeschlagen. Nichts wurde behalten.',
    },
  },
  page: {
    address:
      'Die Adresse dieser Seite trägt den Text, die Farben und die Form sowie Ihre Eingaben in einem geführten Formular. Wer die Adresse kopiert, teilt genau das. Sie ist nur so privat wie der Ort, an den Sie sie einfügen. Ein Logo, das Sie hinzufügen, bleibt in diesem Browser und steht nie in der Adresse.',
  },
  switched: {
    dropped: 'Nicht übernommen aus {from}: {fields}. Es kehrt zurück, wenn Sie zurückwechseln.',
  },
}

export const messages: Record<string, MessageTree> = {
  en: { qarr: en },
  de: { qarr: de },
}

type Named = Record<string, string | number>

function english(key: string, named?: Named): string {
  let node: string | MessageTree | undefined = en
  for (const part of key.split('.')) {
    node = typeof node === 'object' ? node[part] : undefined
  }
  if (typeof node !== 'string') return key
  return node.replace(/\{(\w+)\}/g, (match, name: string) =>
    named && name in named ? String(named[name]) : match,
  )
}

/**
 * The page's own texts. With the language layer installed they follow its
 * language; without one, as in a test that mounts a single component, they
 * are English, the way govue's own components answer.
 */
export function useQarrText(): { t: (key: string, named?: Named) => string; locale: () => string } {
  const state = inject(languageKey, null)
  return {
    t: (key, named) => (state ? state.t(`qarr.${key}`, named) : english(key, named)),
    locale: () => state?.locale.value ?? 'en',
  }
}
