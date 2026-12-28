// SPDX-License-Identifier: Apache-2.0

// The build-time settings of the site, in one place. The page, the sitemap and the canonical links
// read the addresses from here, and nothing else holds an address.
//
// The image is built once. Its build sets every variable to a placeholder of the file server, and
// the file server writes the real value into the files when the container starts. A build for
// development or for the tests takes the defaults below.

export const locales = ['de-DE', 'en-US'] as const
export type LocaleCode = (typeof locales)[number]
export const defaultLocale: LocaleCode = 'de-DE'

/** The language tag of each locale code (the same as the code), for the language attribute and Open Graph. */
export const languageTags: Record<LocaleCode, string> = { 'de-DE': 'de-DE', 'en-US': 'en-US' }

export interface Settings {
  /** The public address of this site, with its path. Canonical links, alternate links and the sitemap carry it. */
  siteUrl: string
  /** The source repository. It is a constant of the project, not a run-time setting. */
  repositoryUrl: string
  /** The imprint and the privacy policy, hosted by the operator. Empty means no link. */
  imprintUrl: string
  privacyUrl: string
  /** The documentation site. The header and the footer link it. Empty means no link. */
  docsUrl: string
  /** The base path in the files the build writes by hand: the root page. Empty at the root of a host. */
  basePath: string
}

const defaults: Settings = {
  siteUrl: 'https://qarr.de',
  repositoryUrl: 'https://github.com/ostendorf-cloud/qarr',
  imprintUrl: '',
  privacyUrl: '',
  docsUrl: 'https://docs.qarr.de',
  basePath: '',
}

// The environment variable of each setting. The repository address has none.
export const variables: Record<Exclude<keyof Settings, 'repositoryUrl'>, string> = {
  siteUrl: 'QARR_SITE_URL',
  imprintUrl: 'QARR_IMPRINT_URL',
  privacyUrl: 'QARR_PRIVACY_URL',
  docsUrl: 'QARR_DOCS_URL',
  basePath: 'QARR_SITE_BASE',
}

// A setting that may be empty, and a setting that is a plain value and no address.
const optional: (keyof typeof variables)[] = ['imprintUrl', 'privacyUrl', 'docsUrl', 'basePath']
const plain: (keyof typeof variables)[] = ['basePath']

/** Checks that a value is an http or https address and returns it without a trailing slash. */
export function normalizeUrl(name: string, value: string): string {
  let url: URL
  try {
    url = new URL(value)
  } catch {
    throw new Error(`${name} is not an address: ${value}`)
  }
  if (url.protocol !== 'http:' && url.protocol !== 'https:') {
    throw new Error(`${name} must start with http:// or https://: ${value}`)
  }
  if (url.search !== '' || url.hash !== '') {
    throw new Error(`${name} must have no query and no fragment: ${value}`)
  }
  return value.replace(/\/+$/, '')
}

/** Reads the settings from the environment of the build. An empty variable counts as unset. */
export function readSettings(env: Record<string, string | undefined>): Settings {
  const result = { ...defaults }
  for (const key of Object.keys(variables) as (keyof typeof variables)[]) {
    const name = variables[key]
    const value = env[name]?.trim()
    if (key === 'docsUrl' && value === '') {
      // The documentation has a public default, so a variable that is set and empty means no link.
      result[key] = ''
    } else if (!value && optional.includes(key)) {
      result[key] = defaults[key]
    } else if (plain.includes(key)) {
      result[key] = value ?? ''
    } else {
      result[key] = normalizeUrl(name, value || defaults[key])
    }
  }
  return result
}

/** The pages of the site below a locale: the start page, the imprint and the privacy policy. */
export const pagePaths = ['', 'imprint', 'privacy'] as const
export type PagePath = (typeof pagePaths)[number]

/** The address of a page of this site in one locale. Without a path it is the start page. */
export function pageUrl(settings: Settings, locale: string, path: PagePath = ''): string {
  return `${settings.siteUrl}/${locale}/${path ? `${path}/` : ''}`
}
