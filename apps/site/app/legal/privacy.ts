// Content, all rights reserved. See NOTICE.

// The own sections of the privacy page: what qarr handles beyond the shared blocks of the UI
// library. The German text is the binding one. Change it with the data the site or the API handles.
// It is not in the locale files, because it addresses the reader formally, as the shared blocks do.

import type { LocaleCode } from '../../shared/settings'

interface Section {
  heading: string
  paragraphs: string[]
}

export interface PrivacyText {
  /** What happens with the entries of the generator. */
  generator: Section
  /** What qarr adds to the shared block on the local and the session storage. */
  storage: string[]
  /** What the API does with a call. */
  api: Section
}

export const privacyText: Record<LocaleCode, PrivacyText> = {
  'de-DE': {
    generator: {
      heading: 'Eingaben im QR-Code-Generator',
      paragraphs: [
        'Der Inhalt eines QR-Codes wird in Ihrem Browser berechnet und gezeichnet. Er wird nicht an unseren Server gesendet. Auch ein Logo, das Sie hinzufügen, bleibt in Ihrem Browser.',
        'Die Adresse der Seite enthält den Inhalt, die Farben und die Form des Codes in dem Teil nach dem #. Ihr Browser sendet diesen Teil nicht an einen Server. Er steht aber im Verlauf Ihres Browsers und in jeder Adresse, die Sie kopieren. Wer die Adresse hat, kann die Angaben lesen. Ein Logo steht nie in der Adresse.',
        'Das gilt auch für die geführten Formulare für WLAN, Kontakt, Termin, Telefonnummer und SEPA-Überweisung. Was Sie dort eingeben, etwa ein WLAN-Passwort oder eine IBAN, setzt Ihr Browser zum Text des Codes zusammen. Die Angaben stehen im Klartext in der Adresse nach dem #.',
        'Auch viele Codes aus einer CSV-Datei erzeugt Ihr Browser. Die Datei wird dort gelesen, nicht an unseren Server gesendet und nicht gespeichert. Das Ergebnis speichert Ihr Browser als Datei auf Ihrem Gerät, wenn Sie es herunterladen.',
      ],
    },
    storage: [
      'Wenn Sie eine Vorlage speichern, legt Ihr Browser ihren Namen, die Farben und die Form im lokalen Speicher unter dem Schlüssel „qarr.templates“ ab. Ein Logo der Vorlage steht als Bilddaten, höchstens 256 mal 256 Pixel groß, unter einem Schlüssel, der mit „qarr.template-logo.“ beginnt. Vorlagen werden nicht an unseren Server gesendet. Sie löschen eine Vorlage mit der Schaltfläche „Entfernen“ und alle Vorlagen, indem Sie die Website-Daten in den Einstellungen Ihres Browsers löschen.',
      'Mit „Vorlagen exportieren“ speichert Ihr Browser eine Datei mit den Vorlagen und ihren Logos auf Ihrem Gerät. Eine Datei, die Sie importieren, liest Ihr Browser. Sie wird nicht an unseren Server gesendet.',
      'Die Adressen unter dem Schlüssel „vue-router:scroll“ können den Teil nach dem # und damit den Inhalt eines Codes enthalten.',
    ],
    api: {
      heading: 'Programmierschnittstelle (API)',
      paragraphs: [
        'Diese Website ruft die API von qarr nicht auf. Wenn Sie die API oder ihren MCP-Endpunkt selbst aufrufen, verarbeitet unser Server den Inhalt Ihrer Anfrage, um den Code zu zeichnen. Der Inhalt wird nicht gespeichert und nicht protokolliert.',
        'Zu jedem Aufruf schreibt die API eine Protokollzeile mit Zeitpunkt, Anfragemethode, Schnittstelle, HTTP-Statuscode, Bearbeitungsdauer und einer Anfrage-Kennung. Bei einem Aufruf eines MCP-Werkzeugs kommen der Name des Zugangstokens, das Werkzeug und das Ergebnis des Aufrufs (Erfolg oder Art des Fehlers) hinzu. Ihre IP-Adresse steht nicht in diesem Protokoll.',
        'Fehlt bei einem Aufruf ein gültiger Schlüssel oder ein gültiges Zugangstoken, hält die API Ihre IP-Adresse etwa eine Minute nach dem letzten Fehlversuch im Arbeitsspeicher, um die Zahl der Fehlversuche zu begrenzen.',
      ],
    },
  },
  'en-US': {
    generator: {
      heading: 'Entries in the QR code generator',
      paragraphs: [
        'The content of a QR code is computed and drawn in your browser. It is not sent to our server. A logo you add also stays in your browser.',
        'The address of the page holds the content, the colors and the shape of the code in the part after the #. Your browser does not send this part to a server. It is, however, in the history of your browser and in every address you copy. Anyone who has the address can read the entries. A logo is never in the address.',
        'This also applies to the guided forms for WiFi, contact, appointment, telephone number and SEPA transfer. Your browser puts what you enter there, such as a WiFi password or an IBAN, together into the text of the code. The entries are in plain text in the address after the #.',
        'Your browser also makes many codes from a CSV file. The file is read there, not sent to our server and not stored. Your browser saves the result as a file on your device when you download it.',
      ],
    },
    storage: [
      'If you save a template, your browser stores its name, colors and shape in the local storage under the key "qarr.templates". A logo of the template is stored as image data, at most 256 by 256 pixels, under a key that starts with "qarr.template-logo.". Templates are not sent to our server. You delete one template with the button "Remove", and all templates by deleting the website data in the settings of your browser.',
      'With "Export templates" your browser saves a file with the templates and their logos on your device. A file you import is read by your browser. It is not sent to our server.',
      'The addresses under the key "vue-router:scroll" can contain the part after the # and with it the content of a code.',
    ],
    api: {
      heading: 'Programming interface (API)',
      paragraphs: [
        'This website does not call the API of qarr. If you call the API or its MCP endpoint yourself, our server processes the content of your request to draw the code. The content is not stored and not logged.',
        'For each call the API writes a log line with the time, the request method, the interface, the HTTP status code, the processing time and a request ID. For a call of an MCP tool, the name of the access token, the tool and the outcome of the call (success or the kind of error) are added. Your IP address is not in this log.',
        'If a call has no valid key or access token, the API keeps your IP address in memory for about a minute after the last failed attempt, to limit the number of failed attempts.',
      ],
    },
  },
}
