import {
	AsYouType,
	getCountries,
	getCountryCallingCode,
	getExampleNumber,
	parsePhoneNumberFromString,
	type CountryCode
} from 'libphonenumber-js';
import examples from 'libphonenumber-js/mobile/examples';

export type { CountryCode };

export type Country = {
	code: CountryCode;
	/** In the page's language, from the browser's own data. */
	name: string;
	/** The country calling code with its +, such as +996. */
	dial: string;
	flag: string;
};

const KNOWN = new Set<string>(getCountries());

function isCountry(code: string): code is CountryCode {
	return KNOWN.has(code);
}

/** A region's flag, drawn from its two regional indicator letters. */
export function flagOf(code: string): string {
	return [...code.toUpperCase()]
		.map((letter) => String.fromCodePoint(0x1f1e6 + letter.charCodeAt(0) - 65))
		.join('');
}

/**
 * The countries a number may be from: `only`, in its order, where the panel
 * listed some; otherwise every one, by name.
 */
export function countryList(language: string, only: readonly string[] = []): Country[] {
	let names: Intl.DisplayNames | null = null;
	try {
		names = new Intl.DisplayNames([language, 'en'], { type: 'region' });
	} catch {
		names = null;
	}

	const codes = only.length > 0 ? only.filter(isCountry) : getCountries();
	const list = codes.map((code) => ({
		code,
		name: names?.of(code) ?? code,
		dial: `+${getCountryCallingCode(code)}`,
		flag: flagOf(code)
	}));

	return only.length > 0 ? list : list.sort((a, b) => a.name.localeCompare(b.name, language));
}

/** Where the field starts: the panel's pick, else the language's country, else the first. */
export function startingCountry(
	list: readonly Country[],
	preferred: string,
	language: string
): CountryCode {
	const byLanguage: Record<string, string> = { ky: 'KG', ru: 'RU', en: 'US' };
	for (const code of [preferred, byLanguage[language] ?? '']) {
		const found = list.find((country) => country.code === code);
		if (found) return found.code;
	}
	return list[0]?.code ?? 'KG';
}

export type Typed = {
	/** What the field shows: the national number, grouped as the country writes it. */
	display: string;
	/** In E.164 form, such as +996555123456; "" while nothing is typed. */
	e164: string;
	/** Whether it has the length a number from the country can have. */
	possible: boolean;
	/** The country an international number typed with its + names, if any. */
	country?: CountryCode;
};

/**
 * Reads what was typed or pasted. A number starting with + (or 00) is
 * international and may name another country; anything else is the chosen
 * country's national number.
 */
export function readTyped(text: string, country: CountryCode): Typed {
	const trimmed = text.trim();
	const international = trimmed.startsWith('+') || trimmed.startsWith('00');

	if (international) {
		const asTyped = '+' + trimmed.replace(/^\+|^00/, '').replace(/\D/g, '');
		const formatter = new AsYouType();
		formatter.input(asTyped);
		const named = formatter.getCountry();
		if (named) {
			const national = formatter.getNationalNumber();
			return { ...readTyped(national, named), country: named };
		}
		return { display: trimmed, e164: asTyped.length > 1 ? asTyped : '', possible: false };
	}

	const digits = trimmed.replace(/\D/g, '');
	if (digits === '') return { display: '', e164: '', possible: false };

	// Formatted as an international number, then shown without its +code,
	// which the country button already says: national formats would add a
	// trunk prefix (0555 for Kyrgyzstan) nobody types after +996.
	const dial = `+${getCountryCallingCode(country)}`;
	const formatter = new AsYouType(country);
	const grouped = formatter.input(dial + digits);
	const number = formatter.getNumber();

	return {
		display: withoutDial(grouped, dial) || digits,
		e164: number?.number ?? dial + digits,
		possible: number?.isPossible() ?? false
	};
}

/** A stored E.164 number, as the field shows it. */
export function readStored(e164: string): { country: CountryCode; display: string } | null {
	const parsed = parsePhoneNumberFromString(e164);
	if (!parsed?.country) return null;
	return {
		country: parsed.country,
		display: withoutDial(parsed.formatInternational(), `+${parsed.countryCallingCode}`)
	};
}

/** A number from the country, as an example of how one is written there. */
export function exampleOf(country: CountryCode): string {
	const example = getExampleNumber(country, examples);
	return example
		? withoutDial(example.formatInternational(), `+${example.countryCallingCode}`)
		: '';
}

function withoutDial(formatted: string, dial: string): string {
	return formatted.startsWith(dial) ? formatted.slice(dial.length).trim() : formatted;
}
