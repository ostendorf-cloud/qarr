<script setup lang="ts">
// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { GovueFooter, GovueLegalPage, legalPath, useLanguage } from '@ostendorf-cloud/govue'

import { useOperator } from '../operator'
import OperatorAddress from './OperatorAddress.vue'
import OperatorContact from './OperatorContact.vue'
import OperatorLine from './OperatorLine'

// The controller is no part of this file: the deployment supplies it and the
// server writes it into the page, see operator.ts. The prerender writes
// tokens, the server fills them at start, and the browser renders the values.
//
// The privacy statement of qarr, in the govue page shell. The structure and
// the wording follow the ostendorf.tech privacy statement, which the owner
// declared the template of all his sites. A passage stays where qarr does the
// same thing and is dropped or rewritten where it does not: qarr has no
// application access log, no rate limiting, no contact file, no cookie and
// no links to social media. What the code and this repository back is
// pinned in legal.test.ts. What the code cannot show is the owner's promise
// and is marked as such in the pull request that introduced this text: the
// own hardware in Germany, the retention periods, the legal basis, the log
// fields of the ingress, TLS at the ingress and Umami being on. Both
// languages say the same.

const { locale } = useLanguage()
const operator = useOperator()
</script>

<template>
  <GovueLegalPage page="privacy">
    <div v-if="locale === 'de'" class="flex flex-col gap-6 text-text">
      <p class="text-text-muted">Rechtlich verbindlich ist die deutsche Fassung.</p>

      <p class="text-text-muted">
        Kurz vorab: Diese Website setzt kein Cookie und zeigt deshalb kein Cookie-Banner. Was Sie in
        einen QR-Code eingeben, berechnet Ihr Browser selbst. Es wird nicht an unseren Server
        gesendet. Wenn Sie die Sprache wechseln oder eine Vorlage speichern, speichert Ihr Browser
        das in seinem lokalen Speicher auf Ihrem Gerät. Ihr Browser lädt keine Dienste von
        Drittanbietern und alle Inhalte ausschließlich von unserem eigenen Server. Wir setzen keine
        Werbedienste ein. Seitenaufrufe zählt unser Server mit unserem eigenen Umami, das wir auf
        eigener Hardware in Deutschland betreiben, ohne Skript in Ihrem Browser (siehe
        „Besucherstatistik mit Umami“).
      </p>

      <section class="flex flex-col gap-4">
        <h2 class="text-xl font-semibold">1. Datenschutz auf einen Blick</h2>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">Allgemeine Hinweise</h3>
          <p>
            Die folgenden Hinweise geben einen einfachen Überblick darüber, was mit Ihren
            personenbezogenen Daten passiert, wenn Sie diese Website besuchen. Personenbezogene
            Daten sind alle Daten, mit denen Sie persönlich identifiziert werden können.
            Ausführliche Informationen zum Thema Datenschutz entnehmen Sie unserer unter diesem Text
            aufgeführten Datenschutzerklärung.
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">Datenerfassung auf dieser Website</h3>

          <h4 class="font-semibold">
            Wer ist verantwortlich für die Datenerfassung auf dieser Website?
          </h4>
          <p>
            Die Datenverarbeitung auf dieser Website erfolgt durch den Websitebetreiber. Dessen
            Kontaktdaten können Sie dem Abschnitt „Hinweis zur verantwortlichen Stelle“ in dieser
            Datenschutzerklärung entnehmen.
          </p>

          <h4 class="font-semibold">Wie erfassen wir Ihre Daten?</h4>
          <p>
            Ihre Daten werden zum einen dadurch erhoben, dass Sie uns diese mitteilen. Hierbei kann
            es sich z. B. um Daten handeln, die Sie uns per E-Mail senden.
          </p>
          <p>
            Andere Daten werden automatisch beim Besuch der Website durch unsere IT-Systeme erfasst.
            Das sind vor allem technische Daten (z. B. Internetbrowser, Betriebssystem oder Uhrzeit
            des Seitenaufrufs). Die Erfassung dieser Daten erfolgt automatisch, sobald Sie diese
            Website betreten.
          </p>
          <p>
            Was Sie in den QR-Code-Generator eingeben, erfassen wir nicht. Der Inhalt eines Codes
            wird in Ihrem Browser berechnet und gezeichnet (siehe „Eingaben im QR-Code-Generator“).
          </p>

          <h4 class="font-semibold">Wofür nutzen wir Ihre Daten?</h4>
          <p>
            Ein Teil der Daten wird erhoben, um eine fehlerfreie Bereitstellung der Website zu
            gewährleisten. Aus den Seitenaufrufen erstellen wir außerdem eine pseudonyme
            Besucherstatistik (siehe „Besucherstatistik mit Umami“).
          </p>

          <h4 class="font-semibold">Welche Rechte haben Sie bezüglich Ihrer Daten?</h4>
          <p>
            Sie haben jederzeit das Recht, unentgeltlich Auskunft über Herkunft, Empfänger und Zweck
            Ihrer gespeicherten personenbezogenen Daten zu erhalten. Sie haben außerdem ein Recht,
            die Berichtigung oder Löschung dieser Daten zu verlangen. Wenn Sie eine Einwilligung zur
            Datenverarbeitung erteilt haben, können Sie diese Einwilligung jederzeit für die Zukunft
            widerrufen. Außerdem haben Sie das Recht, unter bestimmten Umständen die Einschränkung
            der Verarbeitung Ihrer personenbezogenen Daten zu verlangen. Des Weiteren steht Ihnen
            ein Beschwerderecht bei der zuständigen Aufsichtsbehörde zu.
          </p>
          <p>
            Hierzu sowie zu weiteren Fragen zum Thema Datenschutz können Sie sich jederzeit an uns
            wenden.
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">Analyse-Tools und Tools von Drittanbietern</h3>
          <p>
            Beim Besuch dieser Website werden die aufgerufenen Seiten statistisch ausgewertet. Das
            geschieht mit der Open-Source-Software Umami, die wir selbst auf eigener Hardware in
            Deutschland betreiben; es werden dafür keine Cookies gesetzt, kein Skript in Ihrem
            Browser ausgeführt und keine Daten an Dritte übermittelt. Werbedienste und Tools von
            Drittanbietern setzen wir nicht ein. Details finden Sie im Abschnitt „Besucherstatistik
            mit Umami“.
          </p>
        </div>
      </section>

      <section class="flex flex-col gap-4">
        <h2 class="text-xl font-semibold">2. Hosting</h2>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">Hosting auf eigener Hardware</h3>
          <p>
            Wir hosten die Inhalte unserer Website selbst. Die Website wird auf eigener Hardware in
            Deutschland betrieben. Einen Hosting-Anbieter und einen Auftragsverarbeiter für das
            Hosting gibt es nicht; die beim Besuch der Website anfallenden Daten (siehe
            „Server-Log-Dateien“) werden auf dieser Hardware verarbeitet.
          </p>
          <p>
            Der Betrieb erfolgt auf Grundlage von Art. 6 Abs. 1 lit. f DSGVO. Wir haben ein
            berechtigtes Interesse an einer möglichst zuverlässigen und datensparsamen Darstellung
            unserer Website.
          </p>
        </div>
      </section>

      <section class="flex flex-col gap-4">
        <h2 class="text-xl font-semibold">3. Allgemeine Hinweise und Pflichtinformationen</h2>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">Datenschutz</h3>
          <p>
            Die Betreiber dieser Seiten nehmen den Schutz Ihrer persönlichen Daten sehr ernst. Wir
            behandeln Ihre personenbezogenen Daten vertraulich und entsprechend den gesetzlichen
            Datenschutzvorschriften sowie dieser Datenschutzerklärung.
          </p>
          <p>
            Wenn Sie diese Website benutzen, werden verschiedene personenbezogene Daten erhoben.
            Personenbezogene Daten sind Daten, mit denen Sie persönlich identifiziert werden können.
            Die vorliegende Datenschutzerklärung erläutert, welche Daten wir erheben und wofür wir
            sie nutzen. Sie erläutert auch, wie und zu welchem Zweck das geschieht.
          </p>
          <p>
            Wir weisen darauf hin, dass die Datenübertragung im Internet (z. B. bei der
            Kommunikation per E-Mail) Sicherheitslücken aufweisen kann. Ein lückenloser Schutz der
            Daten vor dem Zugriff durch Dritte ist nicht möglich.
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 id="responsible" class="text-lg font-semibold">
            Hinweis zur verantwortlichen Stelle
          </h3>
          <p>Die verantwortliche Stelle für die Datenverarbeitung auf dieser Website ist:</p>
          <template v-if="operator">
            <OperatorAddress :operator="operator" />
            <OperatorContact :operator="operator" locale="de" />
            <OperatorLine field="dataProtection" :operator="operator"
              ><p>Datenschutz: {{ operator.dataProtection }}</p></OperatorLine
            >
          </template>
          <p>
            Verantwortliche Stelle ist die natürliche oder juristische Person, die allein oder
            gemeinsam mit anderen über die Zwecke und Mittel der Verarbeitung von personenbezogenen
            Daten (z. B. Namen, E-Mail-Adressen o. Ä.) entscheidet.
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">Speicherdauer</h3>
          <p>
            Soweit innerhalb dieser Datenschutzerklärung keine speziellere Speicherdauer genannt
            wurde, verbleiben Ihre personenbezogenen Daten bei uns, bis der Zweck für die
            Datenverarbeitung entfällt. Wenn Sie ein berechtigtes Löschersuchen geltend machen oder
            eine Einwilligung zur Datenverarbeitung widerrufen, werden Ihre Daten gelöscht, sofern
            wir keine anderen rechtlich zulässigen Gründe für die Speicherung Ihrer
            personenbezogenen Daten haben (z. B. steuer- oder handelsrechtliche
            Aufbewahrungsfristen); im letztgenannten Fall erfolgt die Löschung nach Fortfall dieser
            Gründe.
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">
            Allgemeine Hinweise zu den Rechtsgrundlagen der Datenverarbeitung auf dieser Website
          </h3>
          <p>
            Sofern Sie in die Datenverarbeitung eingewilligt haben, verarbeiten wir Ihre
            personenbezogenen Daten auf Grundlage von Art. 6 Abs. 1 lit. a DSGVO bzw. Art. 9 Abs. 2
            lit. a DSGVO, sofern besondere Datenkategorien nach Art. 9 Abs. 1 DSGVO verarbeitet
            werden. Im Falle einer ausdrücklichen Einwilligung in die Übertragung personenbezogener
            Daten in Drittstaaten erfolgt die Datenverarbeitung außerdem auf Grundlage von Art. 49
            Abs. 1 lit. a DSGVO. Sofern Sie in die Speicherung von Cookies oder in den Zugriff auf
            Informationen in Ihr Endgerät (z. B. via Device-Fingerprinting) eingewilligt haben,
            erfolgt die Datenverarbeitung zusätzlich auf Grundlage von § 25 Abs. 1 TDDDG. Die
            Einwilligung ist jederzeit widerrufbar. Sind Ihre Daten zur Vertragserfüllung oder zur
            Durchführung vorvertraglicher Maßnahmen erforderlich, verarbeiten wir Ihre Daten auf
            Grundlage des Art. 6 Abs. 1 lit. b DSGVO. Des Weiteren verarbeiten wir Ihre Daten,
            sofern diese zur Erfüllung einer rechtlichen Verpflichtung erforderlich sind auf
            Grundlage von Art. 6 Abs. 1 lit. c DSGVO. Die Datenverarbeitung kann ferner auf
            Grundlage unseres berechtigten Interesses nach Art. 6 Abs. 1 lit. f DSGVO erfolgen. Über
            die jeweils im Einzelfall einschlägigen Rechtsgrundlagen wird in den folgenden Absätzen
            dieser Datenschutzerklärung informiert.
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">Empfänger von personenbezogenen Daten</h3>
          <p>
            Im Rahmen unserer Geschäftstätigkeit arbeiten wir mit verschiedenen externen Stellen
            zusammen. Dabei ist teilweise auch eine Übermittlung von personenbezogenen Daten an
            diese externen Stellen erforderlich. Wir geben personenbezogene Daten nur dann an
            externe Stellen weiter, wenn dies im Rahmen einer Vertragserfüllung erforderlich ist,
            wenn wir gesetzlich hierzu verpflichtet sind (z. B. Weitergabe von Daten an
            Steuerbehörden), wenn wir ein berechtigtes Interesse nach Art. 6 Abs. 1 lit. f DSGVO an
            der Weitergabe haben oder wenn eine sonstige Rechtsgrundlage die Datenweitergabe
            erlaubt. Beim Einsatz von Auftragsverarbeitern geben wir personenbezogene Daten unserer
            Kunden nur auf Grundlage eines gültigen Vertrags über Auftragsverarbeitung weiter. Im
            Falle einer gemeinsamen Verarbeitung wird ein Vertrag über gemeinsame Verarbeitung
            geschlossen.
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">Widerruf Ihrer Einwilligung zur Datenverarbeitung</h3>
          <p>
            Viele Datenverarbeitungsvorgänge sind nur mit Ihrer ausdrücklichen Einwilligung möglich.
            Sie können eine bereits erteilte Einwilligung jederzeit widerrufen. Die Rechtmäßigkeit
            der bis zum Widerruf erfolgten Datenverarbeitung bleibt vom Widerruf unberührt.
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">
            Widerspruchsrecht gegen die Datenerhebung in besonderen Fällen sowie gegen Direktwerbung
            (Art. 21 DSGVO)
          </h3>
          <p class="uppercase">
            Wenn die Datenverarbeitung auf Grundlage von Art. 6 Abs. 1 lit. e oder f DSGVO erfolgt,
            haben Sie jederzeit das Recht, aus Gründen, die sich aus Ihrer besonderen Situation
            ergeben, gegen die Verarbeitung Ihrer personenbezogenen Daten Widerspruch einzulegen;
            dies gilt auch für ein auf diese Bestimmungen gestütztes Profiling. Die jeweilige
            Rechtsgrundlage, auf denen eine Verarbeitung beruht, entnehmen Sie dieser
            Datenschutzerklärung. Wenn Sie Widerspruch einlegen, werden wir Ihre betroffenen
            personenbezogenen Daten nicht mehr verarbeiten, es sei denn, wir können zwingende
            schutzwürdige Gründe für die Verarbeitung nachweisen, die Ihre Interessen, Rechte und
            Freiheiten überwiegen oder die Verarbeitung dient der Geltendmachung, Ausübung oder
            Verteidigung von Rechtsansprüchen (Widerspruch nach Art. 21 Abs. 1 DSGVO).
          </p>
          <p class="uppercase">
            Werden Ihre personenbezogenen Daten verarbeitet, um Direktwerbung zu betreiben, so haben
            Sie das Recht, jederzeit Widerspruch gegen die Verarbeitung Sie betreffender
            personenbezogenen Daten zum Zwecke derartiger Werbung einzulegen; dies gilt auch für das
            Profiling, soweit es mit solcher Direktwerbung in Verbindung steht. Wenn Sie
            widersprechen, werden Ihre personenbezogenen Daten anschließend nicht mehr zum Zwecke
            der Direktwerbung verwendet (Widerspruch nach Art. 21 Abs. 2 DSGVO).
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">
            Beschwerderecht bei der zuständigen Aufsichtsbehörde
          </h3>
          <p>
            Im Falle von Verstößen gegen die DSGVO steht den Betroffenen ein Beschwerderecht bei
            einer Aufsichtsbehörde, insbesondere in dem Mitgliedstaat ihres gewöhnlichen
            Aufenthalts, ihres Arbeitsplatzes oder des Orts des mutmaßlichen Verstoßes zu. Das
            Beschwerderecht besteht unbeschadet anderweitiger verwaltungsrechtlicher oder
            gerichtlicher Rechtsbehelfe.
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">Recht auf Datenübertragbarkeit</h3>
          <p>
            Sie haben das Recht, Daten, die wir auf Grundlage Ihrer Einwilligung oder in Erfüllung
            eines Vertrags automatisiert verarbeiten, an sich oder an einen Dritten in einem
            gängigen, maschinenlesbaren Format aushändigen zu lassen. Sofern Sie die direkte
            Übertragung der Daten an einen anderen Verantwortlichen verlangen, erfolgt dies nur,
            soweit es technisch machbar ist.
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">Auskunft, Berichtigung und Löschung</h3>
          <p>
            Sie haben im Rahmen der geltenden gesetzlichen Bestimmungen jederzeit das Recht auf
            unentgeltliche Auskunft über Ihre gespeicherten personenbezogenen Daten, deren Herkunft
            und Empfänger und den Zweck der Datenverarbeitung und ggf. ein Recht auf Berichtigung
            oder Löschung dieser Daten. Hierzu sowie zu weiteren Fragen zum Thema personenbezogene
            Daten können Sie sich jederzeit an uns wenden.
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">Recht auf Einschränkung der Verarbeitung</h3>
          <p>
            Sie haben das Recht, die Einschränkung der Verarbeitung Ihrer personenbezogenen Daten zu
            verlangen. Hierzu können Sie sich jederzeit an uns wenden. Das Recht auf Einschränkung
            der Verarbeitung besteht in folgenden Fällen:
          </p>
          <ul class="flex list-disc flex-col gap-2 pl-6">
            <li>
              Wenn Sie die Richtigkeit Ihrer bei uns gespeicherten personenbezogenen Daten
              bestreiten, benötigen wir in der Regel Zeit, um dies zu überprüfen. Für die Dauer der
              Prüfung haben Sie das Recht, die Einschränkung der Verarbeitung Ihrer
              personenbezogenen Daten zu verlangen.
            </li>
            <li>
              Wenn die Verarbeitung Ihrer personenbezogenen Daten unrechtmäßig geschah/geschieht,
              können Sie statt der Löschung die Einschränkung der Datenverarbeitung verlangen.
            </li>
            <li>
              Wenn wir Ihre personenbezogenen Daten nicht mehr benötigen, Sie sie jedoch zur
              Ausübung, Verteidigung oder Geltendmachung von Rechtsansprüchen benötigen, haben Sie
              das Recht, statt der Löschung die Einschränkung der Verarbeitung Ihrer
              personenbezogenen Daten zu verlangen.
            </li>
            <li>
              Wenn Sie einen Widerspruch nach Art. 21 Abs. 1 DSGVO eingelegt haben, muss eine
              Abwägung zwischen Ihren und unseren Interessen vorgenommen werden. Solange noch nicht
              feststeht, wessen Interessen überwiegen, haben Sie das Recht, die Einschränkung der
              Verarbeitung Ihrer personenbezogenen Daten zu verlangen.
            </li>
          </ul>
          <p>
            Wenn Sie die Verarbeitung Ihrer personenbezogenen Daten eingeschränkt haben, dürfen
            diese Daten – von ihrer Speicherung abgesehen – nur mit Ihrer Einwilligung oder zur
            Geltendmachung, Ausübung oder Verteidigung von Rechtsansprüchen oder zum Schutz der
            Rechte einer anderen natürlichen oder juristischen Person oder aus Gründen eines
            wichtigen öffentlichen Interesses der Europäischen Union oder eines Mitgliedstaats
            verarbeitet werden.
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">SSL- bzw. TLS-Verschlüsselung</h3>
          <p>
            Diese Seite nutzt aus Sicherheitsgründen und zum Schutz der Übertragung, etwa der
            Anfragen Ihres Browsers an uns, eine SSL- bzw. TLS-Verschlüsselung. Eine verschlüsselte
            Verbindung erkennen Sie daran, dass die Adresszeile des Browsers von „http://“ auf
            „https://“ wechselt und an dem Schloss-Symbol in Ihrer Browserzeile.
          </p>
          <p>
            Wenn die SSL- bzw. TLS-Verschlüsselung aktiviert ist, können die Daten, die Sie an uns
            übermitteln, nicht von Dritten mitgelesen werden.
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">Widerspruch gegen Werbe-E-Mails</h3>
          <p>
            Der Nutzung von im Rahmen der Impressumspflicht veröffentlichten Kontaktdaten zur
            Übersendung von nicht ausdrücklich angeforderter Werbung und Informationsmaterialien
            wird hiermit widersprochen. Die Betreiber der Seiten behalten sich ausdrücklich
            rechtliche Schritte im Falle der unverlangten Zusendung von Werbeinformationen, etwa
            durch Spam-E-Mails, vor.
          </p>
        </div>
      </section>

      <section class="flex flex-col gap-4">
        <h2 class="text-xl font-semibold">4. Datenerfassung auf dieser Website</h2>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">Eingaben im QR-Code-Generator</h3>
          <p>
            Der Inhalt eines QR-Codes wird in Ihrem Browser berechnet und gezeichnet. Er wird nicht
            an den Server gesendet. Die Seite fragt dafür keinen Server an.
          </p>
          <p>
            Die Seite fragt ihren eigenen Server nur nach der Liste der Logos, die er anbietet, und
            nach einem Logo, das Sie aus dieser Liste wählen. Diese Anfragen enthalten weder Ihren
            Text noch Ihre Farben oder ein Logo von Ihnen. Ein Logo von Ihrem Gerät wird nie
            gesendet. Der Server liest die angebotenen Logos aus einem Ordner oder aus einem
            S3-kompatiblen Speicher, den der Betreiber einrichtet. Dorthin gelangt nur der Dateiname
            eines Logos aus der Liste, keine Angabe von Ihnen. Die Anfragen an unseren Server
            erscheinen wie jeder Seitenaufruf in den Log-Dateien (siehe „Server-Log-Dateien“).
          </p>
          <p>
            Die Adresse der Seite trägt Text, Farben und Form des Codes in dem Teil nach dem #. Ein
            Browser sendet diesen Teil nie an einen Server. Er bleibt in Ihrem Browser, auch im
            Verlauf. Die Adresse ist nur so privat wie der Ort, an den Sie sie einfügen. Ein Logo,
            das Sie hinzufügen, bleibt in diesem Browser und steht nie in der Adresse.
          </p>
          <p>
            Das gilt auch für die geführten Formulare für WLAN, Kontakt, Termin, Telefonnummer und
            SEPA-Überweisung. Was Sie dort eingeben, etwa ein WLAN-Passwort oder eine IBAN, wird im
            Browser zu dem Text des Codes zusammengesetzt. Es wird nicht an den Server gesendet. Die
            Angaben sind Teil der Adresse, im Klartext nach dem #. Eine kopierte Adresse und der
            Verlauf des Browsers enthalten sie daher. Wer die Adresse hat, kann sie lesen.
          </p>
          <p>
            Auch die Erzeugung vieler Codes aus einer CSV-Datei läuft in Ihrem Browser. Die Datei
            wird dort gelesen, nicht an den Server gesendet und nirgends gespeichert. Das Ergebnis,
            ein Archiv mit PNG-Dateien oder ein PDF-Bogen, schreibt die Seite als Datei auf Ihr
            Gerät. Diese Datei liegt dann in Ihrer Verantwortung.
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">Cookies</h3>
          <p>
            Diese Website setzt kein Cookie. Ihr Browser sendet bei Anfragen an diese Website nur
            ein Cookie mit, das er schon hat. Unser Server wertet bei Aufruf der Startadresse oder
            der Adressen des Impressums und der Datenschutzerklärung ohne Sprachangabe (/, /imprint
            und /privacy) die bevorzugte Sprache Ihres Browsers aus und ein Cookie mit dem Namen
            govue-language, falls Ihr Browser eines sendet. Er leitet Sie damit in die passende
            Sprache. Der Server speichert davon nichts und setzt dieses Cookie nie.
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">Lokaler Speicher (Sprache und Vorlagen)</h3>
          <p>
            Wenn Sie mit der Sprachauswahl die Sprache wechseln, speichert Ihr Browser den
            Sprachcode (de oder en) im lokalen Speicher (localStorage) auf Ihrem Gerät, unter dem
            Schlüssel govue-language. Diese Seiten lesen den Wert nicht aus. Die Sprache ergibt sich
            aus der Adresse. Der Sprachcode wird nicht an den Server gesendet. Sie können ihn in den
            Einstellungen Ihres Browsers löschen.
          </p>
          <p>
            Wenn Sie eine Vorlage speichern, legt die Seite im lokalen Speicher Ihres Browsers unter
            den Schlüsseln qarr.templates und qarr.template-logo.* den Namen, die Farben, die Form
            und ein Logo der Vorlage ab. Ein Logo wird dabei als Bilddaten gespeichert, höchstens
            256 mal 256 Pixel groß. Vorlagen werden nie an den Server gesendet und verlassen den
            Browser nicht. Sie löschen eine Vorlage mit der Schaltfläche Löschen in der Seite, alle
            Vorlagen mit dem Löschen der Website-Daten in den Einstellungen Ihres Browsers. Die
            Schaltfläche Vorlagen exportieren schreibt eine Datei auf Ihr Gerät. Diese Datei enthält
            die Vorlagen, auch die Logos. Sie liegt dann in Ihrer Verantwortung.
          </p>
          <p>
            Darüber hinaus speichern wir keine weiteren Informationen in Ihrem Endgerät und setzen
            kein Device-Fingerprinting im Browser ein.
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">Server-Log-Dateien</h3>
          <p>
            Unsere Anwendung (unser Webserver) schreibt kein Zugriffsprotokoll. Sie protokolliert
            weder Anfragen noch IP-Adressen noch Pfade. Sie schreibt Protokollzeilen zu Start,
            Beenden und Fehlern. Die Zeile zu einem Fehler bei einer Anfrage trägt eine zufällige,
            von unserem Server vergebene Anfrage-Kennung. Sie enthält weder die aufgerufene Adresse
            noch den Pfad. Die Meldung eines Netzwerkfehlers kann die Netzwerkadresse der
            Gegenstelle der Verbindung nennen; hinter dem vorgeschalteten Ingress ist das die
            Adresse des Ingress. Die Zeile zu einem Fehler beim Ausliefern eines Logos nennt den
            Namen dieses Logos.
          </p>
          <p>
            Dagegen erhebt und speichert der vorgeschaltete Ingress (der Reverse-Proxy, über den
            Ihre Anfrage zu unserer Anwendung gelangt) automatisch Informationen in einem eigenen
            Zugriffsprotokoll, die Ihr Browser an uns übermittelt. Dies sind:
          </p>
          <ul class="flex list-disc flex-col gap-2 pl-6">
            <li>IP-Adresse</li>
            <li>Datum und Uhrzeit der Serveranfrage</li>
            <li>
              Anfragezeile (aufgerufene Seite bzw. Datei mit etwaigen Parametern, Anfragemethode und
              Protokollversion)
            </li>
            <li>HTTP-Statuscode und übertragene Datenmenge</li>
            <li>Browsertyp und Browserversion sowie verwendetes Betriebssystem (User-Agent)</li>
            <li>Referrer URL, sofern Ihr Browser sie übermittelt</li>
          </ul>
          <p>
            Der Teil der Adresse nach dem # gehört nicht zur Anfragezeile. Ihr Browser sendet ihn
            nie, deshalb steht er in keinem Protokoll. Eine Zusammenführung dieser Daten mit anderen
            Datenquellen wird nicht vorgenommen.
          </p>
          <p>
            Die Erfassung dieser Daten erfolgt auf Grundlage von Art. 6 Abs. 1 lit. f DSGVO. Der
            Websitebetreiber hat ein berechtigtes Interesse an der technisch fehlerfreien
            Darstellung, der Sicherheit und der Optimierung seiner Website sowie an der Abwehr von
            Missbrauch – hierzu müssen die Server-Log-Files erfasst werden. Wir verarbeiten die
            Log-Daten, um den Betrieb der Website sicherzustellen, Fehler zu analysieren und
            Missbrauch abzuwehren. Dieses Interesse haben wir gegen Ihre Rechte und Interessen
            abgewogen; die Daten werden auf das dafür Erforderliche beschränkt.
          </p>
          <p>
            Beide Log-Dateien, die der Anwendung und das Zugriffsprotokoll des Ingress, werden nur
            für einen begrenzten Zeitraum aufbewahrt und spätestens nach 30 Tagen automatisch
            gelöscht. Die einzige Ausnahme von diesen 30 Tagen: Log-Dateien, deren weitere
            Aufbewahrung zu Beweiszwecken erforderlich ist, sind bis zur endgültigen Klärung des
            jeweiligen Vorfalls von der Löschung ausgenommen.
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 id="umami" class="text-lg font-semibold">Besucherstatistik mit Umami</h3>
          <p>
            Um zu verstehen, welche Inhalte unserer Website gelesen werden und wie Besucher zu uns
            finden, erstellen wir eine Besucherstatistik mit der Open-Source-Software Umami. Umami
            betreiben wir selbst auf eigener Hardware in Deutschland (siehe „Hosting auf eigener
            Hardware“). Unsere Website zählt Seitenaufrufe auf dem Server mit Umami; die Daten
            werden nicht an Dritte übermittelt.
          </p>
          <p>
            Umami läuft nicht in Ihrem Browser: Es wird kein Skript geladen, kein Cookie gesetzt und
            nichts auf Ihrem Endgerät gespeichert oder ausgelesen. Stattdessen meldet unser
            Webserver Aufrufe einer Seite an Umami, mit den Angaben, die Ihr Browser beim Aufruf
            ohnehin an uns übermittelt:
          </p>
          <ul class="flex list-disc flex-col gap-2 pl-6">
            <li>
              aufgerufene Seite als Routenmuster der Website, nicht als angefragter Pfad und ohne
              angehängte Parameter (ohne Seitentitel)
            </li>
            <li>
              Herkunft der Referrer URL (Protokoll, Domain und gegebenenfalls Port, ohne Pfad und
              Parameter), sofern Sie von einer anderen Website kommen und Ihr Browser sie
              übermittelt
            </li>
            <li>bevorzugte Sprache Ihres Browsers</li>
            <li>Browsertyp und Browserversion sowie verwendetes Betriebssystem (User-Agent)</li>
            <li>
              IP-Adresse, gekürzt auf das Netz /24 (IPv4) bzw. /48 (IPv6); die vollständige
              IP-Adresse erhält Umami nicht
            </li>
            <li>der Hostname dieser Website und die Kennung der Website bei Umami</li>
          </ul>
          <p>
            Was Sie in einen QR-Code eingeben, gehört nie dazu: Die Seite meldet nur ihr festes
            Routenmuster, zum Beispiel /de/privacy.
          </p>
          <p>
            Aus der gekürzten IP-Adresse ermittelt Umami Land, Region und Stadt. Aus gekürzter
            IP-Adresse, User-Agent, einem geheimen Schlüssel und dem laufenden Monat bildet Umami
            eine pseudonyme Kennung, um die Seitenaufrufe eines Besuchs zusammenzufassen; die
            Kennung wechselt jeden Monat. Die IP-Adresse und den vollständigen User-Agent speichert
            Umami nicht, sondern nur die daraus abgeleiteten Angaben (Land, Region, Stadt, Browser,
            Betriebssystem) zusammen mit der pseudonymen Kennung. Eine Zusammenführung mit anderen
            Daten oder eine Identifizierung einzelner Besucher findet nicht statt.
          </p>
          <p>
            Gezählt wird, nachdem eine HTML-Seite erfolgreich ausgeliefert wurde. Weiterleitungen,
            Fehlerseiten, die Sitemap, die Logo-Anfragen und Dateien wie Skripte und Bilder werden
            nicht gezählt. Nicht erfasst werden außerdem Aufrufe, bei denen Ihr Browser das Signal
            „Do Not Track“ (DNT) oder „Global Privacy Control“ (GPC) sendet, Aufrufe, die Ihr
            Browser nur vorab lädt, Aufrufe, die Ihr Browser als etwas anderes als einen
            Seitenaufruf kennzeichnet (zum Beispiel Abrufe durch ein Skript oder in einem
            eingebetteten Rahmen), Aufrufe durch Bots und Anfragen aus privaten Adressbereichen.
          </p>
          <p>
            Die Statistikdaten werden nach 14 Monaten automatisch gelöscht. In den Sicherungskopien
            der Datenbank bleiben sie danach noch bis zu 15 Tage erhalten.
          </p>
          <p>
            Die Verarbeitung erfolgt auf Grundlage von Art. 6 Abs. 1 lit. f DSGVO. Wir haben ein
            berechtigtes Interesse daran, die Nutzung unserer Website statistisch auszuwerten, um
            unser Angebot zu verbessern, ohne dabei Daten unserer Besucher an Dritte weiterzugeben.
            Wir zählen, um zu verstehen, wie die Website genutzt wird. Dieses Interesse haben wir
            gegen Ihre Rechte und Interessen abgewogen; die Daten werden auf das dafür Erforderliche
            beschränkt. Sie können der Verarbeitung jederzeit widersprechen, indem Sie in Ihrem
            Browser „Do Not Track“ oder „Global Privacy Control“ aktivieren, oder indem Sie uns
            kontaktieren.
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">Anfrage per E-Mail oder Telefon</h3>
          <p>
            Wenn Sie uns per E-Mail oder Telefon kontaktieren, wird Ihre Anfrage inklusive aller
            daraus hervorgehenden personenbezogenen Daten (Name, Telefonnummer, Anfrage) zum Zwecke
            der Bearbeitung Ihres Anliegens bei uns gespeichert und verarbeitet. Diese Daten geben
            wir nicht ohne Ihre Einwilligung weiter.
          </p>
          <p>
            Die Verarbeitung dieser Daten erfolgt auf Grundlage von Art. 6 Abs. 1 lit. b DSGVO,
            sofern Ihre Anfrage mit der Erfüllung eines Vertrags zusammenhängt oder zur Durchführung
            vorvertraglicher Maßnahmen erforderlich ist. In allen übrigen Fällen beruht die
            Verarbeitung auf unserem berechtigten Interesse an der effektiven Bearbeitung der an uns
            gerichteten Anfragen (Art. 6 Abs. 1 lit. f DSGVO) oder auf Ihrer Einwilligung (Art. 6
            Abs. 1 lit. a DSGVO) sofern diese abgefragt wurde; die Einwilligung ist jederzeit
            widerrufbar.
          </p>
          <p>
            Die von Ihnen an uns per Kontaktanfragen übersandten Daten verbleiben bei uns, bis Sie
            uns zur Löschung auffordern, Ihre Einwilligung zur Speicherung widerrufen oder der Zweck
            für die Datenspeicherung entfällt (z. B. nach abgeschlossener Bearbeitung Ihres
            Anliegens). Zwingende gesetzliche Bestimmungen – insbesondere gesetzliche
            Aufbewahrungsfristen – bleiben unberührt.
          </p>
        </div>
      </section>
    </div>

    <div v-else class="flex flex-col gap-6 text-text">
      <p class="text-text-muted">
        This English text is a convenience translation. The German version is the legally binding
        one.
        <a
          class="text-accent-text hover:underline"
          :href="legalPath('privacy', 'de')"
          lang="de"
          hreflang="de"
          >View the German version</a
        >
      </p>

      <p class="text-text-muted">
        A brief summary up front: this website sets no cookie and therefore shows no cookie banner.
        Your browser itself computes what you enter into a QR code. It is not sent to our server. If
        you change the language or save a template, your browser stores that in its local storage on
        your device. Your browser loads no third-party services and loads everything exclusively
        from our own server. We use no advertising services. Our server counts page views with our
        own Umami, which we operate on our own hardware in Germany, without any script running in
        your browser (see "Visitor statistics with Umami").
      </p>

      <section class="flex flex-col gap-4">
        <h2 class="text-xl font-semibold">1. Data protection at a glance</h2>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">General notes</h3>
          <p>
            The following notes give a simple overview of what happens to your personal data when
            you visit this website. Personal data is any data that can be used to identify you
            personally. For detailed information on data protection, please see our privacy policy
            set out below this text.
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">Data collection on this website</h3>

          <h4 class="font-semibold">Who is responsible for data collection on this website?</h4>
          <p>
            Data processing on this website is carried out by the website operator. You can find the
            operator's contact details in the section "Information about the controller" in this
            privacy policy.
          </p>

          <h4 class="font-semibold">How do we collect your data?</h4>
          <p>
            Your data is collected, firstly, through information you provide to us. This may, for
            example, be data you send us by email.
          </p>
          <p>
            Other data is collected automatically by our IT systems when you visit the website. This
            is mainly technical data (for example, your internet browser, operating system or the
            time of the page request). This data is collected automatically as soon as you access
            this website.
          </p>
          <p>
            We do not collect what you enter into the QR code generator. The content of a code is
            computed and drawn in your browser (see "Entries in the QR code generator").
          </p>

          <h4 class="font-semibold">What do we use your data for?</h4>
          <p>
            Part of the data is collected to ensure the website is provided without errors. We also
            use page views to compile pseudonymised visitor statistics (see "Visitor statistics with
            Umami").
          </p>

          <h4 class="font-semibold">What rights do you have regarding your data?</h4>
          <p>
            You have the right at any time to obtain information, free of charge, about the origin,
            recipients and purpose of your stored personal data. You also have the right to demand
            that this data be corrected or deleted. If you have given consent to data processing,
            you can withdraw that consent at any time for the future. You also have the right, under
            certain circumstances, to demand that the processing of your personal data be
            restricted. Furthermore, you have the right to lodge a complaint with the competent
            supervisory authority.
          </p>
          <p>
            You are welcome to contact us at any time regarding this and any further questions about
            data protection.
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">Analytics tools and third-party tools</h3>
          <p>
            When you visit this website, the pages accessed are evaluated statistically. This is
            done using the open-source software Umami, which we operate ourselves on our own
            hardware in Germany; no cookies are set for this purpose, no script runs in your
            browser, and no data is transmitted to third parties. We do not use advertising services
            or tools from third-party providers. Details can be found in the section "Visitor
            statistics with Umami".
          </p>
        </div>
      </section>

      <section class="flex flex-col gap-4">
        <h2 class="text-xl font-semibold">2. Hosting</h2>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">Hosting on our own hardware</h3>
          <p>
            We host the content of our website ourselves. The website is operated on our own
            hardware in Germany. There is no hosting provider and no processor for hosting; the data
            generated when the website is visited (see "Server log files") is processed on this
            hardware.
          </p>
          <p>
            This is carried out on the basis of Art. 6(1)(f) GDPR. We have a legitimate interest in
            presenting our website as reliably and economically, in terms of data, as possible.
          </p>
        </div>
      </section>

      <section class="flex flex-col gap-4">
        <h2 class="text-xl font-semibold">3. General notes and mandatory information</h2>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">Data protection</h3>
          <p>
            The operators of these pages take the protection of your personal data very seriously.
            We treat your personal data as confidential and in accordance with the statutory data
            protection regulations and this privacy policy.
          </p>
          <p>
            When you use this website, various personal data is collected. Personal data is any data
            that can be used to identify you personally. This privacy policy explains what data we
            collect and what we use it for. It also explains how and for what purpose this happens.
          </p>
          <p>
            We point out that data transmission over the internet (for example, when communicating
            by email) can have security gaps. Complete protection of data against access by third
            parties is not possible.
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 id="responsible" class="text-lg font-semibold">Information about the controller</h3>
          <p>The controller responsible for data processing on this website is:</p>
          <template v-if="operator">
            <OperatorAddress :operator="operator" />
            <OperatorContact :operator="operator" locale="en" />
            <OperatorLine field="dataProtection" :operator="operator"
              ><p>Data protection: {{ operator.dataProtection }}</p></OperatorLine
            >
          </template>
          <p>
            The controller is the natural or legal person who alone, or jointly with others,
            determines the purposes and means of the processing of personal data (such as names,
            email addresses, and the like).
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">Storage period</h3>
          <p>
            Unless a more specific storage period is stated within this privacy policy, your
            personal data will remain with us until the purpose for the data processing no longer
            applies. If you assert a legitimate request for deletion or withdraw your consent to
            data processing, your data will be deleted, unless we have other legally permissible
            grounds for storing your personal data (for example, retention periods under tax or
            commercial law); in the latter case, deletion will take place once those grounds cease
            to apply.
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">
            General notes on the legal grounds for data processing on this website
          </h3>
          <p>
            Where you have given consent to data processing, we process your personal data on the
            basis of Art. 6(1)(a) GDPR, or Art. 9(2)(a) GDPR where special categories of data under
            Art. 9(1) GDPR are processed. Where you have given explicit consent to the transfer of
            personal data to third countries, data processing is additionally carried out on the
            basis of Art. 49(1)(a) GDPR. Where you have consented to the storage of cookies or to
            access to information on your device (for example, via device fingerprinting), data
            processing is additionally carried out on the basis of Section 25(1) TDDDG (the German
            Telecommunications-Digital-Services-Data-Protection Act). Consent can be withdrawn at
            any time. Where your data is required for the performance of a contract or to carry out
            pre-contractual measures, we process your data on the basis of Art. 6(1)(b) GDPR. We
            further process your data where this is necessary to comply with a legal obligation, on
            the basis of Art. 6(1)(c) GDPR. Data processing may also be carried out on the basis of
            our legitimate interest under Art. 6(1)(f) GDPR. The legal grounds relevant in each
            individual case are set out in the following paragraphs of this privacy policy.
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">Recipients of personal data</h3>
          <p>
            In the course of our business activities, we work together with various external
            parties. This sometimes requires the transfer of personal data to these external
            parties. We only pass on personal data to external parties where this is necessary for
            the performance of a contract, where we are legally obliged to do so (for example,
            passing data to tax authorities), where we have a legitimate interest under Art. 6(1)(f)
            GDPR in doing so, or where some other legal basis permits the disclosure. Where we use
            processors, we only pass on our customers' personal data on the basis of a valid data
            processing agreement. In the case of joint processing, an agreement on joint
            controllership is concluded.
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">Withdrawing your consent to data processing</h3>
          <p>
            Many data processing operations are only possible with your express consent. You can
            withdraw consent you have already given at any time. The lawfulness of data processing
            carried out before the withdrawal remains unaffected by the withdrawal.
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">
            Right to object to the collection of data in special cases, and to direct marketing
            (Art. 21 GDPR)
          </h3>
          <p class="uppercase">
            Where data processing is based on Art. 6(1)(e) or (f) GDPR, you have the right to object
            at any time, on grounds relating to your particular situation, to the processing of your
            personal data; this also applies to profiling based on these provisions. The legal basis
            on which any processing is based can be found in this privacy policy. If you object, we
            will no longer process your personal data concerned, unless we can demonstrate
            compelling legitimate grounds for the processing which override your interests, rights
            and freedoms, or the processing serves the establishment, exercise or defence of legal
            claims (objection under Art. 21(1) GDPR).
          </p>
          <p class="uppercase">
            Where your personal data is processed for the purposes of direct marketing, you have the
            right to object at any time to the processing of personal data concerning you for the
            purposes of such marketing; this also applies to profiling to the extent it is related
            to such direct marketing. If you object, your personal data will subsequently no longer
            be used for the purposes of direct marketing (objection under Art. 21(2) GDPR).
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">
            Right to lodge a complaint with the competent supervisory authority
          </h3>
          <p>
            In the event of breaches of the GDPR, data subjects have the right to lodge a complaint
            with a supervisory authority, in particular in the member state of their habitual
            residence, place of work, or the place of the alleged breach. This right to complain
            exists without prejudice to any other administrative or judicial remedy.
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">Right to data portability</h3>
          <p>
            You have the right to have data that we process automatically on the basis of your
            consent or in performance of a contract handed over to you or to a third party in a
            commonly used, machine-readable format. Where you request the direct transfer of the
            data to another controller, this will only be done to the extent it is technically
            feasible.
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">Access, rectification and erasure</h3>
          <p>
            Within the scope of the applicable statutory provisions, you have the right at any time
            to free information about your stored personal data, its origin and recipients, and the
            purpose of the data processing, and, where applicable, a right to have this data
            corrected or deleted. You are welcome to contact us at any time regarding this and any
            further questions about personal data.
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">Right to restriction of processing</h3>
          <p>
            You have the right to request the restriction of the processing of your personal data.
            You are welcome to contact us at any time for this purpose. The right to restriction of
            processing exists in the following cases:
          </p>
          <ul class="flex list-disc flex-col gap-2 pl-6">
            <li>
              If you dispute the accuracy of your personal data stored with us, we generally need
              time to verify this. For the duration of the review, you have the right to demand the
              restriction of the processing of your personal data.
            </li>
            <li>
              If the processing of your personal data was or is unlawful, you may demand the
              restriction of the data processing instead of its erasure.
            </li>
            <li>
              If we no longer need your personal data, but you need it to exercise, defend or assert
              legal claims, you have the right to demand the restriction of the processing of your
              personal data instead of its erasure.
            </li>
            <li>
              If you have lodged an objection under Art. 21(1) GDPR, a balancing of your interests
              and ours must take place. As long as it has not yet been determined whose interests
              prevail, you have the right to demand the restriction of the processing of your
              personal data.
            </li>
          </ul>
          <p>
            If you have restricted the processing of your personal data, this data may, other than
            being stored, only be processed with your consent, or for the establishment, exercise or
            defence of legal claims, or for the protection of the rights of another natural or legal
            person, or for reasons of important public interest of the European Union or a member
            state.
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">SSL or TLS encryption</h3>
          <p>
            For security reasons and to protect the transmission, such as the requests your browser
            sends to us, this site uses SSL or TLS encryption. You can recognise an encrypted
            connection by the fact that the browser's address bar changes from "http://" to
            "https://" and by the lock symbol in your browser bar.
          </p>
          <p>
            When SSL or TLS encryption is activated, the data you transmit to us cannot be read by
            third parties.
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">Objection to promotional emails</h3>
          <p>
            We hereby object to the use of contact details published in the context of the
            obligation to provide an imprint for the purpose of sending unsolicited advertising and
            information material. The operators of these pages expressly reserve the right to take
            legal action in the event of the unsolicited sending of promotional information, for
            example through spam emails.
          </p>
        </div>
      </section>

      <section class="flex flex-col gap-4">
        <h2 class="text-xl font-semibold">4. Data collection on this website</h2>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">Entries in the QR code generator</h3>
          <p>
            The content of a QR code is computed and drawn in your browser. It is not sent to the
            server. The page makes no request to a server for it.
          </p>
          <p>
            The page asks its own server only for the list of logos it offers and for a logo you
            pick from that list. Those requests carry neither your text nor your colours nor a logo
            of yours. A logo from your device is never sent. The server reads the logos it offers
            from a folder or from an S3 compatible store that the operator sets up. Only the file
            name of a logo from the list reaches it, nothing about you. The requests to our server
            appear like any page view in the log files (see "Server log files").
          </p>
          <p>
            The address of the page carries the text, colours and shape of the code in the part
            after the #. A browser never sends that part to a server. It stays in your browser,
            including its history. The address is only as private as wherever you paste it. A logo
            you add stays in this browser and never appears in the address.
          </p>
          <p>
            This also holds for the guided forms for WiFi, contact, appointment, telephone number
            and SEPA transfer. What you enter there, such as a WiFi password or an IBAN, is put
            together into the text of the code in your browser. It is not sent to the server. The
            entries are part of the address, in plain text after the #. A copied address and the
            browser history therefore keep them. Anyone who has the address can read them.
          </p>
          <p>
            Making many codes from a CSV file also runs in your browser. The file is read there, not
            sent to the server and not stored anywhere. The result, an archive of PNG files or a PDF
            sheet, is written by the page as a file to your device. That file is then in your hands.
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">Cookies</h3>
          <p>
            This website sets no cookie. Your browser sends with requests to this website only a
            cookie it already has. When you open the start address or the addresses of the imprint
            and the privacy policy without a language (/, /imprint and /privacy), our server
            evaluates your browser's preferred language and a cookie named govue-language, if your
            browser sends one. It uses them to forward you to the matching language. The server
            stores nothing of this and never sets that cookie.
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">Local storage (language and templates)</h3>
          <p>
            If you change the language with the language switch, your browser stores the language
            code (de or en) in its local storage (localStorage) on your device, under the key
            govue-language. These pages do not read the value. The language comes from the address.
            The language code is not sent to the server. You can delete it in your browser settings.
          </p>
          <p>
            If you save a template, the page stores its name, colours, shape and logo in your
            browser's local storage under the keys qarr.templates and qarr.template-logo.*. A logo
            is stored as image data, at most 256 by 256 pixels. Templates are never sent to the
            server and do not leave your browser. You delete one template with the Delete button on
            the page, and all of them by clearing the site data in your browser settings. The Export
            templates button writes a file to your device. That file contains the templates,
            including the logos. It is then in your hands.
          </p>
          <p>
            Beyond this, we do not store any further information on your device and do not use
            device fingerprinting in the browser.
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">Server log files</h3>
          <p>
            Our application (our web server) writes no access log. It does not log requests, IP
            addresses or paths. It writes log lines for start, stop and errors. The line for an
            error during a request carries a random request id that our server assigns. It holds
            neither the address requested nor the path. The message of a network error can name the
            network address of the other end of the connection; behind the ingress in front of the
            application, that is the address of the ingress. The line for an error while serving a
            logo names that logo.
          </p>
          <p>
            The ingress in front of the application, by contrast (the reverse proxy through which
            your request reaches our application), automatically collects and stores information
            that your browser transmits to us in a separate access log. This is:
          </p>
          <ul class="flex list-disc flex-col gap-2 pl-6">
            <li>the IP address</li>
            <li>the date and time of the server request</li>
            <li>
              the request line (page or file requested, with any parameters, request method and
              protocol version)
            </li>
            <li>the HTTP status code and the amount of data transferred</li>
            <li>browser type and version, and operating system used (user agent)</li>
            <li>the referrer URL, where your browser transmits it</li>
          </ul>
          <p>
            The part of the address after the # is not part of the request line. Your browser never
            sends it, so it appears in no log. This data is not merged with other data sources.
          </p>
          <p>
            This data is collected on the basis of Art. 6(1)(f) GDPR. The website operator has a
            legitimate interest in the technically error-free presentation, security and
            optimisation of its website, and in defending against misuse; the server log files must
            be collected for this purpose. We process the log data to keep the website running, to
            analyse errors and to defend against misuse. We have weighed this interest against your
            rights and interests; the data is limited to what this requires.
          </p>
          <p>
            Both log files, that of the application and the access log of the ingress, are retained
            for a limited period only and are automatically deleted after 30 days at the latest. The
            only exception to these 30 days: log files whose further retention is required for
            evidentiary purposes are excluded from deletion until the incident in question has been
            finally clarified.
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 id="umami" class="text-lg font-semibold">Visitor statistics with Umami</h3>
          <p>
            To understand which content on our website is read and how visitors find us, we compile
            visitor statistics using the open-source software Umami. We operate Umami ourselves on
            our own hardware in Germany (see "Hosting on our own hardware"). Our website counts page
            views on the server with Umami; the data is not transmitted to third parties.
          </p>
          <p>
            Umami does not run in your browser: no script is loaded, no cookie is set, and nothing
            is stored on or read from your device. Instead, our web server reports page requests to
            Umami, using the information your browser transmits to us in any case when making the
            request:
          </p>
          <ul class="flex list-disc flex-col gap-2 pl-6">
            <li>
              the page requested, as the website's route pattern rather than the requested path and
              without any attached parameters (without the page title)
            </li>
            <li>
              the origin of the referrer URL (protocol, domain and, where present, port, without
              path and parameters), where you come from another website and your browser transmits
              it
            </li>
            <li>your browser's preferred language</li>
            <li>browser type and version, and operating system used (user agent)</li>
            <li>
              IP address, shortened to the /24 network (IPv4) or the /48 network (IPv6); Umami does
              not receive the full IP address
            </li>
            <li>the host name of this website and the identifier of the website at Umami</li>
          </ul>
          <p>
            What you enter into a QR code is never part of it: the page reports only its fixed route
            pattern, for example /en/privacy.
          </p>
          <p>
            Umami derives the country, region and city from the shortened IP address. From the
            shortened IP address, the user agent, a secret key and the current month, Umami forms a
            pseudonymous identifier to group together the page views of one visit; the identifier
            changes every month. Umami does not store the IP address or the full user agent, only
            the information derived from them (country, region, city, browser, operating system)
            together with the pseudonymous identifier. No merging with other data, and no
            identification of individual visitors, takes place.
          </p>
          <p>
            A view is counted after an HTML page was served successfully. Redirects, error pages,
            the sitemap, the logo requests and files such as scripts and images are not counted.
            Also not recorded are requests where your browser sends the "Do Not Track" (DNT) or
            "Global Privacy Control" (GPC) signal, requests your browser merely preloads, requests
            your browser marks as something other than a page visit (for example fetches by a script
            or inside an embedded frame), requests by bots and requests from private address ranges.
          </p>
          <p>
            The statistics data is automatically deleted after 14 months. In the backup copies of
            the database, it remains for up to a further 15 days afterwards.
          </p>
          <p>
            This processing is carried out on the basis of Art. 6(1)(f) GDPR. We have a legitimate
            interest in statistically evaluating the use of our website in order to improve our
            offering, without passing on our visitors' data to third parties in doing so. We count
            in order to understand how the website is used. We have weighed this interest against
            your rights and interests; the data is limited to what this requires. You can object to
            this processing at any time by activating "Do Not Track" or "Global Privacy Control" in
            your browser, or by contacting us.
          </p>
        </div>

        <div class="flex flex-col gap-3">
          <h3 class="text-lg font-semibold">Enquiry by email or phone</h3>
          <p>
            If you contact us by email or phone, your enquiry, including all personal data arising
            from it (name, phone number, enquiry), is stored and processed by us for the purpose of
            handling your matter. We do not pass on this data without your consent.
          </p>
          <p>
            Processing of this data is carried out on the basis of Art. 6(1)(b) GDPR, where your
            enquiry relates to the performance of a contract or is necessary to carry out
            pre-contractual measures. In all other cases, processing is based on our legitimate
            interest in the effective handling of enquiries addressed to us (Art. 6(1)(f) GDPR), or
            on your consent (Art. 6(1)(a) GDPR) where this has been requested; consent can be
            withdrawn at any time.
          </p>
          <p>
            The data you send to us in enquiries remains with us until you ask us to delete it,
            withdraw your consent to its storage, or the purpose for storing the data no longer
            applies (for example, after your matter has been fully handled). Mandatory statutory
            provisions, in particular statutory retention periods, remain unaffected.
          </p>
        </div>
      </section>
    </div>
  </GovueLegalPage>
  <GovueFooter :legal="['imprint', 'privacy']" />
</template>
